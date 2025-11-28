# Topology JSON Schema (S3)

This document defines the structure of the `topology.json` file stored in the S3 bucket. This file acts as the **Directory Authority** for the Mini-Mix network. Clients fetch this file to discover active nodes, build onion paths, and locate essential services.

## File Location
`s3://<your-bucket-name>/topology.json`

## JSON Structure

The root object contains service discovery URLs and a list of `nodes`.

```json
{
  "auth_service_url": "<string>", // URL of the Auth Service (http://...)
  "provider_url": "<string>",     // URL of the Mailbox Provider (http://...)
  "nodes": [
    {
      "layer": "<integer>",       // 1 (Entry), 2 (Middle), or 3 (Exit)
      "address": "<string>",      // Public IP:Port of the node
      "public_key": "<string>"    // Base64 encoded NaCl Public Key
    },
    ...
  ]
}
```

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `auth_service_url` | String | The public HTTP URL of the Authentication Service used for logins and subscriptions. |
| `provider_url` | String | The public HTTP URL of the Message Provider (Mailbox) where Exit Nodes deliver messages and clients poll for them. |
| `nodes` | Array | List of active Mix Nodes in the network. |
| `nodes[].layer` | Integer | Determines the node's position in the stratified network. <br> `1`: Entry Node (First Hop) <br> `2`: Middle Node <br> `3`: Exit Node (Last Hop) |
| `nodes[].address` | String | The network address where the node listens for packets. Format: `IP:PORT` (e.g., `54.201.10.5:8080`). |
| `nodes[].public_key` | String | The Curve25519 public key (NaCl Box) used to encrypt onion layers for this node. Must be standard Base64 encoded. |

## Example

```json
{
  "auth_service_url": "http://auth.example.com:8080",
  "provider_url": "http://provider.example.com:8081",
  "nodes": [
    {
      "layer": 1,
      "address": "54.123.45.67:8080",
      "public_key": "mJ7...kL9="
    },
    {
      "layer": 2,
      "address": "32.11.22.33:8080",
      "public_key": "pL0...xX1="
    },
    {
      "layer": 3,
      "address": "101.202.30.40:8080",
      "public_key": "zZ5...qQ2="
    }
  ]
}
```

## Management Workflow (Static)

1.  **Startup:** Admin launches a Mix Node instance. The node logs its Public Key to the console.
2.  **Update:** Admin manually adds the node's details (IP, Port, Key, Layer) to the local `topology.json` and updates service URLs if needed.
3.  **Upload:** Admin uploads the updated `topology.json` to the S3 bucket.
4.  **Discovery:** Clients download the latest JSON to discover services and route messages.
