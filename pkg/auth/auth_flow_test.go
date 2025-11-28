package auth_test

import (
	"crypto/rand"
	"encoding/hex"
	"mini-mix/pkg/auth"
	"mini-mix/pkg/crypto"
	"testing"
	"time"
)

// TestAuthenticationChallengeFlow verifies the cryptographic handshake
// used in the Challenge-Response authentication system.
func TestAuthenticationChallengeFlow(t *testing.T) {
	// 1. Setup: User generates Key Pair
	userPub, userPriv, err := crypto.NewKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate user keys: %v", err)
	}

	// 2. Server Side: Generate Challenge
	// The server creates a random nonce
	nonceBytes := make([]byte, 32)
	_, err = rand.Read(nonceBytes)
	if err != nil {
		t.Fatalf("RNG failed: %v", err)
	}
	originalNonce := hex.EncodeToString(nonceBytes)

	t.Logf("Original Nonce: %s", originalNonce)

	// 3. Server Side: Encrypt Challenge for User
	// The server uses the User's Public Key to encrypt the nonce.
	// This ensures ONLY the holder of the Private Key can read it.
	encryptedChallenge, err := crypto.EncryptAnonymous([]byte(originalNonce), userPub)
	if err != nil {
		t.Fatalf("Server failed to encrypt challenge: %v", err)
	}

	// 4. Client Side: Decrypt Challenge
	// The client receives the encrypted blob and uses their Private Key to unlock it.
	decryptedBytes, err := crypto.DecryptAnonymous(encryptedChallenge, userPriv, userPub)
	if err != nil {
		t.Fatalf("Client failed to decrypt challenge: %v", err)
	}

	decryptedNonce := string(decryptedBytes)
	t.Logf("Decrypted Nonce: %s", decryptedNonce)

	// 5. Verify Match
	if originalNonce != decryptedNonce {
		t.Errorf("Mismatch! Expected %s, got %s", originalNonce, decryptedNonce)
	} else {
		t.Log("Success: Challenge-Response Verify Passed")
	}
}

// TestJWTExpiry verifies that generated tokens have the correct short-lived duration.
func TestJWTExpiry(t *testing.T) {
	pubKey := "some-test-public-key"

	// Mint Token
	tokenString, err := auth.GenerateToken(pubKey)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Parse Token to inspect claims (without verifying signature for this test, or using validate)
	// We'll use ValidateToken which uses the internal secret.
	claims, err := auth.ValidateToken(tokenString)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}

	// Check Expiry
	expiresAt := claims.ExpiresAt.Time
	issuedAt := claims.IssuedAt.Time

	// Duration should be 15 minutes
	duration := expiresAt.Sub(issuedAt)

	// Allow for small time skew/rounding (e.g. +/- 1 second)
	expectedDuration := 15 * time.Minute
	if duration < expectedDuration-time.Second || duration > expectedDuration+time.Second {
		t.Errorf("Token duration incorrect. Expected ~15m, got %v", duration)
	} else {
		t.Logf("Token duration verified: %v", duration)
	}
}
