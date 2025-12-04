package crypto

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/nacl/box"
)

// KeySize is the size of NaCl keys in bytes
const KeySize = 32

// Key represents a NaCl public or private key
type Key [KeySize]byte

// NewKeyPair generates a new random public/private key pair
func NewKeyPair() (*Key, *Key, error) {
	pub, priv, err := box.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return (*Key)(pub), (*Key)(priv), nil
}

// EnsureKeyPair guarantees a key pair exists at the given prefix.
// It loads it if present, otherwise generates and saves a new one.
func EnsureKeyPair(prefix string) (*Key, *Key, error) {
	pub, priv, err := LoadKeyPair(prefix)
	if err == nil {
		return pub, priv, nil
	}
	return GenerateAndSaveKeyPair(prefix)
}

// GenerateAndSaveKeyPair creates a new pair and persists it (overwriting if exists).
func GenerateAndSaveKeyPair(prefix string) (*Key, *Key, error) {
	pub, priv, err := NewKeyPair()
	if err != nil {
		return nil, nil, err
	}
	if err := SaveKeyPair(pub, priv, prefix); err != nil {
		return nil, nil, err
	}
	return pub, priv, nil
}

// LoadKeyPair reads keys from disk
func LoadKeyPair(prefix string) (*Key, *Key, error) {
	pubBytes, err := os.ReadFile(prefix + ".pub")
	if err != nil {
		return nil, nil, err
	}
	privBytes, err := os.ReadFile(prefix + ".priv")
	if err != nil {
		return nil, nil, err
	}

	if len(pubBytes) != KeySize || len(privBytes) != KeySize {
		return nil, nil, fmt.Errorf("invalid key file size")
	}

	var pub, priv Key
	copy(pub[:], pubBytes)
	copy(priv[:], privBytes)
	return &pub, &priv, nil
}

// SaveKeyPair writes keys to disk
func SaveKeyPair(pub, priv *Key, prefix string) error {
	if err := os.WriteFile(prefix+".pub", pub[:], 0644); err != nil {
		return err
	}
	if err := os.WriteFile(prefix+".priv", priv[:], 0600); err != nil {
		return err
	}
	return nil
}

// EncryptAnonymous encrypts a message for a specific recipient using an ephemeral key.
// It returns [EphemeralPublicKey (32 bytes) | EncryptedMessage... | MAC (16 bytes)]
// This utilizes NaCl's box.SealAnonymous.
func EncryptAnonymous(message []byte, recipientPubKey *Key) ([]byte, error) {
	// box.SealAnonymous automatically generates an ephemeral key and prepends it to the output.
	return box.SealAnonymous(nil, message, (*[32]byte)(recipientPubKey), rand.Reader)
}

// DecryptAnonymous decrypts a message using the recipient's private key.
// It expects the ciphertext to start with the ephemeral public key (as produced by EncryptAnonymous).
func DecryptAnonymous(ciphertext []byte, recipientPrivKey *Key, recipientPubKey *Key) ([]byte, error) {
	// box.OpenAnonymous expects [EphemeralPublicKey | Ciphertext]
	decrypted, ok := box.OpenAnonymous(nil, ciphertext, (*[32]byte)(recipientPubKey), (*[32]byte)(recipientPrivKey))
	if !ok {
		return nil, errors.New("decryption failed: invalid ciphertext or wrong key")
	}
	return decrypted, nil
}

// RouteHop contains the strict necessary info to route: Key to encrypt against, and where to send next.
type RouteHop struct {
	PubKey  *Key
	NextHop string // The address (IP:Port) of the next node (or "PROVIDER" for the last hop)
}

// CreateOnion encapsulates a message in layers of encryption.
// Each layer contains the routing instruction for the NEXT hop.
// path order: Entry -> Middle -> Exit
func CreateOnion(payload []byte, path []RouteHop) ([]byte, error) {
	// Start with the raw payload (the final message)
	currentPayload := payload
	var err error

	// Iterate backwards (Exit -> Middle -> Entry)
	for i := len(path) - 1; i >= 0; i-- {
		hop := path[i]

		// 1. Prepend the NextHop routing info to the current payload
		// Format: [Length of NextHop (2 bytes)] + [NextHop String] + [Payload]
		// Note: The 'Payload' here is likely the encrypted blob for the *next* node in the chain.
		routableLayer := make([]byte, 2+len(hop.NextHop)+len(currentPayload))
		binary.BigEndian.PutUint16(routableLayer[0:2], uint16(len(hop.NextHop)))
		copy(routableLayer[2:], hop.NextHop)
		copy(routableLayer[2+len(hop.NextHop):], currentPayload)

		// 2. Encrypt this routable frame for the current node
		currentPayload, err = EncryptAnonymous(routableLayer, hop.PubKey)
		if err != nil {
			return nil, err
		}
	}
	return currentPayload, nil
}

// UnwrapLayer decrypts a layer and extracts the NextHop routing info and the remaining payload.
// Returns: NextHop, RemainingPayload, error
func UnwrapLayer(ciphertext []byte, recipientPrivKey *Key, recipientPubKey *Key) (string, []byte, error) {
	// 1. Decrypt
	decrypted, err := DecryptAnonymous(ciphertext, recipientPrivKey, recipientPubKey)
	if err != nil {
		return "", nil, err
	}

	// 2. Parse Routing Header
	if len(decrypted) < 2 {
		return "", nil, errors.New("payload too short for length header")
	}
	addrLen := binary.BigEndian.Uint16(decrypted[0:2])

	if len(decrypted) < 2+int(addrLen) {
		return "", nil, errors.New("payload too short for address")
	}

	nextHop := string(decrypted[2 : 2+int(addrLen)])
	remainingPayload := decrypted[2+int(addrLen):]

	return nextHop, remainingPayload, nil
}
