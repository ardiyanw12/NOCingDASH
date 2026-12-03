# SUBSCRIPTION

Super Admin manually sets plan, expiration, quota sites/routers/customers/users/ACS devices. Atomic quota enforcement incl bulk/import/enrollment. Quota reached blocks new resources, preserves existing monitoring. Expired read-only: allow reads/monitoring/alerts, block customer/config mutations, provisioning and remote write-capable sessions; safety cleanup and system backup continue. Pending jobs paused until renewal and revalidation (usulan). No payment gateway MVP. Gate: concurrent quota race, expiry via API/bot/worker, renewal.

See PRD, SECURITY and ACCEPTANCE_CRITERIA for cross-cutting requirements.
