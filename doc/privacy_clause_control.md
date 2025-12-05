# Clause → Control → Test (Privacy Guardrails)

This document maps our core privacy promises (Clauses) to technical implementations (Controls) and verification methods (Tests).

## 1. No Single Point of Knowledge

**Clause:** "No single node in the mixnet knows both the Sender and the Receiver."

**Control:** Stratified Topology with Onion Encryption (NaCl Box).

-   **Enforcement:** `pkg/crypto` enforces layered encryption. Entry node only sees Sender + Mid Node. Exit node only sees Mid Node + Receiver.
**Test:**
-   **Unit Test:** `pkg/crypto/crypto_test.go` -> `TestUnwrapLayer`
-   **Procedure:**
    1.  Create a mock packet with 3 layers.
    2.  Attempt to decrypt inner payload from outer layer keys.
    3.  **Assert:** Decryption fails; inner payload is opaque garbage bytes to the outer node.

## 2. Message Confidentiality at Rest

**Clause:** "Messages stored by the Provider are unreadable to the Provider."
**Control:** End-to-End Encryption. The final payload delivered to the Provider is encrypted with the Receiver's Public Key.

**Test:**

-   **Manual Test:**
    1.  Send a message "Hello World" to Alice via the Mixnet.
    2.  Inspect the Provider's internal state (or API response `GET /messages`).
    3.  **Assert:** The payload is Base64 Ciphertext, not "Hello World".

## 3. Unauthorized Access Prevention

**Clause:** "Only paid subscribers can unknowingly inject traffic into the network."

**Control:** JWT Validation at Entry Node (Layer 1).

**Test:**
-   **Integration Test:**
    1.  Generate a valid packet.
    2.  Set `Token = ""` or `Token = "invalid-jwt"`.
    3.  POST to Mix Node Layer 1.
    4.  **Assert:** HTTP 401 Unauthorized.

## 4. Data Residency / Sovereignty (Simulated)

**Clause:** "Mix Nodes operate in strictly defined jurisdictions." (Simulated via AWS Regions)

**Control:** `AWS_REGION` environment variable check on startup.

**Test:**
-   **Deployment Test:**
    1.  Set `AWS_REGION=us-east-1` for a node intended for `eu-central-1`.
    2.  Launch node.
    3.  **Assert:** Process logs warning or verified region on startup. (Currently impl: Node respects config, but topology defines strict routing).
