# NOCingDASH agent instructions

## Working contract

- Read [product goals](docs/GOAL.md), [PRD](docs/PRD.md), [architecture](docs/ARCHITECTURE.md), [technology standards](docs/TECH_STACK.md), [roadmap](docs/ROADMAP.md), [acceptance criteria](docs/ACCEPTANCE_CRITERIA.md), [security](docs/SECURITY.md), [database](docs/DATABASE.md), [API contract](docs/API.md), and the relevant module spec indexed in [`docs/modules/README.md`](docs/modules/README.md) before implementation.
- User decisions and approved product requirements override technical proposals. Do not change scope without approval. Record material architecture decisions in ADRs.
- Execute roadmap phases in dependency order. Do not advance until the phase gate passes or an evidence-based blocker is reported.
- Work toward a real operational product: no mocks in production paths, fake APIs, placeholders presented as complete, hardcoded secrets, or silent scope reduction.
- Keep all operations tenant-scoped with server-side RBAC and RLS; test cross-tenant/site access through jobs, cache, files, Telegram and proxies.
- Database migrations are required. API changes update OpenAPI and generated TypeScript clients. Validate user input server-side.
- Jobs must be durable, idempotent, concurrency-bounded, retry safely, verify device outcomes, and avoid automatic overwrite of conflicts.
- Do not change real routers/ONTs without explicit test-environment authorization; use simulator/CHR first. Never log credentials.
- Verify dependency version, compatibility, maintenance, license and security before pinning or claiming suitability; use standard library/framework/infrastructure before custom code.

## Product scope

Current product scope excludes TR-369, USP Controller, and MQTT infrastructure. Native device-management protocol in scope is TR-069/CWMP only. Do not add excluded protocols/services without approved scope change.

## Technology and dependency choices

Read [technology standards](docs/TECH_STACK.md), [framework candidates](docs/FRAMEWORKS.md), [library catalog](docs/LIBRARIES.md), [dependency policy](docs/DEPENDENCY_POLICY.md), and [license compliance policy](docs/LICENSE_COMPLIANCE.md) before choosing dependencies. These are candidates and policies, not evidence that a version has been verified. Prefer Gin + Refine + shadcn/ui subject to compatibility and license gates. Framework access controls are UX only; server-side authorization and RLS remain authoritative. PostgreSQL is authoritative for durable jobs.

## Quality gate

Run relevant unit, integration, E2E, and security tests; lint/typecheck/build; review migrations and rollback; record commands, environment, results, and blockers. Update `PROGRESS.md`, `TASKS.md`, `BLOCKERS.md`, `DECISIONS.md`, and `CHANGELOG.md` based on evidence. Do not claim production readiness before physical-device, recovery, and capacity tests pass.

See `README.md` for project overview and canonical documentation index.
