package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mini-mix/pkg/auth"
	"mini-mix/pkg/crypto"
	"mini-mix/pkg/topology"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	s3TopologyKey = "topology.json"
	pollInterval  = 10 * time.Second
)

func main() {
	// Load .env file (ignore error if missing)
	_ = godotenv.Load()

	bucketName := os.Getenv("S3_BUCKET_NAME")
	if bucketName == "" {
		log.Fatal("S3_BUCKET_NAME environment variable must be set")
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		log.Fatal("AWS_REGION environment variable must be set")
	}

	endpoint := os.Getenv("S3_ENDPOINT") // Optional: For MinIO / LocalStack
	if endpoint != "" {
		log.Println("Using Custom S3 Endpoint:", endpoint)
	}

	// 1. Generate Key Pair
	pubKey, privKey, err := crypto.NewKeyPair()
	if err != nil {
		log.Fatalf("Failed to generate keys: %v", err)
	}

	pubKeyStr := base64.StdEncoding.EncodeToString(pubKey[:])

	fmt.Println("---------------------------------------------------")
	fmt.Printf("MIX NODE INITIALIZED\n")
	fmt.Printf("Public Key: %s\n", pubKeyStr)
	fmt.Println("---------------------------------------------------")

	// 2. Setup AWS S3 Client
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("Unable to load SDK config, %v", err)
	}

	// Create S3 client with custom endpoint resolver if needed
	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true // MinIO requires path style (http://minio/bucket/key)
		}
	})

	// 3. Start Polling Loop (Self-Discovery)
	fmt.Println("Polling S3 for topology activation...")

	var myLayer int
	var currentTopo *topology.Topology // renamed to avoid confusion

	for {
		// A. Fetch Topology
		t, fetchErr := fetchTopology(s3Client, bucketName)
		if fetchErr != nil {
			log.Printf("Failed to fetch topology: %v (Retrying in %v)", fetchErr, pollInterval)
			time.Sleep(pollInterval)
			continue
		}

		// B. Check if I am in it
		found := false
		for _, node := range t.MixNodes {
			if node.PublicKey == pubKeyStr {
				found = true
				myLayer = node.Layer
				break
			}
		}

		if found {
			fmt.Printf(">>> DISCOVERY SUCCESS! I am listed in Layer %d.\n", myLayer)
			currentTopo = t
			break // Exit loop and start server
		}

		fmt.Printf("... Not yet listed in S3. Waiting for admin to register key: %s\n", pubKeyStr)
		time.Sleep(pollInterval)
	}

	// 4. Start Mixing Logic
	startMixServer(myLayer, privKey, pubKey, currentTopo.ProviderURL)
}

func fetchTopology(client *s3.Client, bucketName string) (*topology.Topology, error) {
	// Retrieve file from S3
	resp, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(s3TopologyKey),
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read bytes
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse JSON using our topology package
	return topology.ParseTopology(bodyBytes)
}

// Packet represents the JSON payload for mixing
type Packet struct {
	Payload string `json:"payload"` // Base64 Encrypted Data
	Token   string `json:"token"`   // JWT Access Token (Required for Layer 1)
}

func sendJSON(url string, data interface{}) {
	jsonData, _ := json.Marshal(data)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Failed to forward to %s: %v\n", url, err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("Forwarded to %s (Status: %s)\n", url, resp.Status)
}

func startMixServer(layer int, privKey *crypto.Key, pubKey *crypto.Key, providerURL string) {
	fmt.Printf("Starting Mix Node Server (Layer %d)...\n", layer)
	if providerURL == "" {
		fmt.Println("WARNING: No ProviderURL in topology!")
	} else {
		fmt.Printf("Configured Provider URL: %s\n", providerURL)
	}

	r := gin.Default()

	r.POST("/packet", func(c *gin.Context) {
		var pkt Packet
		if err := c.ShouldBindJSON(&pkt); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 0. Gating: Layer 1 check
		if layer == 1 {
			if pkt.Token == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "missing auth token"})
				return
			}
			// Validate JWT
			if _, err := auth.ValidateToken(pkt.Token); err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token: " + err.Error()})
				return
			}
		}

		// 1. Decode Base64 Payload
		encryptedBytes, err := base64.StdEncoding.DecodeString(pkt.Payload)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base64"})
			return
		}

		// 2. Decrypt Layer (Unwrap)
		nextHop, nextPayload, err := crypto.UnwrapLayer(encryptedBytes, privKey, pubKey)
		if err != nil {
			fmt.Printf("Error decrypting layer: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "decryption failed"})
			return
		}

		fmt.Printf("Received packet -> Next Hop: %s\n", nextHop)

		// 3. Forwarding Logic
		go func(target string, payload []byte) {
			// Case A: Delivery to Provider
			if strings.HasPrefix(target, "PROVIDER") {
				parts := strings.Split(target, ":")
				recipientKey := "unknown"
				if len(parts) > 1 {
					recipientKey = parts[1]
				}

				if providerURL == "" {
					fmt.Println("ERROR: No provider URL configured in topology. Cannot forward packet.")
					return
				}
				targetURL := fmt.Sprintf("%s/message", providerURL)

				bodyMap := map[string]string{
					"recipient_key": recipientKey,
					"payload":       base64.StdEncoding.EncodeToString(payload),
				}
				sendJSON(targetURL, bodyMap)
				return
			}

			// Case B: Forward to Next Mix Node
			nextURL := fmt.Sprintf("http://%s/packet", target)
			bodyMap := map[string]string{
				"payload": base64.StdEncoding.EncodeToString(payload),
			}
			sendJSON(nextURL, bodyMap)
		}(nextHop, nextPayload)

		c.Status(http.StatusOK)
	})

	fmt.Println("Listening on :8080")
	r.Run(":8080")
}
