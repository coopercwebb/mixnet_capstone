package crypto

import (
	"bytes"
	"testing"
)

func TestOnionRoutingFlow(t *testing.T) {
	// 1. Setup: Create 3 Nodes (Entry, Mid, Exit) with Key Pairs
	entryPub, entryPriv, err := NewKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate entry keys: %v", err)
	}

	midPub, midPriv, err := NewKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate mid keys: %v", err)
	}

	exitPub, exitPriv, err := NewKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate exit keys: %v", err)
	}

	// 2. Define the Path and Message
	message := []byte("Hello, Anonymous World!")

	// 3. Client creates the Onion Packet
	// Note: createOnion expects path in reverse order of processing?
	// Let's check the implementation of CreateOnion:
	// "Iterate backwards (Exit -> Middle -> Entry)"
	// So we provided the path as [Exit, Mid, Entry]. The loop goes len-1 (Entry) down to 0 (Exit).
	// Wait, looking at loop: "for i := len(path) - 1; i >= 0; i--"
	// If input slice is [Exit, Mid, Entry] (indices 0, 1, 2)
	// i=2 (Entry): Encrypts (NextHop="MID_NODE_ADDR" + Payload)
	// i=1 (Mid): Encrypts (NextHop="EXIT_NODE_ADDR" + PrevResult)
	// i=0 (Exit): Encrypts (NextHop="PROVIDER" + PrevResult)
	// This results in: Enc_Exit(Enc_Mid(Enc_Entry(...)))
	// This means the OUTER layer is Exit.
	// BUT we want the OUTER layer to be Entry.
	// So the input slice to CreateOnion should be ordered [Entry, Mid, Exit].

	// corrected path order:
	pathOrdered := []RouteHop{
		{
			PubKey:  entryPub,
			NextHop: "MID_NODE_ADDR",
		},
		{
			PubKey:  midPub,
			NextHop: "EXIT_NODE_ADDR",
		},
		{
			PubKey:  exitPub,
			NextHop: "PROVIDER",
		},
	}

	onionPacket, err := CreateOnion(message, pathOrdered)
	if err != nil {
		t.Fatalf("Failed to create onion: %v", err)
	}

	t.Logf("Onion Packet created, size: %d bytes", len(onionPacket))

	// 4. Simulation: Hop 1 - Entry Node receives Packet
	t.Log("--- Hop 1: Entry Node ---")
	nextHop1, payload1, err := UnwrapLayer(onionPacket, entryPriv, entryPub)
	if err != nil {
		t.Fatalf("Entry node failed to decrypt: %v", err)
	}
	if nextHop1 != "MID_NODE_ADDR" {
		t.Errorf("Entry node resolved wrong next hop. Got %s, want MID_NODE_ADDR", nextHop1)
	}

	// 5. Simulation: Hop 2 - Middle Node receives payload1
	t.Log("--- Hop 2: Middle Node ---")
	nextHop2, payload2, err := UnwrapLayer(payload1, midPriv, midPub)
	if err != nil {
		t.Fatalf("Mid node failed to decrypt: %v", err)
	}
	if nextHop2 != "EXIT_NODE_ADDR" {
		t.Errorf("Mid node resolved wrong next hop. Got %s, want EXIT_NODE_ADDR", nextHop2)
	}

	// 6. Simulation: Hop 3 - Exit Node receives payload2
	t.Log("--- Hop 3: Exit Node ---")
	nextHop3, payload3, err := UnwrapLayer(payload2, exitPriv, exitPub)
	if err != nil {
		t.Fatalf("Exit node failed to decrypt: %v", err)
	}
	if nextHop3 != "PROVIDER" {
		t.Errorf("Exit node resolved wrong next hop. Got %s, want PROVIDER", nextHop3)
	}

	// 7. Verify Final Payload
	if !bytes.Equal(payload3, message) {
		t.Errorf("Final payload corrupted. Got %s, want %s", string(payload3), string(message))
	} else {
		t.Log("Success! Message traveled through all layers correctly.")
	}
}
