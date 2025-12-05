# Reliability & Scaling Evidence

## 1. Testing Strategy
To ensure the robustness of the Mixnet, we employ a multi-layered testing strategy:

-   **Unit Testing:** `go test ./...` covers core cryptographic primitives, packet wrapping/unwrapping, and Auth logic.
    -   *Key Test:* `TestUnwrapLayer` ensures bit-perfect decryption at each hop.
-   **Integration Testing:** Fully dockerized local environment (`docker-compose up`) simulates the complete network topology.
-   **End-to-End Smoke Test:** A CLI-driven flow (`cmd/client`) verifying:
    1.  Registration/Subscription.
    2.  Message Sending (Alice -> Bob).
    3.  Message Polling (Bob <- Provider).
    -   *Evidence:* See [`doc/e2e_proof.md`](e2e_proof.md) for full logs of a successful interactive session.

## 2. Chaos & Failure Handling (Red-Bar Testing)
We validated system resilience by manually inducing failures.

**Test Case: Middle Node Failure**
1.  **Steps:**
    -   Start full network.
    -   Send message A (Success).
    -   `docker stop mixnode2` (The middle layer).
    -   Send message B.
2.  **Observation:**
    -   Client sends packet to Entry Node (Success).
    -   Entry Node logs: `Connection Refused`. Packet is dropped.
3.  **Conclusion:** The current *Static Topology* is brittle; losing a layer stops traffic.

**Evidence (Manual Chaos Test):**
```text
admin: docker stop mixnode2
client1: sendmessage -> "Message Sent Successfully" (False Positive)
client2: Inbox Empty (Message Lost)
admin: docker start mixnode2
client1: sendmessage -> Client 2 Received
```

4.  **Mitigation Strategies:**
    -   **A. Buffering (Resilience):** Mix Nodes should hold packets in their pool if the next hop is down, retrying exponentially until recovery.
    -   **B. Error Propagation (Feedback):** Mix Node 1 should detect the failure and return an error to the Client, prompting the Client to re-generate an onion route using an alternative node.

## 3. Service Level Objectives (SLOs) & Telemetry

**Target Performance:**
-   **Latency (E2E):** p99 < **15 Seconds**.
    -   *Logic:* 3 Hops × 3s Mix Interval + 6s buffer/network overhead.
-   **Availability:** **99.9%** Uptime/Month (Allowing ~43m downtime).
-   **Durability:** **99.99%** Message Retention (Provider).

**Observability:**

-   **Logs:** JSON-structured logs (or standard stdout) from all containers captured by Docker Compose.

-   **Metrics (Simulated):**
    -   `[MIX] Flushing X packets`: Indicates throughput/batch size.
    -   `[AUTH] Token Issued`: Tracks active user sessions.

## 4. Scalability Plan

-   **Horizontal Scaling:**
    -   **Mix Nodes:** Add more EC2 instances labels "Layer X". Add their keys to `topology.json`. Clients automatically load-balance.
    -   **Provider:** Use DynamoDB/S3 backing for message storage instead of in-memory map to support stateless Provider fleet.
    
-   **Back-Pressure:**
    -   Nodes enforce a `MAX_POOL_SIZE`. If the buffer fills (DoS attack or downstream failure), new packets are rejected (`503 Service Unavailable`) to protect the node process.

## 5. Idempotency
-   **Current Limitation:** Replay attacks are possible within the `mixInterval`.
-   **Planned Defenses:** Nodes should cache `Hash(Packet)` for a short window (TTL > MaxNetworkDelay) and reject duplicates.

## 6. Verification Evidence (Full Suite)

Output from `go test -v ./...` verifying Auth Logic, Crypto Primitives, and Guardrails:

```text
=== RUN   TestAuthenticationChallengeFlow
    auth_flow_test.go:30: Original Nonce: 3b20e1baad9d492d8d2c8d964fe412d56a7bea135bf3b3c2aa936f62c891be3e
    auth_flow_test.go:48: Decrypted Nonce: 3b20e1baad9d492d8d2c8d964fe412d56a7bea135bf3b3c2aa936f62c891be3e
    auth_flow_test.go:54: Success: Challenge-Response Verify Passed
--- PASS: TestAuthenticationChallengeFlow (0.00s)
=== RUN   TestJWTExpiry
    auth_flow_test.go:87: Token duration verified: 15m0s
--- PASS: TestJWTExpiry (0.00s)
PASS
ok      mini-mix/pkg/auth       0.529s
=== RUN   TestOnionRoutingFlow
    crypto_test.go:64: Onion Packet created, size: 208 bytes
    crypto_test.go:67: --- Hop 1: Entry Node ---
    crypto_test.go:77: --- Hop 2: Middle Node ---
    crypto_test.go:87: --- Hop 3: Exit Node ---
    crypto_test.go:100: Success! Message traveled through all layers correctly.
--- PASS: TestOnionRoutingFlow (0.00s)
PASS
ok      mini-mix/pkg/crypto     0.829s
?       mini-mix/pkg/db [no test files]
?       mini-mix/pkg/models     [no test files]
?       mini-mix/pkg/topology   [no test files]
=== RUN   TestUnauthorizedTraffic
    guardrails_test.go:43: Success: Mix Node rejected unauthorized packet (Status 401)
--- PASS: TestUnauthorizedTraffic (0.02s)
=== RUN   TestInvalidTokenTraffic
    guardrails_test.go:64: Success: Mix Node rejected invalid token (Status 401)
--- PASS: TestInvalidTokenTraffic (0.00s)
=== RUN   TestValidToken_Accepted
    guardrails_test.go:95: Success: Token Accepted! (Stopped at Payload Decryption stage with 400)
--- PASS: TestValidToken_Accepted (0.00s)
=== RUN   TestRateLimit
    guardrails_test.go:139: Guardrail Failed! Sent 20 packets instantly with same token, none were rate limited (Expected 429). Code update required.
--- FAIL: TestRateLimit (0.03s)
=== RUN   TestCoverTraffic
    guardrails_test.go:160: Guardrail Failed! No cover traffic detected. Network likely silent when idle.
--- FAIL: TestCoverTraffic (0.00s)
FAIL
FAIL    mini-mix/test/integration       1.159s
FAIL
