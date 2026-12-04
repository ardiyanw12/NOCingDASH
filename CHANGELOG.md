# Architecture
React → HTTPS gateway → Go REST/SSE/WS → domain modules → PostgreSQL/TimescaleDB. Valkey cache and job delivery; PostgreSQL authoritative job state. Workers: sync, monitoring, provisioning, backup, notification, Telegram; separate CWMP, VPN and proxy processes. Local/S3 file adapter. Router API and CPE traffic via dedicated VPN; remote CPE uses dynamic forwarding on selected router. Public dashboard and restricted temporary WinBox listeners separated from private ACS.
## Boundaries
Domain modules own business rules; adapters handle RouterOS, CWMP, storage. API writes transactionally persist desired state + outbox; worker claims job, revalidates scope/quota/expiry, applies, verifies, records outcome. Events drive SSE/WS; never broadcast unscoped. No distributed transaction with router; reconcile partial effects. Separate privileged networking process from API. Worker separation via configuration, same Go codebase.
## Repository proposal
apps/web; backend/cmd/{api,worker,monitor,acs,vpn,proxy,telegram}; backend/internal domain packages; backend/migrations; api/openapi.yaml; packages/api-client; deploy; scripts; tests/{integration,e2e,load,simulators}; docs. ADRs record implementation choices. See module specs for behavior.

## Framework integration
React/Refine + shadcn/ui → Gin/OpenAPI → domain modules → pgx/sqlc. Refine data/auth/access-control providers use the generated API client; server authorization is authoritative. Casbin candidate for RBAC alongside RLS. Asynq candidate for job delivery via Valkey, with durable PostgreSQL outbox, reconciliation and idempotency. Native CWMP uses HTTP/SOAP/XML and private VPN; no additional broker. See FRAMEWORKS.md.
