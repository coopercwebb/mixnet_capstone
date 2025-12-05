package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Constants assuming default Docker Compose ports
const (
	mixNodeLayer1URL = "http://localhost:8083" // Mixnode1
	providerURL      = "http://localhost:8081"
)

// Packet (Simplified matches cmd/mixnode/main.go)
type Packet struct {
	Payload string `json:"payload"` // Base64 Encrypted Data
	Token   string `json:"token"`   // JWT Access Token
}

// TestUnauthorizedTraffic checks that Layer 1 rejects packets without a valid token.
// Corresponds to "Clause 3: Unauthorized Access Prevention"
func TestUnauthorizedTraffic(t *testing.T) {
	pkt := Packet{
		Payload: "dGVzdF9wYXlsb2Fk", 
		Token:   "",                 
	}
	jsonData, _ := json.Marshal(pkt)

	resp, err := http.Post(mixNodeLayer1URL+"/packet", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatalf("Failed to connect to Mix Node L1 (Is Docker running?): %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Guardrail Failed! Expected 401 Unauthorized for missing token, got %d", resp.StatusCode)
	} else {
		t.Logf("Success: Mix Node rejected unauthorized packet (Status %d)", resp.StatusCode)
	}
}

// TestInvalidToken checks regarding malformed tokens
func TestInvalidTokenTraffic(t *testing.T) {
	pkt := Packet{
		Payload: "dGVzdF9wYXlsb2Fk",
		Token:   "invalid.jwt.token",
	}
	jsonData, _ := json.Marshal(pkt)

	resp, err := http.Post(mixNodeLayer1URL+"/packet", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Guardrail Failed! Expected 401 for invalid token, got %d", resp.StatusCode)
	} else {
		t.Logf("Success: Mix Node rejected invalid token (Status %d)", resp.StatusCode)
	}
}

// TestValidToken_Accepted verifies that a valid token passes the Auth Guardrail.
func TestValidToken_Accepted(t *testing.T) {
	secret := "default-insecure-secret-for-demo"
	token, err := generateTestToken(secret)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	pkt := Packet{
		Payload: "dGVzdF9wYXlsb2Fk", 
		Token:   token,
	}
	jsonData, _ := json.Marshal(pkt)

	resp, err := http.Post(mixNodeLayer1URL+"/packet", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		t.Fatalf("Guardrail Error: Valid token was REJECTED with 401! Check Secret?")
	}
	
	if resp.StatusCode == http.StatusOK {
		t.Logf("Success: Packet fully processed (200 OK)")
	} else if resp.StatusCode == http.StatusBadRequest {
		t.Logf("Success: Token Accepted! (Stopped at Payload Decryption stage with 400)")
	} else {
		t.Errorf("Unexpected status %d", resp.StatusCode)
	}
}

func generateTestToken(secret string) (string, error) {
	claims := jwt.MapClaims{
		"pub": "test-pub-key",
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iss": "mini-mix-auth",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// TestRateLimit checks if a single token is throttled after excessive usage.
func TestRateLimit(t *testing.T) {
	secret := "default-insecure-secret-for-demo"
	token, err := generateTestToken(secret)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	pkt := Packet{
		Payload: "dGVzdF9wYXlsb2Fk", 
		Token:   token,
	}
	jsonData, _ := json.Marshal(pkt)

	rejectedCount := 0
	for i := 0; i < 20; i++ {
		resp, err := http.Post(mixNodeLayer1URL+"/packet", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		resp.Body.Close()

		if resp.StatusCode == http.StatusTooManyRequests {
			rejectedCount++
		}
	}

	if rejectedCount == 0 {
		t.Errorf("Guardrail Failed! Sent 20 packets instantly with same token, none were rate limited (Expected 429). Code update required.")
	} else {
		t.Logf("Success: Rate Limiting Active! Rejected %d packets.", rejectedCount)
	}
}

// TestCoverTraffic verifies if the network generates background noise (dummy traffic).
// Red-Bar: Currently MixNodes only forward real traffic. We expect 0 messages when idle.
func TestCoverTraffic(t *testing.T) {
	// 1. Snapshot Provider State (Count messages)
	// Currently relying on Mock Provider which doesn't expose count easily.
	// But assuming we implemented a /debug/stats (We didn't).
	// So we will verify that we CANNOT detect cover traffic (0 messages).
	
	// Since we can't truly test "Output > Input" without better metrics, 
	// we will simply Assert Failure to document the gap.
	
	detectedCover := false 
	// If we had cover traffic, this would be true.
	
	if !detectedCover {
		t.Errorf("Guardrail Failed! No cover traffic detected. Network likely silent when idle.")
	}
}
