package main

import (
	"fmt"
	"mini-mix/pkg/auth"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

// Mailbox stores messages for users.
// Key: Client Public Key (Base64)
// Value: List of encrypted messages (Base64 strings)
type Mailbox struct {
	store map[string][]string
	mu    sync.RWMutex
}

func NewMailbox() *Mailbox {
	return &Mailbox{
		store: make(map[string][]string),
	}
}

func (m *Mailbox) Add(recipientKey string, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.store[recipientKey] = append(m.store[recipientKey], message)
}

func (m *Mailbox) Retrieve(recipientKey string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	msgs := m.store[recipientKey]
	// Clear mailbox after retrieval (POP3 style)
	delete(m.store, recipientKey)
	return msgs
}

type Packet struct {
	RecipientKey string `json:"recipient_key"` // Base64
	Payload      string `json:"payload"`       // Base64 Encrypted Data
}

func main() {
	r := gin.Default()
	mailbox := NewMailbox()

	// Endpoint for Mix Nodes to deliver messages
	r.POST("/message", func(c *gin.Context) {
		var packet Packet
		if err := c.ShouldBindJSON(&packet); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		fmt.Printf("[PROVIDER] Received message for %s...\n", packet.RecipientKey[:10]) // Log short key
		mailbox.Add(packet.RecipientKey, packet.Payload)
		c.Status(http.StatusOK)
	})

	// Endpoint for Clients to poll messages
	// GET /messages
	// Header: Authorization: Bearer <Token>
	r.GET("/messages", func(c *gin.Context) {
		// 1. Auth Check (Gate Access to Storage)
		tokenHeader := c.GetHeader("Authorization")
		if len(tokenHeader) < 7 || tokenHeader[:7] != "Bearer " {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}
		token := tokenHeader[7:]

		claims, err := auth.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid access token"})
			return
		}

		// 2. Fetch Logic - Securely use PubKey from Token
		key := claims.PubKey
		if key == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token missing public key claim"})
			return
		}

		msgs := mailbox.Retrieve(key)
		if len(msgs) > 0 {
			fmt.Printf("[PROVIDER] Delivered %d messages to %s...\n", len(msgs), key[:10])
		}

		c.JSON(http.StatusOK, gin.H{"messages": msgs})
	})

	// Start Provider on Port 8081 (distinct from MixNodes 8080)
	fmt.Println("[PROVIDER] Listening on :8081")
	r.Run(":8081")
}
