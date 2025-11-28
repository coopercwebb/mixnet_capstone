package topology

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/rand"
	"mini-mix/pkg/crypto"
	"time"
)

// MixNode represents a single server in the mix network.
// This matches the JSON structure stored in S3.
type MixNode struct {
	Layer     int    `json:"layer"`      // 1, 2, or 3
	Address   string `json:"address"`    // IP:Port (e.g., "54.123.45.67:8080")
	PublicKey string `json:"public_key"` // Base64 encoded NaCl Public Key
}

// Topology represents the full network map.
type Topology struct {
	AuthServiceURL string    `json:"auth_service_url"` // URL of the Auth Service
	ProviderURL    string    `json:"provider_url"`     // URL of the Exit Provider (Mailbox)
	MixNodes       []MixNode `json:"nodes"`
}

// ParseTopology decodes the JSON from S3 into a Topology struct.
func ParseTopology(jsonData []byte) (*Topology, error) {
	var t Topology
	if err := json.Unmarshal(jsonData, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

// GetRandomPath selects a valid path through the stratified network (Layer 1 -> 2 -> 3).
// Returns:
// 1. The address of the Entry Node (Layer 1) where the client should send the packet.
// 2. The slice of RouteHops for onion encryption.
func (t *Topology) GetRandomPath() (string, []crypto.RouteHop, error) {
	l1 := t.getNodesByLayer(1)
	l2 := t.getNodesByLayer(2)
	l3 := t.getNodesByLayer(3)

	if len(l1) == 0 || len(l2) == 0 || len(l3) == 0 {
		return "", nil, errors.New("topology incomplete: missing nodes in one or more layers")
	}

	// Seed random (in real app, do this once at init)
	rand.Seed(time.Now().UnixNano())

	node1 := l1[rand.Intn(len(l1))]
	node2 := l2[rand.Intn(len(l2))]
	node3 := l3[rand.Intn(len(l3))]

	// Convert mixed nodes to RouteHops
	// Note: Address for node N is the destination for Node N-1.
	// We need to decode keys from Base64
	key1, err := decodeKey(node1.PublicKey)
	if err != nil {
		return "", nil, err
	}
	key2, err := decodeKey(node2.PublicKey)
	if err != nil {
		return "", nil, err
	}
	key3, err := decodeKey(node3.PublicKey)
	if err != nil {
		return "", nil, err
	}

	// Return Entry Node Address + The Route
	return node1.Address, []crypto.RouteHop{
		{PubKey: key1, NextHop: node2.Address}, // Entry forwards to Mid
		{PubKey: key2, NextHop: node3.Address}, // Mid forwards to Exit
		{PubKey: key3, NextHop: "PROVIDER"},    // Exit forwards to Provider
	}, nil
}

func (t *Topology) getNodesByLayer(layer int) []MixNode {
	var filtered []MixNode
	for _, node := range t.MixNodes {
		if node.Layer == layer {
			filtered = append(filtered, node)
		}
	}
	return filtered
}

func decodeKey(b64 string) (*crypto.Key, error) {
	bytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	if len(bytes) != crypto.KeySize {
		return nil, errors.New("invalid key size")
	}
	var key crypto.Key
	copy(key[:], bytes)
	return &key, nil
}
