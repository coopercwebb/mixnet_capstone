# Mini-Mix

A simplified, high-latency anonymous messaging system (Mixnet) in Go.

## How it Works
Mini-Mix decouples **sender identity** (who sent it) from **message metadata** (when/where it was sent) to protect against network analysis.

1.  **Preparation:** Alice wants to send an anonymous message to Bob. She polls the **Directory Authority** (S3) to get the current network topology (list of active Mix Nodes and their keys).
2.  **Onion Encryption:** Alice's client selects a random path through the network (e.g., Node A -> Node B -> Node C). She wraps the message in multiple layers of encryption (like an onion). Layer 1 is for Node A, Layer 2 for Node B, etc.
3.  **Mixing:** She sends the packet to Node A.
    -   Node A peels off its layer, waits a random amount of time (Poisson delay), and forwards it to Node B.
    -   Node B peels its layer, mixes, and forwards to Node C.
    -   This **Mixing** and **Delaying** makes it mathematically difficult for an observer to correlate incoming packets with outgoing ones.
4.  **Delivery:** The final Exit Node delivers the payload to a **Mailbox Provider**.
5.  **Retrieval:** Bob periodically polls the Provider to retrieve messages encrypted for him.

**Benefit:** Even if an attacker monitors the network traffic, they cannot easily trace the message back from Bob to Alice, preserving privacy in a way that standard encryption (TLS/Signal) cannot.

## Project Structure
- `cmd/` - Application entry points
  - `mixnode` - The mix server
  - `client` - User client
  - `auth` - Auth & Subscription service
  - `provider` - Mailbox provider
- `pkg/` - Shared libraries

## Technical Artifacts

This repository contains the following design and compliance documents:

### System & Architecture
-   **[`design.md`](design.md):** Complete system architecture diagrams, trust model, and data flow analysis.
-   **[`doc/cost_operability.md`](doc/cost_operability.md):** Operational cost modeling, monetization guardrails ($5 sub), and incident response runbooks.

### Privacy & Ethics
-   **[`doc/privacy_impact_assessment.md`](doc/privacy_impact_assessment.md):** Data inventory and linkability risk analysis (PIA).
-   **[`doc/privacy_clause_control.md`](doc/privacy_clause_control.md):** Mapping of privacy promises (Clauses) to technical enforcement (Controls) and verification (Tests).
-   **[`doc/ethics_debt_ledger.md`](doc/ethics_debt_ledger.md):** Tracking of ethical/technical debts (e.g., Cover Traffic) and mitigation status.

### Reliability & Verification
-   **[`doc/reliability.md`](doc/reliability.md):** Testing strategy, Chaos Engineering notes (Node Failure), and Scalability plans.
-   **[`doc/e2e_proof.md`](doc/e2e_proof.md):** Log evidence of a successful end-to-end messsage delivery (Smoke Test).
-   **[`socratic_log.md`](socratic_log.md):** Development log tracking architectural pivots and AI collaboration.

## Requirements 

- [Docker Desktop](https://docs.docker.com/compose/install/)
- **Go 1.25+** (Required for running tests and client locally)

**Install Go:**
- **macOS (Homebrew):**
  ```bash
  brew install go
  ```
- **Linux (Debian/Ubuntu):**
  ```bash
  sudo apt-get update && sudo apt-get install -y golang-go
  ```


## Running Locally (Docker Compose)

**Note:** All commands (e.g., `docker compose`, etc.) must be executed from the project's **root working directory** (`capstone_webb47/`) where the `docker-compose.yml` file is located. Running commands from subdirectories will cause configuration and file not found errors.

**Services:**
- **MinIO Console:** http://localhost:9001 (User: `minioadmin`, Pass: `minioadmin`)
- **Auth Service:** http://localhost:8082 (Internal: `auth:8080`)
- **Provider:** http://localhost:8081

### Workflow

> **Tip:** For a simplified **Zero-Touch Startup** (pre-loaded keys and topology), checkout the `demo` branch and follow its README. The workflow below reflects a production-like setup where manual configuration is required to understand system internals.

To simulate the full network (3 Mix Nodes + Auth + Provider + Database + MinIO) locally:

1. Run `docker compose up -d`.
2. **Create Bucket**: Go to the MinIO Console (http://localhost:9001), login, and create a bucket named `mini-mix-topology`.
3. Watch the logs of `mixnode1`, `mixnode2`, `mixnode3`. They will print their generated public keys.
4. Copy `example_topology.json` to `topology.json`.
5. **Update Topology**:
   - Update `nodes` with the keys from step 3.
   - Ensure `auth_service_url` is `http://auth:8080`.
   - Ensure `provider_url` is `http://provider:8081`.
6. Upload `topology.json` to the `mini-mix-topology` bucket in MinIO (via browser or CLI).

### Interactive Clients

The compose file starts two client containers (`client1` and `client2`) that stay running. To interact with them:

**1. Access Client 1:**
```bash
docker exec -it $(docker-compose ps -q client1) ./client
```
*Inside shell:*
- Run `tutorial` to see the guide.
- Run `subscribe` (**Required**) to pay and login.
- Run `pubkey` (Copy this key for Client 2).

**2. Access Client 2:**
```bash
docker exec -it $(docker-compose ps -q client2) ./client
```
*Inside shell:*
- Run `subscribe` (**Required**) to pay and login.
- Run `addfriend bob <Client1Key>`
- Run `sendmessage bob Hello from Client 2!`

**3. Receive Message:**
Check Client 1's terminal. It polls automatically and will display the message once it traverses the mixnet.

## Testing (Red/Green Bar)

Ensure all of the setup above is complete before attempting integration testing (ex. network topology setup).

To run the full suite of unit and integration tests (including Security Guardrails):

1. **Ensure Environment is UP:** (Integration tests hit the running containers)
   ```bash
   docker compose up -d --build
   ```
2. **Run Tests:**
   ```bash
   go test -v ./...
   ```
   *Expected Result:* 
   - `pkg/crypto`: PASS (Unit tests)
   - `test/integration`: PASS/FAIL (Guardrails)
     - `TestUnauthorizedTraffic`: PASS (Green - Guardrail Active)
     - `TestRateLimit`: FAIL (Red Bar - Debt Identified)
     - `TestCoverTraffic`: FAIL (Red Bar - Debt Identified)
