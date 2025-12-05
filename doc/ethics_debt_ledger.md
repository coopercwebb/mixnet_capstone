# Ethics Debt Ledger

**Status Key:**
🔴 **Risk/Debt:** Feature missing or control failing.
🟡 **Partial:** Mitigated but relies on trust or has edge cases.
🟢 **Resolved:** Enforced by code/infrastructure.

| Status | Risk / Promise | Who it Protects | Control Owner | Acceptance Test | Enforcement Point | Next Action | Last Reviewed |
| :---: | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 🔴 | **Rate Limiting (DoS)** | Service Availability | Entry Node | `TestRateLimit` | Middleware | Implement request throttling (e.g., Token Bucket). | 2025-12-04 |
| 🔴 | **Cover Traffic** | Anonymity Set | Mix Nodes | `TestCoverTraffic` | Mix Logic | Implement dummy packet generation to hide real volume. | 2025-12-04 |
| 🔴 | **Data Retention (Purge)** | Provider Reliability | Provider | Disk Usage Check | Cron Job | Implement TTL deletion for messages > 30 days. | 2025-12-04 |
| 🔴 | **Route Resilience** | Reliability | Mix Nodes | Chaos Test (Node Stop) | Routing Logic | Implement Error Feedback (Mix->Client) to trigger route regeneration. | 2025-12-04 |
| 🔴 | **Pymnt ID Correlation** | User Anonymity | Auth Service | Blind Signature Verify | Auth/Token Issue | Implement Blind Signatures so Auth cannot link Payment -> Token. | 2025-12-04 |
| 🔴 | **Traffic Analysis (Size)** | User Anonymity | Mix Nodes | Packet Length Check | Mix Node Logic | Implement Sphinx Packet Format (constant size padding). | 2025-12-04 |
| 🟡 | **Topology Integrity** | Network Trust | Dir. Authority | Signature Check | Client/Node Poll | Sign `topology.json` with Admin Private Key; Clients verify. | 2025-12-04 |
| 🟢 | **Confidentiality** | Sender Content | Mix Nodes | `TestUnwrapLayer` | Application Logic | Enforced by `pkg/crypto` NaCl implementation. | 2025-12-04 |
| 🟢 | **Auth-Gated Access** | Network Availability | Mix Node L1 | `TestJWTValidation` | L1 Entry Point | Enforced by JWT Middleware on Entry Nodes. | 2025-12-04 |

## Debt Descriptions

### 1. Rate Limiting (DoS) (🔴)

**Risk:** A single malicious user can flood the network, degrading service for others.

**Proof:** `TestRateLimit` sends 20 packets/sec and is not rejected.

### 2. Cover Traffic (🔴)

**Risk:** An adversary monitoring network volume can correlating incoming bursts with outgoing bursts.

**Proof:** `TestCoverTraffic` detects 0 packets when no user traffic is present. (Expectation: Constant baseline volume).

### 3. Data Retention / Purge (🔴)

**Risk:** Provider storage grows indefinitely. Old messages (e.g., > 30 days) clutter the system and increase liability if subpoenaed.

**Mitigation:** Configure a TTL on the message database or a nightly cron job to delete `WHERE created_at < NOW() - 30d`.

### 4. Route Resilience (🔴)

**Risk:** If a middle node fails, traffic is silently dropped. Clients are unaware and cannot retry effectively.

**Proof:** Manual Chaos Test (See `reliability.md`) shows false success on client side despite node failure.

**Mitigation:** Implementing SURBs or Error Packets so the Mix Node can notify the sender of failure, triggering a route refresh.

### 5. Payment ID Correlation (🔴)

**Risk:** The Auth Service knows the identity of the payer (e.g., Credit Card info) and issues the JWT. If the Auth Service colludes with the Entry Node, they can deanonymize the user entry point.

**Mitigation (Planned):** Blind Signatures (Chaum).

### 6. Traffic Analysis / Packet Size (🔴)

**Risk:** Onion layers are stripped at each hop. A 3-layer packet is larger than a 1-layer packet. An observer watching Ingress vs Egress size can correlate packets.

**Mitigation (Planned):** Constant-length packets (Sphinx).

### 7. Topology Integrity (🟡)

**Risk:** An attacker compromising the S3 bucket could allow them to inject malicious nodes into the topology.

**Mitigation (Verified):** Currently relies on AWS IAM security for S3 write access. Future: Cryptographic signature of the topology file.

## Appendix: Red-Bar Test Evidence

Output from `go test -v ./test/integration/...` (2025-12-04):

```text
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
--- FAIL: TestRateLimit (0.04s)
=== RUN   TestCoverTraffic
    guardrails_test.go:160: Guardrail Failed! No cover traffic detected. Network likely silent when idle.
--- FAIL: TestCoverTraffic (0.00s)
FAIL
FAIL    mini-mix/test/integration       0.502s
FAIL
