package crypto

import (
	"crypto/rand"
	"encoding/binary"
	"errors"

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
