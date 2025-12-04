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
	"os"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/abiosoft/ishell/v2"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	s3TopologyKey = "topology.json"
	pollInterval  = 60 * time.Second
)

// Clients need to store state
type ClientState struct {
	PubKey      *crypto.Key
	PrivKey     *crypto.Key
	PubKeyStr   string
	Token       string
	Topology    *topology.Topology
	TopologyMux sync.RWMutex
	Friends     map[string]string // Alias -> PubKeyStr
	FriendsMux  sync.RWMutex
}

func main() {
	// 1. Config & Init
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
	// Check for existing keys in /data/identity or local 'client_identity'
	keyPrefix := "client_identity"
	if _, err := os.Stat("/data"); err == nil {
		keyPrefix = "/data/client_identity"
	}

	pub, priv, err := crypto.EnsureKeyPair(keyPrefix)
	if err != nil {
		log.Fatalf("Failed to load/gen keys: %v", err)
	}
	state := &ClientState{
		PubKey:    pub,
		PrivKey:   priv,
		PubKeyStr: base64.StdEncoding.EncodeToString(pub[:]),
		Friends:   make(map[string]string),
	}

	// Load friends from disk if available
	friendsFile := keyPrefix + "_friends.json"
	if friendsData, err := os.ReadFile(friendsFile); err == nil {
		var friends map[string]string
		if err := json.Unmarshal(friendsData, &friends); err == nil {
			state.Friends = friends
			log.Printf("Loaded %d friends from %s", len(friends), friendsFile)
		}
	}

	// 3. S3 Setup
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region),
	)
	if err != nil {
		log.Fatalf("Failed to load SDK config: %v", err)
	}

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
	shell.Println("Type \"tutorial\" for a quick start guide.")
	shell.Println("Type \"help\" for a list of all commands.")

	// Command: tutorial
	shell.AddCmd(&ishell.Cmd{
		Name: "tutorial",
		Help: "Show end-to-end usage guide",
		Func: func(c *ishell.Context) {
			c.Println(`
=== Mini-Mix End-to-End Tutorial ===

1. Initial Setup (Wait for Topology)
   - The client automatically downloads the network map from S3.
   - Wait until you see "Network Topology was Altered" or similar logs.

2. Account Creation & Login
   - Run: 'subscribe'
   - This simulates a payment to the network and performs a secure login.
   - You will receive an access token valid for 15 minutes (auto-refreshed).

3. Adding Contacts
   - You need the Public Key of your recipient. Ask them to run 'pubkey'.
   - Run: 'addfriend <alias> <their_public_key>'
   - Example: 'addfriend alice <key_string>'

4. Sending Messages
   - Run: 'sendmessage <alias> <your secure message>'
   - The message is onion-encrypted and routed through 3 mix nodes before delivery.

5. Receiving Messages
   - The client polls the provider automatically.
   - New messages will appear in your console as they arrive.
`)
		},
	})

	// Command: pubkey
	shell.AddCmd(&ishell.Cmd{
		Name: "pubkey",
		Help: "Show my public key",
		Func: func(c *ishell.Context) {
			c.Printf("My Public Key: %s\n", state.PubKeyStr)
		},
	})

	// Command: resetkeys
	shell.AddCmd(&ishell.Cmd{
		Name: "resetkeys",
		Help: "Force generate new keys (WARNING: wipes old identity)",
		Func: func(c *ishell.Context) {
			c.Println("Generating NEW keys...")
			newPub, newPriv, err := crypto.GenerateAndSaveKeyPair(keyPrefix)
			if err != nil {
				c.Printf("Error generating keys: %v\n", err)
				return
			}
			state.PubKey = newPub
			state.PrivKey = newPriv
			state.PubKeyStr = base64.StdEncoding.EncodeToString(newPub[:])
			// Revoke current session
			state.Token = ""
			c.Printf("New Identity Created! Public Key: %s\n", state.PubKeyStr)
			c.Println("NOTE: You must re-subscribe/register with the network.")
		},
	})

	// Command: subscribe
	shell.AddCmd(&ishell.Cmd{
		Name: "subscribe",
		Help: "Pay for (or renew) subscription and login",
		Func: func(c *ishell.Context) {
			// Get Auth URL from Topology
			state.TopologyMux.RLock()
			if state.Topology == nil {
				state.TopologyMux.RUnlock()
				c.Println("Error: Topology not yet loaded. Please wait.")
				return
			}
			baseURL := state.Topology.AuthServiceURL
			state.TopologyMux.RUnlock()

			if baseURL == "" {
				c.Println("Error: auth_service_url not found in topology.")
				return
			}

			c.Println("Contacting Auth Service (Payment)...")

			// 1. Payment Step
			payBody, _ := json.Marshal(map[string]string{
				"pub_key": state.PubKeyStr,
			})
			payResp, err := http.Post(baseURL+"/subscribe", "application/json", bytes.NewBuffer(payBody))
			if err != nil {
				c.Printf("Payment Service failed: %v\n", err)
				return
			}
			payResp.Body.Close()
			if payResp.StatusCode != http.StatusOK {
				c.Printf("Payment failed: %s\n", payResp.Status)
				return
			}
			c.Println("Payment Successful. Authenticating...")

			// 2. Login Step
			if err := authenticate(state); err != nil {
				c.Printf("Authentication failed: %v\n", err)
			} else {
				c.Printf(">>> Logged In Successfully! Token sequence: %s...\n", state.Token[:15])
			}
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
			// Persist friends
			data, _ := json.Marshal(state.Friends)
			_ = os.WriteFile(keyPrefix+"_friends.json", data, 0600)
			state.FriendsMux.Unlock()
			c.Printf("Added friend '%s'\n", alias)
		},
	})

	// Command: listfriends
	shell.AddCmd(&ishell.Cmd{
		Name: "listfriends",
		Help: "List all friends",
		Func: func(c *ishell.Context) {
			state.FriendsMux.RLock()
			defer state.FriendsMux.RUnlock()
			if len(state.Friends) == 0 {
				c.Println("No friends added yet.")
				return
			}
			c.Println("Friends List:")
			for alias, key := range state.Friends {
				c.Printf(" - %s: %s...\n", alias, key[:15])
			}
		},
	})

	// Command: delfriend
	shell.AddCmd(&ishell.Cmd{
		Name: "delfriend",
		Help: "Remove a friend: delfriend <alias>",
		Func: func(c *ishell.Context) {
			if len(c.Args) != 1 {
				c.Println("Usage: delfriend <alias>")
				return
			}
			alias := c.Args[0]

			state.FriendsMux.Lock()
			if _, ok := state.Friends[alias]; !ok {
				state.FriendsMux.Unlock()
				c.Printf("Friend '%s' not found.\n", alias)
				return
			}
			delete(state.Friends, alias)
			// Persist
			data, _ := json.Marshal(state.Friends)
			_ = os.WriteFile(keyPrefix+"_friends.json", data, 0600)
			state.FriendsMux.Unlock()
			c.Printf("Removed friend '%s'\n", alias)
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
			// Attach Token if we have one (required by Layer 1)
			postData := map[string]string{
				"payload": base64.StdEncoding.EncodeToString(onionPacket),
				"token":   state.Token,
			}

			if err := sendJSON(entryURL, postData); err != nil {
				c.Printf("Error sending packet: %v\n", err)
			} else {
				c.Println(" >> Message Sent Successfully!")
			}
		},
	})

	// 6. Start Provider Poller (Receive Messages)
	// Polls http://<ProviderAddress>/messages?key=<MyKey>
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
	for {
		time.Sleep(10 * time.Second)

		// Get Provider URL from Topology (Refresh on every tick in case it changes)
		state.TopologyMux.RLock()
		if state.Topology == nil {
			state.TopologyMux.RUnlock()
			continue
		}
		providerBaseURL := state.Topology.ProviderURL
		state.TopologyMux.RUnlock()

		if providerBaseURL == "" {
			continue
		}
		endpoint := fmt.Sprintf("%s/messages", providerBaseURL)

		req, _ := http.NewRequest("GET", endpoint, nil)
		if state.Token != "" {
			req.Header.Set("Authorization", "Bearer "+state.Token)
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			continue // Network error
		}

		// Handle Token Expiry: Auto-Refresh
		if resp.StatusCode == http.StatusUnauthorized {
			resp.Body.Close()
			// Attempt to re-authenticate silently
			if err := authenticate(state); err == nil {
				// Retry ONCE
				reqRetry, _ := http.NewRequest("GET", endpoint, nil)
				reqRetry.Header.Set("Authorization", "Bearer "+state.Token)
				if respRetry, errRetry := http.DefaultClient.Do(reqRetry); errRetry == nil {
					resp = respRetry
				} else {
					continue
				}
			} else {
				// Auth failed, do nothing (wait for manual subscribe or next tick)
				continue
			}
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

// authenticate performs the Challenge-Response flow to get a fresh token
func authenticate(state *ClientState) error {
	state.TopologyMux.RLock()
	if state.Topology == nil {
		state.TopologyMux.RUnlock()
		return fmt.Errorf("topology not loaded")
	}
	baseURL := state.Topology.AuthServiceURL
	state.TopologyMux.RUnlock()

	if baseURL == "" {
		return fmt.Errorf("auth_service_url not in topology")
	}

	// --- Step 1: Request Challenge ---
	reqBody, _ := json.Marshal(map[string]string{
		"pub_key": state.PubKeyStr,
	})

	initResp, err := http.Post(baseURL+"/auth/init", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("auth service unreachable: %v", err)
	}
	defer initResp.Body.Close()

	if initResp.StatusCode != http.StatusOK {
		// Possibly expired
		return fmt.Errorf("auth init failed: %s (Subscription likely expired)", initResp.Status)
	}

	var challenge struct {
		Challenge string `json:"challenge"` // Encrypted Nonce
	}
	if err := json.NewDecoder(initResp.Body).Decode(&challenge); err != nil {
		return fmt.Errorf("invalid challenge response: %v", err)
	}

	// --- Step 2: Decrypt Challenge ---
	cipherBytes, err := base64.StdEncoding.DecodeString(challenge.Challenge)
	if err != nil {
		return fmt.Errorf("bad base64 challenge: %v", err)
	}

	nonceBytes, err := crypto.DecryptAnonymous(cipherBytes, state.PrivKey, state.PubKey)
	if err != nil {
		return fmt.Errorf("decryption failed: %v", err)
	}
	nonce := string(nonceBytes)

	// --- Step 3: Verify & Get Token ---
	verBody, _ := json.Marshal(map[string]string{
		"pub_key": state.PubKeyStr,
		"nonce":   nonce,
	})

	verResp, err := http.Post(baseURL+"/auth/verify", "application/json", bytes.NewBuffer(verBody))
	if err != nil {
		return fmt.Errorf("auth verify request failed: %v", err)
	}
	defer verResp.Body.Close()

	if verResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(verResp.Body)
		return fmt.Errorf("auth verify rejected: %s -- %s", verResp.Status, string(body))
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(verResp.Body).Decode(&result); err != nil {
		return fmt.Errorf("invalid token response: %v", err)
	}

	state.Token = result.Token
	return nil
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
				// Simple check to see if the topology was altered
				wasAltered := !reflect.DeepEqual(state.Topology, topo)

				if wasAltered {
					state.Topology = topo
				}
				state.TopologyMux.Unlock()

				if wasAltered {
					fmt.Println("\n>>> SYSTEM: Network Topology was Altered.")
					fmt.Print(">>> ") // Restore prompt
				}
			}
		}
		time.Sleep(pollInterval)
	}
}
