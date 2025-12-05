# Socratic Log

## Sprint: Core Infrastructure & Topology (Nov 26)

**Context:** Designing the initial Mix Node architecture, specifically network discovery and local simulation.

**Prompt A (Topology Discovery):** I asked, "What is a good system for it to figure out when the S3 bucket is updated?"

**Response:** AI proposed 3 options: Polling, SNS/SQS Notifications, or a Coordination Server.

**Inflection Point:** I originally considered a dynamic "write-to-S3-on-startup" approach, but the AI flagged race conditions and security risks ("allowing every node to write... introduces risks"). We pivoted to a **Static Topology with Polling**, which is simpler and safer for the deadline.

**Outcome:** Implemented `pollTopology` in `cmd/mixnode/main.go` that auto-activates when the admin uploads the key.

**Prompt B (Local Simulation):** I asked to switch from a custom `createbuckets` helper container in Docker Compose to a cleaner manual approach.

**Response:** AI confirmed this was cleaner and removed the helper service, documenting the manual MinIO bucket creation step instead.

**Outcome:** A simplified `docker-compose.yml` that is easier to read and debug, shifting one initialization step to the admin (me).

## Sprint: Transport & Provider Architecture (Nov 26)

**Context:** Implementing the message delivery path and provider storage.

**Prompt C (Provider Security):** I questioned if the `topology.json` should list the Provider URL publicly, and proposed a design where an Auth Server assigns private providers to users via JWT.

**Response:** AI facilitated this design pivot. Instead of all users sharing one public provider (DDoS risk), the system will eventually use Auth-Assigned Providers.

**Outcome:**
1.  Refactored `topology.json` to include `provider_url` as a transitional step for the prototype.
2.  Added a distinct "Stretch Goal" section to `design.md` detailing the future Auth-Assigned architecture.

**Prompt D (Debugging Polling):** Client failing to poll messages (`400 Bad Request`).

**Inflection Point:** Realized that standard Base64 keys (containing `+`) were being interpreted as spaces by the Provider's Gin server when passed in query params.

**Outcome:** Fixed via URL-Encoding `url.QueryEscape()` in the Client.

## Sprint: Auth Integration & Paid Subscription Model (Nov 28)

**Context:** Securing the client access via a mocked payment/subscription service.

**Prompt E (Token Uniqueness & Impersonation):** I asked, "If multiple people subscribe how does the provider know which one is the true owner?"

**Response:** The AI identified a critical vulnerability: the Auth Service was blindly issuing JWTs to anyone who requested one with a Public Key, without verifying ownership.

**Outcome:** Implemented a cryptographic **Challenge-Response (Nonce) Handshake**. The Auth Service encrypts a random nonce with the user's Public Key; only the true owner (holding the Private Key) can decrypt and return it to obtain a token.

**Prompt F (Subscription Logic):** I clarified the business logic: "If it does exist the mock payment should just extend the current entry... The refresh for the jwt should work if they can sign a nonce."

**Inflection Point:** The AI initially conflated "Login" with "Renewal/Payment". I enforced a strict separation of concerns.

**Outcome:** Split the API into distinct endpoints:

1.  `/subscribe` (Payment): Extends subscription expiry (Mock Payment).
2.  `/auth/init` & `/auth/verify` (Login): Checks if subscription is active (without extending it) and issues short-lived (15 min) tokens.

**Prompt G (Service Discovery):** I proposed, "The S3 bucket should actually be the single source of truth... containing auth server, provider server, and mixnodes."

**Response:** The AI refactored the client and mixnodes to remove hardcoded URLs (`http://auth:8080`) and redundant environment variables.

**Outcome:** 
1.  Updated `topology.json` schema to include `auth_service_url`.
2.  Updated `docker-compose.yml` to use YAML anchors (`x-common-env`) for shared S3 config, removing specific service URLs.
3.  Clients now dynamically discover the Auth Service via S3, allowing seamless migration.

## Sprint: Persistence & Client Refinement (Dec 4)

**Context:** Finalizing the system for submission by ensuring data survival and improving client usability.

**Prompt H (Data Persistence):** I requested, "I want to persist this data to a volume... also the mixnodes and clients create public keys... when they launch they need to check for the presence."

**Response:** The AI implemented a comprehensive persistence strategy using named Docker volumes mapped to `/data`.

**Outcome:**
1.  Refactored `docker-compose.yml` to switch DynamoDB from in-memory to disk-based storage.
2.  Updated `pkg/crypto` to auto-load keys on startup or generate them if missing (`EnsureKeyPair`).
3.  Mix Nodes now maintain stable identities across restarts.

**Prompt I (Security Bug - Identity Reset):** I noticed a flaw: "I resetkeys and sent a message and it still went through? without subscribing?"

**Inflection Point:** The AI realized that while the *identity* (keys) changed locally, the client was caching the *old* Auth Token, which the Entry Node still accepted as valid.

**Outcome:** Updated the `resetkeys` command to explicitly clear the session token, forcing the user to re-authenticate with the new identity.

**Prompt J (Friends List):** I requested persistence for the contact list.

**Outcome:** Implemented JSON-based storage for contacts (`client_identity_friends.json`) and added `listfriends` / `delfriend` commands to the CLI.

## Sprint: Documentation & Verification (Dec 4)

**Context:** Preparing the project for Final Submission by generating required artifacts (Red Bar tests, PIA, Runbooks).

**Prompt K (Architecture Diagram):** I requested, "Client1 (Bob) -> Mixnode1->...->Provider<-(Poll Client 2)... also show the dynamodb update".

**Response:** AI generated a detailed Mermaid JS diagram illustrating the "Happy Path" (Green) and the polling loops.

**Outcome:** A professional architecture diagram in `design.md` visualizing the full flow.

**Prompt L (Cost & Operability):** I asked to research real-world costs.

**Response:** AI researched AWS Egress pricing ($0.09/GB) and sized the subscription ($5/mo) to cover it with high margin.

**Outcome:** `doc/cost_operability.md` detailing the revenue model and incident response playbooks.

**Prompt M (Red-Bar Testing):** I challenged, "Can these red bar tests actually be implemented... Rate Limiting... Cover Traffic".

**Response:** AI implemented `test/integration/guardrails_test.go` which hits the running Docker environment.

**Outcome:**
1.  **Verified Green:** Auth Guardrails (Unauthorized traffic 401).
2.  **Verified Red:** Rate Limiting (Sent 20 reqs/sec, expected 429, got 200 -> Fail).
3.  **Verified Red:** Cover Traffic (Idle network had 0 msgs -> Fail).
These failures serve as the concrete evidence for the Ethics Debt Ledger.

**Attributions:**

- **AI:** Crypto implementation (NaCl wrappers), Topology JSON schema, Docker Compose structure, Polling logic, Gin Provider implementation, Challenge-Response Logic, Persistence implementation.

- **Me:** Architecture constraints (1 node per layer), Docker Compose cleanup preference, Auth-Assigned Provider architecture design, Subscription vs. Auth logic separation, Single Source of Truth design, Identifying Token Reuse vulnerability.

**LLM Reference:**
- **Model:** Google Gemini 3 Pro
- **Tool:** Cline VSCode Integration
