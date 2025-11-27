package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mini-mix/pkg/crypto"
	"mini-mix/pkg/topology"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/abiosoft/ishell/v2"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

const (
	s3TopologyKey = "topology.json"
	pollInterval  = 5 * time.Second
)

// Clients need to store state
type ClientState struct {
	PubKey      *crypto.Key
	PrivKey     *crypto.Key
	PubKeyStr   string
	Topology    *topology.Topology
	TopologyMux sync.RWMutex
	Friends     map[string]string // Alias -> PubKeyStr
	FriendsMux  sync.RWMutex
}

func main() {
	// 1. Config & Init
	_ = godotenv.Load() // Ignore error if missing

	bucketName := os.Getenv("S3_BUCKET_NAME")
	if bucketName == "" {
		bucketName = "mini-mix-topology"
	}
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	endpoint := os.Getenv("S3_ENDPOINT")

	// 2. Crypto Setup
	pub, priv, err := crypto.NewKeyPair()
	if err != nil {
		log.Fatalf("Failed to gen keys: %v", err)
	}
	state := &ClientState{
		PubKey:    pub,
		PrivKey:   priv,
		PubKeyStr: base64.StdEncoding.EncodeToString(pub[:]),
		Friends:   make(map[string]string),
	}

	// 3. S3 Setup
	cfg, _ := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
	)

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
		// Suppress "Response has no supported checksum" warning
		o.DisableLogOutputChecksumValidationSkipped = true
	})

	// 4. Start Topology Poller (Background)
	go pollTopology(s3Client, bucketName, state)

	// 5. Start Interactive Shell
	shell := ishell.New()
	shell.Println("Mini-Mix Client Started.")
	shell.Println("Waiting for network topology...")

	// Command: pubkey
	shell.AddCmd(&ishell.Cmd{
		Name: "pubkey",
		Help: "Show my public key",
		Func: func(c *ishell.Context) {
			c.Printf("My Public Key: %s\n", state.PubKeyStr)
		},
	})

	// Command: addfriend
	shell.AddCmd(&ishell.Cmd{
		Name: "addfriend",
		Help: "Add a contact: addfriend <alias> <pubkey>",
		Func: func(c *ishell.Context) {
			if len(c.Args) != 2 {
				c.Println("Usage: addfriend <alias> <pubkey>")
				return
			}
			alias := c.Args[0]
			key := c.Args[1]

			state.FriendsMux.Lock()
			state.Friends[alias] = key
			state.FriendsMux.Unlock()
			c.Printf("Added friend '%s'\n", alias)
		},
	})

	// Command: sendmessage
	shell.AddCmd(&ishell.Cmd{
		Name: "sendmessage",
		Help: "Send anonymous message: sendmessage <alias> <msg>",
		Func: func(c *ishell.Context) {
			// Check Topology
			state.TopologyMux.RLock()
			topo := state.Topology
			state.TopologyMux.RUnlock()

			if topo == nil {
				c.Println("Error: Network topology not yet ready. Please wait.")
				return
			}

			if len(c.Args) < 2 {
				c.Println("Usage: sendmessage <alias> <message...>")
				return
			}
			alias := c.Args[0]
			msgRaw := strings.Join(c.Args[1:], " ")

			// Check Friend
			state.FriendsMux.RLock()
			recipientKeyStr, ok := state.Friends[alias]
			state.FriendsMux.RUnlock()

			if !ok {
				c.Printf("Error: Unknown friend '%s'. Use addfriend first.\n", alias)
				return
			}

			// Decode Recipient Key
			recipientKeyBytes, err := base64.StdEncoding.DecodeString(recipientKeyStr)
			if err != nil || len(recipientKeyBytes) != 32 {
				c.Println("Error: Invalid recipient public key format")
				return
			}
			var recipientPubKey crypto.Key
			copy(recipientPubKey[:], recipientKeyBytes)

			// --- ONION CONSTRUCTION ---
			// 1. Select Path
			entryAddr, path, err := topo.GetRandomPath()
			if err != nil {
				c.Printf("Error building path: %v\n", err)
				return
			}

			// 2. Encrypt Destination Layer (End-to-End)
			e2ePayload, err := crypto.EncryptAnonymous([]byte(msgRaw), &recipientPubKey)
			if err != nil {
				c.Printf("Error encrypting payload: %v\n", err)
				return
			}

			// 3. Wrap in Onion Layers (Routing)
			// FIX: Append Recipient Key to Last Hop for Provider Delivery
			if len(path) > 0 {
				lastHopIdx := len(path) - 1
				path[lastHopIdx].NextHop = "PROVIDER:" + recipientKeyStr
			}

			onionPacket, err := crypto.CreateOnion(e2ePayload, path)
			if err != nil {
				c.Printf("Error creating onion: %v\n", err)
				return
			}

			// 4. Send to Entry Node
			c.Printf(" >> Sending Loopix Packet (%d bytes) via %s...\n", len(onionPacket), entryAddr)

			// Target URL: http://<EntryNodeAddress>/packet
			// We assume EntryNodeAddress is "host:port" logic from topology
			entryURL := fmt.Sprintf("http://%s/packet", entryAddr)

			// Payload struct expected by Mix Nodes
			postData := map[string]string{
				"payload": base64.StdEncoding.EncodeToString(onionPacket),
			}

			if err := sendJSON(entryURL, postData); err != nil {
				c.Printf("Error sending packet: %v\n", err)
			} else {
				c.Println(" >> Message Sent Successfully!")
			}
		},
	})

	// 6. Start Provider Poller (Receive Messages)
	// Polls http://provider:8081/messages?key=<MyKey>
	go pollMessages(state)

	shell.Run()
}

// --- Helpers ---

func sendJSON(url string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status: %s", resp.Status)
	}
	return nil
}

func pollMessages(state *ClientState) {
	// Assuming Provider is running on provider:8081 (Docker) or localhost:8081
	// For simplicity, hardcoded provider URL or could be from config.
	providerBaseURL := "http://provider:8081"
	if os.Getenv("PROVIDER_URL") != "" {
		providerBaseURL = os.Getenv("PROVIDER_URL")
	}

	for {
		// Sleep first to avoid spamming on startup
		time.Sleep(10 * time.Second)

		// Construct URL: /messages?key=<MyKey>
		// Note: key needs to be URL encoded properly if it contains special chars,
		// but Base64 standard usually has + and / which are somewhat safe in query params if careful,
		// strictly should use URLEncoding.
		// My key is StdEncoding. Let's manually replace + with %2B just in case or use url.QueryEscape.
		// Simpler: Client sends Base64RawURL or just RecipientKeyStr (Standard).
		// Gin handles standard base64 in query params usually okay.

		// Fix: URL Encode the key to handle special chars like '+' being read as space
		safeKey := url.QueryEscape(state.PubKeyStr)
		endpoint := fmt.Sprintf("%s/messages?key=%s", providerBaseURL, safeKey)
		resp, err := http.Get(endpoint)
		if err != nil {
			// Silent fail in background (or verbose log)
			continue
		}

		if resp.StatusCode == http.StatusOK {
			var response struct {
				Messages []string `json:"messages"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&response); err == nil {
				if len(response.Messages) > 0 {
					fmt.Printf("\n[INBOX] You received %d new message(s)!\n", len(response.Messages))
					for i, encMsg := range response.Messages {
						// Decrypt E2E
						cipherBytes, _ := base64.StdEncoding.DecodeString(encMsg)
						// UnwrapLayer logic or DecryptAnonymous?
						// E2E encryption uses EncryptAnonymous.
						// So we use UnwrapLayer or DecryptAnonymous.
						// Since there is no NextHop in E2E layer, just DecryptAnonymous or Unwrap and ignore hop.
						// UnwrapLayer expects length prefix etc.
						// E2E payload was created with: e2ePayload, err := crypto.EncryptAnonymous([]byte(msgRaw), &recipientPubKey)
						// This is raw crypto.EncryptAnonymous output.
						// It does NOT have the 2-byte length header + NextHop string that CreateOnion adds.
						// So we must use crypto.DecryptAnonymous directly.

						// Since EncryptAnonymous prepends ephemeral key, DecryptAnonymous handles it.
						// But wait, DecryptAnonymous needs the ephemeral public key.
						// In standard NaCl Box, invalid assumption?
						// `box.OpenAnonymous` expects the message to be [EphemeralPubKey + Ciphertext].
						// `box.SealAnonymous` produces exactly that.
						// So `crypto.DecryptAnonymous(cipherBytes, myPriv, myPub)` should work.
						// Wait, why does my wrapper take `myPub`?
						// `box.OpenAnonymous` needs it to verify.

						decodedMsg, err := crypto.DecryptAnonymous(cipherBytes, state.PrivKey, state.PubKey)
						if err != nil {
							fmt.Printf("  Msg %d: [Decryption Failed]\n", i+1)
						} else {
							fmt.Printf("  Msg %d: %s\n", i+1, string(decodedMsg))
						}
					}
					fmt.Print(">>> ") // Reprompt
				}
			}
		}
		resp.Body.Close()
	}
}

func pollTopology(client *s3.Client, bucket string, state *ClientState) {
	for {
		resp, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(s3TopologyKey),
		})
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			topo, err := topology.ParseTopology(body)
			if err == nil {
				state.TopologyMux.Lock()
				// Simple check to see if this is the first load
				wasEmpty := state.Topology == nil
				state.Topology = topo
				state.TopologyMux.Unlock()

				if wasEmpty {
					fmt.Println("\n>>> Network Topology Successfully Loaded! You can now use 'sendmessage'.")
					fmt.Print(">>> ") // Restore prompt
				}
			}
		}
		time.Sleep(pollInterval)
	}
}
