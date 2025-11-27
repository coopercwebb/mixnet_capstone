package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"mini-mix/pkg/crypto"
	"mini-mix/pkg/topology"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

const (
	s3TopologyKey = "topology.json"
	pollInterval  = 10 * time.Second
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables or defaults")
	}

	bucketName := os.Getenv("S3_BUCKET_NAME")
	if bucketName == "" {
		bucketName = "mini-mix-topology"
		log.Println("S3_BUCKET_NAME not set, defaulting to:", bucketName)
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
		log.Println("AWS_REGION not set, defaulting to:", region)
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
	_ = privKey // Will be used for decryption later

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

	for {
		// A. Fetch Topology
		topo, err := fetchTopology(s3Client, bucketName)
		if err != nil {
			log.Printf("Failed to fetch topology: %v (Retrying in %v)", err, pollInterval)
			time.Sleep(pollInterval)
			continue
		}

		// B. Check if I am in it
		found := false
		for _, node := range topo.MixNodes {
			if node.PublicKey == pubKeyStr {
				found = true
				myLayer = node.Layer
				break
			}
		}

		if found {
			fmt.Printf(">>> DISCOVERY SUCCESS! I am listed in Layer %d.\n", myLayer)
			break // Exit loop and start server
		}

		fmt.Printf("... Not yet listed in S3. Waiting for admin to register key: %s\n", pubKeyStr)
		time.Sleep(pollInterval)
	}

	// 4. Start Mixing Logic
	startMixServer(myLayer, privKey)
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

func startMixServer(layer int, privKey *crypto.Key) {
	fmt.Printf("Starting Mix Node Server (Layer %d)...\n", layer)
	fmt.Println("Listening for packets... (Press Ctrl+C to stop)")
	select {} // Placeholder for network listener
}
