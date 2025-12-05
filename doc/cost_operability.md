# Cost & Operability (Runbooks)

## 1. Cost Model (AWS Estimate)
**Revenue:** $5.00/user/month (Subscription).

**Expenses Estimates:**
-   **Compute:** Mix Nodes (t3.micro) @ ~$10/mo each.
-   **Bandwidth (The Killer Metric):**
    -   AWS Egress Cost: ~$0.09 per GB.
    -   Assumption: 32KB packets (Sphinx).
    -   Usage: 1,000 messages/day/user ≈ 30 MB/day ≈ 1 GB/month.
    -   Bandwidth Cost: $0.09/user/month.
    -   **Margin:** High. The $5 subscription easily covers standard usage + padding noise.
-   **Fake Bandwidth (Cover Traffic):**
    -   To maintain anonymity, nodes must send dummy traffic even when idle.
    -   Cost Impact: Linear increase in bandwidth bill regardless of user count.
    -   Mitigation: Adjust cover traffic volume dynamically based on revenue.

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

## 3. Incident Response Playbook (Runbook)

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

## 4. Disaster Recovery (DR)
-   **Data Backups:**
    -   **Auth DB:** DynamoDB Point-in-Time Recovery (PITR) enabled.
    -   **Topology:** S3 Versioning is enabled to rollback malicious topology updates.
