# System Design Document: "Mini-Mix"

## Abstract

This project implements a simplified, high-latency anonymous messaging system (Mixnet) inspired by Loopix/Nym. It uses a stratified topology of Go-based mix nodes deployed on AWS EC2 instances. It includes an economic model where access is gated by a subscription token (JWT), backed by AWS DynamoDB.

**Deadline:** December 5, 2025

---

## 1. Architecture Overview

The system consists of a static network of 3 layers of Mix Nodes, an S3-backed Directory Authority, an Auth Service (Economic), and Client/Gateway nodes.

### Topology (Stratified)

- **Layer 1 (Entry / Gatekeeper):** 1 Node (Validates Subscriptions)
- **Layer 2 (Middle):** 1 Node
- **Layer 3 (Exit):** 1 Node

### Components

#### Auth Service (The Bank)
- **Persistence:** AWS DynamoDB (Stores UserID, Status, TTL)
- **Endpoint:** `POST /subscribe` - Returns signed JWT (RS256)
- Distributes Public Key to Entry Node

#### Directory Authority (The Map)
- **Service:** AWS S3 (Public Read)
- Hosts `topology.json` (IPs and Public Keys of nodes)

#### Mix Nodes (The Routers)
- Go application on EC2 (t2.micro)
- **Entry Logic:** Validates JWT signature
- **Mixing Logic:** Decrypts layer → Random Delay (Poisson) → Forwards

#### Provider/Gateway (The Mailbox)
- In-memory thread-safe map (`sync.Map`) for message storage

#### Client
- Go script to fetch topology, pay, and construct onion packets

---

## 2. Trust Model & Security Risks

| Component | Trust Assumption | Risk | Mitigation |
|-----------|------------------|------|------------|
| **Directory Authority** | Trusted to provide correct keys | Malicious authority can route traffic to compromised nodes | (Future) Signed topology updates |
| **Mix Nodes** | Honest-but-curious | Traffic Analysis if all nodes collude | Stratified topology (Requires compromising 1 node in every layer) |
| **Auth Service** | Trusted for economics | Can deny service or track payment metadata | Separation of Payment ID vs. Mixnet Traffic (Blind Signatures - Stretch) |
| **Provider** | Trusted for storage | Can see when user is online/polling | Client dummy loops (Cover traffic) |

---

## 3. Cost & Operability Model

### Cost Model (AWS)

#### Idle State
**~$20.00/month** (mostly covered by Free Tier)
- 5x EC2 t2.micro: Free Tier (750 hours)
- DynamoDB: Free Tier (25GB)
- S3: Standard requests (negligible)

#### Surge State (10k Users)
- EC2 Network: $0.09/GB data transfer out
- DynamoDB: WCU Auto-scaling ($1.25 per million writes)

### Operability

- **Back-pressure:** Nodes return `503 Service Unavailable` if internal buffers > 100 messages
- **Kill Switch:** `STOP` flag in `topology.json` forces clients to cease transmission immediately

---

## 4. Data Flow

1. **Subscribe:** Client → Auth Service (DynamoDB Write) → JWT
2. **Topology:** Client → S3 (GET JSON)
3. **Send:** Client → Entry (Auth Check) → Mid → Exit → Provider
4. **Receive:** Recipient → Provider (Poll)

---

## 5. Implementation Plan (Nov 27 - Dec 5)

### Nov 27 (Thu): Crypto & Setup
- Init Go module, crypto package (NaCl Box), models package
- Setup AWS S3 & DynamoDB

### Nov 28 (Fri): Auth Service
- `cmd/auth` with JWT & DynamoDB integration

### Nov 29 (Sat): Mix Node
- `cmd/node` with Decrypt → Delay → Forward logic
- JWT Middleware for Entry layer

### Nov 30 (Sun): Local Integration
- Run full chain locally (Ports 8001-8005)

### Dec 1 (Mon): Cloud Deployment
- Cross-compile (`GOOS=linux`), SCP to EC2, config Security Groups

### Dec 2 (Tue): Full Chain & S3
- Host topology on S3
- Update client to fetch dynamically

### Dec 3 (Wed): Reliability & Docs (Feature Complete)
- **Chaos Test:** Manually stop "Mid" node, verify failure
- **Pipe Noise:** Background dummy traffic
- **Final Report:** Capture logs and generate artifacts

### Dec 4 (Thu): Buffer Day 1
- Emergency bug fixes
- Re-record demo if logs were messy

### Dec 5 (Fri): Buffer Day 2 & Submission
- Final check of the repository
- Submit Capstone

---

## 6. Tech Stack

- **Go 1.21+:** Core Logic
- **AWS SDK v2:** DynamoDB/S3
- **NaCl Box:** Onion Encryption
- **JWT:** Subscription Tokens

---

## 7. Stretch Goal: Auth-Assigned Providers

To improve scalability and security, the Auth Service can act as a Provider load balancer. Instead of a global provider in `topology.json`, users are assigned specific providers upon subscription.

### Workflow
1. **Storage Backend:** A private S3 bucket/DB contains a list of active Provider nodes (URLs + Public Keys). Only the Auth Service can read this.
2. **Subscription:** When a client calls `POST /subscribe`:
   - **Auth Service** checks load/health of providers.
   - **Auth Service** selects a Provider (e.g., `provider-5.mixnet.io`).
   - **Response:** Returns `token` (JWT) AND `assigned_provider_url`.
3. **Client Config:** The client stores this assigned URL locally (e.g., in `.env` or config file) and uses it for polling `GET /messages`.
4. **Routing:** The client constructs onion packets where the final hop instructs the Exit Node to forward to `assigned_provider_url` (Exit nodes must allow outbound traffic to any assigned provider).

### Benefits
- **DDoS Protection:** The list of all storage nodes is not public. Attackers only know their own assigned node.
- **Load Balancing:** New users can be directed to new servers dynamically.
- **Isolation:** Storage failures only affect a subset of users.

---

## 8. Known Limitations

### Absence of Sphinx Packet Format
The current implementation uses a custom onion routing scheme based on NaCL box encryption. While it provides confidentiality and path anonymity, it lacks the advanced features of the Sphinx packet format found in robust mixnets (e.g., Nym, Katzenpost).

**Specific Deficiencies:**
1.  **Variable Packet Size:** Packets shrink as they traverse the network (as layers are stripped). This allows an adversary to correlate incoming and outgoing packets based on size. A robust implementation would use constant-length padded packets.
2.  **Bitwise Linkability:** Without proper re-blinding/padding, packets may be distinguishable.
3.  **No SURBs:** The system currently supports only forward routing. It does not implement Single Use Reply Blocks (SURBs) for anonymous replies.

**Future Improvement:** Replace `pkg/crypto` with `github.com/nymtech/sphinx` or similar to ensure constant packet sizes and bitwise unlinkability.
