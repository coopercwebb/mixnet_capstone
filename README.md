# Mini-Mix

A simplified, high-latency anonymous messaging system (Mixnet) in Go.

## Project Structure
- `cmd/` - Application entry points
  - `mixnode` - The mix server
  - `client` - User client
  - `auth` - Auth & Subscription service
  - `provider` - Mailbox provider
- `pkg/` - Shared libraries

## Requirements 

[Docker Desktop](https://docs.docker.com/compose/install/)


## Running Locally (Docker Compose)

**Note:** All commands (e.g., `docker compose`, etc.) must be executed from the project's **root working directory** (`capstone_webb47/`) where the `docker-compose.yml` file is located. Running commands from subdirectories will cause configuration and file not found errors.

**Services:**
- **MinIO Console:** http://localhost:9001 (User: `minioadmin`, Pass: `minioadmin`)
- **Auth Service:** http://localhost:8082 (Internal: `auth:8080`)
- **Provider:** http://localhost:8081

### Workflow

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
