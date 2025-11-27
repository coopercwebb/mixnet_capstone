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

**Attributions:**
- **AI:** Crypto implementation (NaCl wrappers), Topology JSON schema, Docker Compose structure, Polling logic, Gin Provider implementation.
- **Me:** Architecture constraints (1 node per layer), Docker Compose cleanup preference, Auth-Assigned Provider architecture design.
