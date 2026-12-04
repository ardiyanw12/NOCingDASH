# Acceptance criteria
All mandatory before production release. Evidence must include test command, environment, expected/actual result and artifacts. Status: not tested.
| ID | Scenario | Pass condition |
|---|---|---|
| AC01 | Tenant/site isolation | zero unauthorized reads/writes via API/DB/bot/proxy/jobs/files |
| AC02 | Setup/auth | one-time wizard; valid login; revoked sessions denied |
| AC03 | RouterOS v6/v7 | L2TP/IPsec and WG as supported, verified API, fixed role enforcement |
| AC04 | Import | all secrets/queues inventoried; ambiguous review; repeated import no duplicates |
| AC05 | PPPoE | CRUD/profile, one IP, suspend disconnect, readback |
| AC06 | Static | multiple IP, one queue, address list, verified suspend/unsuspend |
| AC07 | Bulk/file | CSV/XLSX roundtrip, all bulk actions, row errors and audit |
| AC08 | Delete | soft DB delete, verified remote cleanup, shared objects preserved |
| AC09 | Sync | both directions, conflicts manual, missing object review |
| AC10 | Offline/restart | durable jobs, no duplicate effects, revalidate on reconnect |
| AC11 | Monitoring | correct counters, unknown on router outage, retention/aggregation |
| AC12 | Alerts | grouped outage, threshold hierarchy, recovery and delivery |
| AC13 | Remote | WinBox restricted; same CPE IP across sites resolves correctly; expiry/revoke/cleanup |
| AC14 | CWMP | authenticated auto enrollment, read/write/reboot, fallback Inform |
| AC15 | CWMP protocol | session lifecycle, RPC faults, tenant-scoped credentials and private endpoint, supported RPC readback |
| AC16 | ACS | scoped auto association/manual mapping, dynamic adapters, provisioning idempotency |
| AC17 | Firmware/diagnostics | supported operations succeed; incompatible firmware rejected |
| AC18 | Telegram | linked account, monitoring and customer actions, permissions and confirmations |
| AC19 | Quota/expiry | atomic limits; expired tenant read-only, monitoring continues |
| AC20 | Backup | scheduled/manual router and system backup; system restore verified |
| AC21 | API/webhook | OpenAPI/client drift absent; signed scoped webhook retry |
| AC22 | UI | responsive, bilingual, three themes, error/loading/empty states |
| AC23 | Capacity | 10k customers + 100 routers + 10k ACS + 50 users on 4 vCPU/8GB; no OOM or lost jobs |
| AC24 | Physical devices | documented tested CHR and CPE compatibility matrix |
## Proposed performance budget (requires benchmark approval)
API read p95 ≤300ms, write acceptance p95 ≤500ms (not device completion), initial dashboard ≤3s on defined test network; 24h soak, bounded backlog and recovery after reconnect burst; RPO ≤24h/RTO ≤4h. 99.9% availability aspirational, not guaranteed on single host. Establish exact workload mix, burst size and network latency before final load gate; report measured results rather than silently lowering target.

## Dependency gate (all phases)
Record version, license, maintenance, compatibility, security scan and reproducible build for each introduced dependency. Verify generated API client integration, server-side permission enforcement and durable job recovery independently of framework. No unused protocol services in deployment.
