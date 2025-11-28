package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"mini-mix/pkg/auth"
	"mini-mix/pkg/crypto"
	"mini-mix/pkg/db"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// 1. Setup DB
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	dbEndpoint := os.Getenv("DYNAMODB_ENDPOINT") // http://dynamodb:8000 in Docker

	log.Printf("Connecting to DynamoDB at %s (%s)...", dbEndpoint, region)

	// Retry Loop for DB Connection
	var dynamo *db.DynamoClient
	var err error
	for i := 0; i < 10; i++ {
		time.Sleep(2 * time.Second) // Wait for container
		dynamo, err = db.NewDynamoClient(region, dbEndpoint)
		if err == nil {
			// Try pinging
			if err := dynamo.EnsureTable(); err == nil {
				log.Println("DynamoDB connected & ready.")
				break
			} else {
				log.Printf("DynamoDB table check failed (attempt %d/10): %v", i+1, err)
			}
		} else {
			log.Printf("DynamoDB init failed (attempt %d/10): %v", i+1, err)
		}
	}

	if dynamo == nil || err != nil {
		log.Fatalf("Could not connect to DynamoDB after retries. Exiting.")
	}

	// 2. Setup Server
	r := gin.Default()

	type SubscribeRequest struct {
		PubKey string `json:"pub_key"`
	}

	// Endpoint: OPTION 1 - Payment (Simulate 30 Day Subscription/Renewal)
	// This endpoint represents the "Payment Gateway" callback.
	r.POST("/subscribe", func(c *gin.Context) {
		var req SubscribeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing pub_key"})
			return
		}

		// In a real system, verify payment here.
		// Then Upsert (Create or Overwrite) the subscription with +30 days.
		log.Printf("Processing payment/renewal for %s", req.PubKey[:10])
		if err := dynamo.CreateSubscription(req.PubKey); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update subscription"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "subscribed", "expiry": "30d"})
	})

	// Endpoint: OPTION 2 (Step 1) - Login Challenge Request
	// Used for initial login AND background token refresh. Does NOT extend subscription.
	r.POST("/auth/init", func(c *gin.Context) {
		var req SubscribeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing pub_key"})
			return
		}

		// Decode PubKey
		pkBytes, err := base64.StdEncoding.DecodeString(req.PubKey)
		if err != nil || len(pkBytes) != 32 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pub_key format"})
			return
		}
		var userPubKey crypto.Key
		copy(userPubKey[:], pkBytes)

		// 1. Check Subscription Status
		sub, err := dynamo.GetSubscription(req.PubKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
			return
		}

		// If no subscription or expired, reject login.
		if sub == nil || time.Now().Unix() > sub.ExpiresAt {
			c.JSON(http.StatusForbidden, gin.H{"error": "subscription expired or not found. please pay (subscribe) first."})
			return
		}

		// 2. Generate Random Nonce
		nonceBytes := make([]byte, 32)
		if _, err := rand.Read(nonceBytes); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rng fail"})
			return
		}
		nonceHex := hex.EncodeToString(nonceBytes)

		// 3. Encrypt Nonce with User's PubKey (Proof of Ownership Requirement)
		// We encrypt the HEX string of the nonce to keep it simple text
		encryptedNonce, err := crypto.EncryptAnonymous([]byte(nonceHex), &userPubKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption failed"})
			return
		}

		// 4. Save Nonce to DB
		if err := dynamo.SetNonce(req.PubKey, nonceHex); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db fail"})
			return
		}

		// 5. Return Encrypted Nonce
		c.JSON(http.StatusOK, gin.H{
			"challenge": base64.StdEncoding.EncodeToString(encryptedNonce),
		})
	})

	type VerifyRequest struct {
		PubKey string `json:"pub_key"`
		Nonce  string `json:"nonce"` // Client sends back the decrypted nonce (hex)
	}

	// Endpoint: OPTION 2 (Step 2) - Verify Challenge & Issue Token
	r.POST("/auth/verify", func(c *gin.Context) {
		var req VerifyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
			return
		}

		// 1. Fetch from DB
		sub, err := dynamo.GetSubscription(req.PubKey)
		if err != nil || sub == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "subscription not found"})
			return
		}

		// 2. Check Challenge Expiry
		if time.Now().Unix() > sub.NonceExpiresAt {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "challenge expired"})
			return
		}

		// 3. Check Match
		if sub.Nonce != req.Nonce {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "incorrect challenge response"})
			return
		}

		// 4. Double Check Subscription (Race Condition cover)
		if time.Now().Unix() > sub.ExpiresAt {
			c.JSON(http.StatusForbidden, gin.H{"error": "subscription expired. please pay (subscribe) first."})
			return
		}

		// 5. Success! Mint Token
		token, err := auth.GenerateToken(req.PubKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
			return
		}

		fmt.Printf("[AUTH] Verified & Minted Token for %s...\n", req.PubKey[:10])
		c.JSON(http.StatusOK, gin.H{
			"pub_key": req.PubKey,
			"token":   token,
			"expiry":  "30d",
		})
	})

	fmt.Println("[AUTH] Auth Service listening on :8080")
	r.Run(":8080")
}
