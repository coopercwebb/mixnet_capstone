# Mini-Mix

A simplified, high-latency anonymous messaging system (Mixnet) in Go.

## Project Structure
- `cmd/` - Application entry points
  - `mixnode` - The mix server
  - `client` - User client
  - `auth` - Auth & Subscription service
  - `provider` - Mailbox provider
- `pkg/` - Shared libraries

## Configuration

The project uses `.env` files for configuration, though Docker Compose handles most defaults.

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```
2. Edit `.env` and set your values (OPTIONAL for local docker dev):
   - `AWS_REGION`: Target AWS region (e.g., us-east-1)
   - `S3_BUCKET_NAME`: Your S3 bucket for topology discovery
   - `S3_ENDPOINT`: (Optional) URL for custom S3 controller (e.g., `http://localhost:9000` for MinIO)

## Running Locally (Docker Compose)

To simulate the full network (3 Mix Nodes + Auth + Provider + Database + MinIO) locally:

```bash
docker-compose up --build
```

**Services:**
- **MinIO Console:** http://localhost:9001 (User: `minioadmin`, Pass: `minioadmin`)
- **Auth Service:** http://localhost:8082 (Internal: `auth:8080`)
- **Provider:** http://localhost:8081

### Workflow
1. Run `docker-compose up --build`.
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
