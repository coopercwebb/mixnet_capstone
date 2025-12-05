# Guide: Preloading Keys for "One-Shot" Demo

To create a Git branch where keys are pre-defined (skipping the `resetkeys` step), follow this guide.

## 1. Create Local Key Directories
Create a folder structure in your project root to hold the sensitive keys:
```bash
mkdir -p demo_data/client1
mkdir -p demo_data/client2
mkdir -p demo_data/mixnode1
mkdir -p demo_data/mixnode2
mkdir -p demo_data/mixnode3
```

## 2. Generate Keys
Run the system once using `docker compose up`. The nodes will auto-generate keys in their volumes. To extract them for your demo setup:

```bash
# Extract Client Keys
docker cp capstone_webb47-client1-1:/data/client_identity.priv demo_data/client1/
docker cp capstone_webb47-client1-1:/data/client_identity.pub demo_data/client1/
# (Repeat for client2)

# Extract Mix Node Keys
docker cp capstone_webb47-mixnode1-1:/data/identity.priv demo_data/mixnode1/
docker cp capstone_webb47-mixnode1-1:/data/identity.pub demo_data/mixnode1/
# (Repeat for mixnode2, mixnode3)
```

**Filename Convention (Destination):**
- **Clients:** `/demo_data/client1/client_identity.priv` (Private) and `client_identity.pub`.
- **Mix Nodes:** `/demo_data/mixnode1/identity.priv` (Private) and `identity.pub`.

**Topology:**
- Read the `.pub` files.
- Create `demo_data/topology.json` referencing these stable keys.

## 3. Update Docker Compose (Keys)
Modify `docker-compose.yml` to map your local folders (Host) to the container's `/data` directory. Replace the named volumes with bind mounts:

```yaml
  client1:
    volumes:
      - ./demo_data/client1:/data
```

## 4. Preload S3 (Topology)
Since MinIO stores data in a proprietary format, you cannot simply copy the JSON file into a volume.
Instead, add a "Setup" service to `docker-compose.yml` that runs the MinIO Client (`mc`) on startup:

```yaml
  s3-setup:
    image: minio/mc
    depends_on:
      - minio
    volumes:
      - ./demo_data/topology.json:/topology.json
    entrypoint: >
      /bin/sh -c "
      until mc alias set local http://minio:9000 minioadmin minioadmin; do echo 'Waiting for MinIO...'; sleep 1; done;
      mc mb local/mini-mix-topology;
      mc cp /topology.json local/mini-mix-topology/topology.json;
      echo 'Topology Uploaded!';
      "
```

## 5. Result
With these changes:
1.  **Keys:** All nodes start with known identities.
2.  **Topology:** S3 is automatically populated with the correct map.
3.  **Zero-Touch:** The system is ready for `sendmessage` immediately after `docker compose up`.

## 6. Verification
To verify the keys inside the running containers:

**Client 1:**
```bash
docker exec -t capstone_webb47-client1-1 cat /data/client_identity.pub
```

**Mix Node 1:**
```bash
docker exec -t capstone_webb47-mixnode1-1 cat /data/identity.pub
```
*(Adjust container namess based on your `docker ps` output)*
