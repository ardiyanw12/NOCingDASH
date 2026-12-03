# API contract guidelines
OpenAPI specification and generated TypeScript client mandatory. This document is a design outline, not a completed OpenAPI schema. Version /api/v1; JSON, pagination, filtering, stable sort, structured errors with code/request_id; 401/403/404/409/422/429 as appropriate. Async device mutations return 202 and job ID; idempotency keys and optimistic versions. Tenant context validated against membership; never trust supplied tenant_id alone.
| Resource | Proposed operations |
|---|---|
| /auth, /setup | login/logout/session, one-time initial setup |
| /tenants, /sites, /users | CRUD, assignment, quota |
| /routers, /vpn-peers | onboarding, status, revoke, backup |
| /customers | CRUD, bulk, CSV/XLSX, suspend, unsuspend, disconnect |
| /sync, /conflicts, /jobs | trigger, inspect, resolve |
| /devices, /adapters, /provisioning | enroll, mapping, parameters, tasks |
| /firmware, /backups | upload/download, schedule, restore system |
| /remote-sessions | create, revoke, status |
| /metrics, /alerts, /events | query, acknowledge, SSE/WS |
| /webhooks, /audit | configuration, history |
All routes require scope except explicitly public login/setup; protocol endpoints use separate device authentication. SSE/WS authorize subscriptions and revoke on permission change. Never return secrets by default; dedicated audited reveal. OpenAPI contract tests and generated client drift check in CI.
