# Mini-Mix

A simplified, high-latency anonymous messaging system (Mixnet) in Go.

## Project Structure
- `cmd/` - Application entry points
  - `mixnode` - The mix server
  - `client` - User client
  - `auth` - Auth service
- `pkg/` - Shared libraries

## Configuration

The project uses `.env` files for configuration.

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```
2. Edit `.env` and set your values:
   - `AWS_REGION`: Target AWS region (e.g., us-east-1)
   - `S3_BUCKET_NAME`: Your S3 bucket for topology discovery
   - `S3_ENDPOINT`: (Optional) URL for custom S3 controller (e.g., `http://localhost:9000` for MinIO)

## Running Locally (Docker Compose)

To simulate the full network (3 Mix Nodes + MinIO for S3) locally:

```bash
docker-compose up --build
```

**MinIO Console:** http://localhost:9001 (User: `minioadmin`, Pass: `minioadmin`)

### Workflow
1. Run `docker-compose up`.
2. **Create Bucket**: Go to the MinIO Console (http://localhost:9001), login, and create a bucket named `mini-mix-topology`.
3. Watch the logs of `mixnode1`, `mixnode2`, `mixnode3`. They will print their generated public keys.
4. Copy `example_topology.json` to `topology.json`.
5. Update `topology.json` with your keys (see `topology_schema.md` for more details).
6. Upload `topology.json` to the `mini-mix-topology` bucket in MinIO (via browser or CLI).

### Interactive Clients

The compose file starts two client containers (`client1` and `client2`) that stay running. To interact with them:

**Terminal 1 (Client 1):**
```bash
docker exec -it $(docker-compose ps -q client1) ./client
```
*Inside shell:* `pubkey` (Copy this key)

**Terminal 2 (Client 2):**
```bash
docker exec -it $(docker-compose ps -q client2) ./client
```
*Inside shell:* `addfriend bob <Client1Key>`
*Inside shell:* `sendmessage bob Hello from Client 2!`
