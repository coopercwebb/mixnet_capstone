# Privacy Impact Assessment (PIA)

**Project:** Mini-Mix (Anonymous Messaging Network)
**Date:** December 4, 2025

## 1. Overview
Mini-Mix provides high-latency anonymous messaging to decouple sender/receiver identity from network traffic metadata. It collects minimal user data required for economic spam prevention (payments).

## 2. Data Inventory

| Field | Purpose | Retention | Storage Location | Access Control |
| :--- | :--- | :--- | :--- | :--- |
| **Subscriber PubKey** | Account ID for Payment | Current Subscription Duration | DynamoDB (Auth Service) | Auth Service Only |
| **Public Key (Mix)** | Routing | Indefinite (until rotation) | S3 (Topology) | Public Encrypted |
| **Message Payload** | Communication | Ephemeral (Until polled) | Provider (In-Memory) | Receiver (via POP) |
| **Access Token (JWT)** | Network Access | Short-lived (15 mins) | Client (Local), Entry Node (Check) | Bearer Token |
| **Nonce** | Auth Handshake | Ephemeral (Seconds) | DynamoDB | Auth Service |

## 3. Linkability & Identifiability

**Risk:** The `Subscriber PubKey` in the Auth Service is linked to the real-world identity (Payment Source).

**Risk:** The `JWT` used at the Entry Node is linked to the `Subscriber PubKey`.

**Conclusion:** The Entry Node and Auth Service, if colluding, can identify *who* is accessing the network and *when*. They cannot see *what* is sent or *to whom* (due to Mixnet routing).

**Mitigation:** Future implementation of Blind Signatures.

## 4. Purpose Limitation

-   **Auth Data:** Used strictly for subscription validation.

-   **Mixnet Traffic:** No logs of payload content or routing metadata are retained. Mix Nodes operate as "stateless" relays for privacy.

## 5. Minimization & Retention

-   **Provider Storage:** Messages are stored in an in-memory map. They are lost on process restart (unless persistence is enabled for reliability). Even if persisted, they are End-to-End Encrypted.

-   **Logs:** Application logs (Mix Nodes) strip payload content, logging only `[MIX] Flushing X packets` or errors.

## 6. Security

-   **Encryption:** All inter-node traffic is wrapped in NaCl Box encryption.

-   **Traffic Analysis Defense:** Poisson delay mixing prevents simple timing correlation.

-   **Access Control:** Only clients with valid JWTs signed by the Auth Authority can inject traffic.

## 7. Residual Risks

1.  **Traffic Correlation:** Without constant-size padding (Sphinx), packet size analysis helps adversaries trace messages.

2.  **Malicious Exit:** An Exit node knows the Receiver and the final destination, though not the Sender.

3.  **Compromised Provider:** A malicious provider can delete or deny service for messages (DoS), but cannot read them.
