# Current tasks

## Documentation audit
- [x] Inventory project-owned Markdown and record evidence in [docs/DOCUMENTATION_AUDIT.md](docs/DOCUMENTATION_AUDIT.md).
- [x] Reconcile conflicting in-scope protocol requirements across canonical `docs/` sources (DOC-03).
- [x] Reconcile canonical `docs/` scope statements with current exclusion of TR-369/USP/MQTT.
- [x] Reconcile root docs as pointers and preserve unique content under canonical `docs/`.
- [x] Reconcile root-level docs to canonical `docs/` owners; all 30 root product paths retained as pointers. See [audit mapping](docs/DOCUMENTATION_AUDIT.md#root-to-canonical-reconciliation).
- [x] Consolidate unique PRD, dependency, framework, library, and license content before replacing root copies.
- [x] Preserve existing architecture content and append a dated implementation changelog section in `CHANGELOG.md`.

## Phase 0 — Tasks 1–3 foundation complete; Task 4 code/CI checks passed; dependency closeout open
- [x] Prepare Phase 0 plan from [roadmap](docs/ROADMAP.md) and canonical docs: [Phase 0 plan](docs/superpowers/plans/2026-12-04-phase-0.md).
- [x] Complete Task 1 pre-implementation planning and record decisions/blockers.
- [x] User approved Go/Node, module path, npm lockfile, Ubuntu/GitHub Actions, single-module and Docker Compose v2 proposals.
- [x] Task 2 API liveness route and React/Vite shell; Go tests/vet/build and frontend npm ci/test/build pass. Frontend check is static source contract, not rendered accessibility verification.
- [x] Task 3 local PostgreSQL/TimescaleDB + Valkey Compose setup; named-volume persistence and clean stop tested.
- [x] Readiness `/ready` endpoint with independent bounded PostgreSQL and Valkey checks, DSN-safe error logging, regression tests; reviewed independently.
- [x] Git Bash `scripts/check.sh` passes with approved Go 1.27.4, Node 26.14.0, npm 11.21.3; Compose config and `git diff --check` pass locally.
- [x] Live PostgreSQL/Valkey smoke: services healthy, `pg_isready` accepts, Valkey `PONG`, GET `/ready` HTTP 200 with both checks `ok`; no persistent credentials.
- [x] GitHub Actions clean-checkout `verify` passed for exact SHA `5095f0b447fe4511b5e301c716d2ab3bd547e484`; run [47507895542](https://github.com/ardiyanw12/NOCingDASH/actions/runs/47507895542).
- [ ] Complete dependency graph security/license review and generate/retain complete SBOM for scoped artifacts, including decisions on frontend and container-image coverage.
- [ ] Close Phase 0 only after dependency evidence and all required acceptance gates are verified.

Status: Phase 0 remains open pending dependency/license/vulnerability evidence and suitable SBOM. Product routes/workflows remain unimplemented. See `PROGRESS.md`, `BLOCKERS.md`, and `DECISIONS.md`.