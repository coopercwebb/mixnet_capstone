# Mini-Mix: Anonymous Messaging Network

A high-latency Mixnet implementation in Go, featuring onion routing, stratified topology, and crypto-economic access control.

## 🚀 Quick Start (Demo Branch)

This branch is configured for a **Zero-Touch** startup. Keys, topology, and S3 buckets are preloaded.

### 1. Requirements
- **Docker Desktop**
- **Go 1.25+** (Only required for running compliance tests)

### 2. Launch System
Start the entire network (Auth, Provider, Mix Nodes, S3, Database):
```bash
docker compose up -d --build
```
*Wait ~15 seconds for the S3 Setup container to initialize the topology.*

### 3. Run Guardrail Tests
Verify the system security and identify known privacy gaps (Ethics Debts) by running the integration suite against the live environment:
```bash
go test -v ./test/integration/...
```
**Expected Output:**
- `TestUnauthorizedTraffic`: **PASS** (Green) - System rejects unauthenticated packets.
- `TestRateLimit`: **FAIL** (Red) - Confirms "Rate Limiting" debt (missing feature).
- `TestCoverTraffic`: **FAIL** (Red) - Confirms "Cover Traffic" debt (missing feature).

---

## 💬 Interactive Demo

The system launches two clients (`client1` and `client2`) that are **pre-friended** locally.

### Step A: Login Client 1 (alice)
1. Open a new terminal:
   ```bash
   docker exec -it capstone_webb47-client1-1 ./client
   ```
2. Type `subscribe` to pay and login.
   ```text
   >>> subscribe
   ... Payment Successful.
   >>> Logged In Successfully!
   ```
3. Keep this window open to receive messages.

### Step B: Login Client 2 (bob)
1. Open a second terminal:
   ```bash
   docker exec -it capstone_webb47-client2-1 ./client
   ```
2. Type `subscribe`.
3. Send a message to Client 1 (Alias `alice` is pre-configured):
   ```text
   >>> sendmessage alice Hello Mixnet!
   ```

*(If you want to test the manual friendadding flow, run `resetkeys` on both clients to wipe identity and start fresh using `pubkey` and `addfriend`.)*

---

## 📂 Technical Artifacts (Grading Reference)

| Domain | Artifacts | Description |
| :--- | :--- | :--- |
| **Architecture** | [`design.md`](design.md) | System diagrams, Trust Model, Threat Analysis. |
| **Privacy** | [`doc/privacy_impact_assessment.md`](doc/privacy_impact_assessment.md) | PIA, Data Inventory, Linkability Risks. |
| **Compliance** | [`doc/privacy_clause_control.md`](doc/privacy_clause_control.md) | Clause → Control → Test mapping. |
| **Operations** | [`doc/cost_operability.md`](doc/cost_operability.md) | Cost model ($5/mo), Runbooks, Monetization. |
| **Reliability** | [`doc/reliability.md`](doc/reliability.md) | Testing Strategy, Chaos Engineering Logs. |
| **Evidence** | [`doc/e2e_proof.md`](doc/e2e_proof.md) | Full log trace of successful transmission. |
| **Ethics** | [`doc/ethics_debt_ledger.md`](doc/ethics_debt_ledger.md) | Tracking of technological debts (e.g. Traffic Analysis). |
| **Dev Log** | [`socratic_log.md`](socratic_log.md) | AI collaboration and decision log. |

---

## Project Structure
- `cmd/` - Entry points (Client, Mixnode, Auth, Provider).
- `pkg/` - Core logic (Crypto, Topology, Auth).
- `test/` - Integration tests.
- `demo_data/` - Pre-generated keys and topology for this demo.
