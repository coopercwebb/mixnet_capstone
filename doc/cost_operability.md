# Cost & Operability (Runbooks)

## 1. Cost Model (AWS Estimate)

This model assumes a scalable unit of 5 nodes deployed in `us-east-1`.

### A. Baseline Infrastructure (Fixed Costs)

**1. Compute (5x EC2 t3.micro)**
-   Nodes: 1 Auth, 3 Mix, 1 Provider.
-   Cost: $0.0104/hr * 730 hrs * 5 instances = **$38.00/mo**.
-   Storage (EBS gp3): 8GB * $0.08/GB * 5 instances = **$3.20/mo**.
-   **Compute Subtotal:** **$41.20/mo**.

**2. Cover Traffic (The Cost of Privacy)**
-   *Reference:* Loopix (Piotrowska et al., 2017) recommends independent Poisson processes.
-   Assumption: Each Mix Node emits **1 dummy packet/sec** (32KB).
-   Volume: 1 pkt/s * 32 KB * 2.6M seconds/mo ≈ **80 GB/month per node**.
-   **Network Optimization:**
    -   80% Internal (Mix-to-Mix): Deployed in same AWS VPC/Region. Cost: **$0.01/GB** (Inter-AZ).
    -   20% External (Loops/Chaff): Traffic sent to clients/internet. Cost: **$0.09/GB** (Egress).
-   **Revised Cost:**
    -   Internal: 64 GB * 3 * $0.01 = $1.92
    -   External: 16 GB * 3 * $0.09 = $4.32
    -   Total Bandwidth Noise: **~$6.25/mo**.

**Total Monthly Fixed Cost Scenarios:**
-   **Scenario A (MVP / Low Privacy):** Compute Only = **$41.20**.
-   **Scenario B (High Privacy):** Compute + Optimized Cover Traffic = **$47.45**.

### B. Variable Costs (Per User)
**Usage Profile:**
-   1,000 messages/day ≈ 1 GB/month.
-   Topology Polling: Once/minute.

**Breakdown:**
1.  **Network Egress:** 1 GB * $0.09/GB = **$0.09**.
2.  **DynamoDB (Auth):** 30k writes/mo (Updates) + Reads. ~$1.25/million units. ≈ **$0.04**.
3.  **S3 (Topology Polling):** 43k requests/mo * $0.005/1k = **$0.21**.

**Total Cost per User:** **$0.34 / mo**

### C. Profitability & Break-Even
-   **Revenue:** $5.00 / user / month.
-   **Net Margin:** $5.00 - $0.34 = **$4.66 / user**.

**Break-Even Analysis:**
-   **Scenario A (MVP):** $41.20 / $4.66 ≈ **9 Users**.
-   **Scenario B (High Privacy):** $47.45 / $4.66 ≈ **11 Users**.

*Verdict: The economic model is robust. Even with the significant bandwidth overhead of proper cover traffic, the system becomes profitable with fewer than 15 active subscribers.*

### D. Scalability Limits (Per Stack)
**Constraint:** EC2 `t3.micro` CPU/Network limits (Burst credits).
-   **Throughput Estimate:** ~100 packets/second sustained.
-   **Capacity:** 8.6 Million messages/day ÷ 1,000 msgs/user ≈ **8,600 Users Max**.
-   **Provisioning Trigger:** When active subscribers exceed **~6,800 (80% Capacity)**, a new Mixnet Stack (Layer 1-3 nodes, provider, auth) must be provisioned and added to `topology.json`.

## 2. Monetization Guardrails
-   **Subscription:** Access is gated by JWT. Only paying users consume bandwidth.
-   **Rate Limiting:** (Future) JWTs can embed `MAX_MESSAGES` claim to cap usage per user.
-   **Mailbox Purge (Data Hygiene):**
    -   Providers collect messages for offline users.
    -   **Policy:** Messages > 30 days old are deleted to reclaim disk space and minimize liabilty.
    -   **Implementation:** Cron job running `find /data/messages -mtime +30 -delete`.
-   **Subscription Sharing Prevention (Crypto-Economic):**
    -   **Mechanism:** Authentication requires signing a nonce with the Private Key.
    -   **Deterrent:** To share a subscription, a user must share their **Private Key**. Since this same key controls access to their private message inbox (Provider retrieval), sharing a subscription inherently compromises personal privacy. This creates a strong economic disincentive for account sharing.

## 3. Service Level Agreement (SLA)
**Guarantee:** **99.9% Uptime** (measured monthly).
**Credit Policy:** If service availability drops below 99.9%, all active subscribers are eligible for compensation.
-   **Remedy:** Automatic subscription extension (JWT TTL remains short, but DB `ExpiresAt` is pushed forward).
-   **Rate:** **+24 Hours** of validity for every **1 Hour** of downtime.

## 4. Incident Response Playbook (Runbook)

### Scenario A: Mix Node Outage
**Trigger:** Availability drops below 99% (CloudWatch Alarm) or Clients report connection timeouts.
**Diagnosis:**
1.  Check EC2 Instance Status Checks.
2.  SSH into instance and check process status: `systemctl status mixnode`.
3.  Check logs for panic or OOM (Out of Memory): `journalctl -u mixnode`.
**Mitigation:**
-   **Auto-Recovery:** Autoscaling Group replaces unhealthy instance.
-   **Manual:** `docker restart mixnode`.

### Scenario B: Provider Disk Full (Persistence)

**Trigger:** Provider returns 500 Internal Server Error.

**Diagnosis:**
-   Check Disk Usage: `df -h`.
**Mitigation:**
-   Resize EBS volume.
-   Apply retention policy (delete messages > 30 days old).

### Scenario C: Emergency Shutdown (Kill Switch)

**Trigger:** Critical vulnerability found in crypto code or active deanonymization attack detected.

**Action:**
1.  Admin uploads empty/disabled `topology.json` to S3.
2.  Clients poll S3, detect invalid/empty topology, and cease transmission.

## 5. Disaster Recovery (DR)
-   **Data Backups:**
    -   **Auth DB:** DynamoDB Point-in-Time Recovery (PITR) enabled.
    -   **Topology:** S3 Versioning is enabled to rollback malicious topology updates.
