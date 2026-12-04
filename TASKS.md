# Current tasks

## Documentation audit
- [x] Inventory project-owned Markdown and record evidence in [docs/DOCUMENTATION_AUDIT.md](docs/DOCUMENTATION_AUDIT.md).
- [x] Reconcile conflicting in-scope protocol requirements across canonical `docs/` sources (DOC-03).
- [x] Reconcile canonical `docs/` scope statements with current exclusion of TR-369/USP/MQTT.
- [x] Reconcile root docs as pointers and preserve unique content under canonical `docs/`.
- [x] Reconcile root-level docs to canonical `docs/` owners; all 30 root product paths retained as pointers. See [audit mapping](docs/DOCUMENTATION_AUDIT.md#root-to-canonical-reconciliation).
- [x] Consolidate unique PRD, dependency, framework, library, and license content before replacing root copies.
- [x] Preserve existing architecture content and append a dated implementation changelog section in `CHANGELOG.md`.

## Phase 0 — Tasks 1–3 local foundation complete; Task 4 validation partially blocked
- [x] Prepare Phase 0 plan from [roadmap](docs/ROADMAP.md) and canonical docs: [Phase 0 plan](docs/superpowers/plans/2026-12-04-phase-0.md).
- [x] Complete Task 1 pre-implementation planning only; record host baseline, proposals and unresolved verifications in `BLOCKERS.md` and `DECISIONS.md`.
- [x] User approved Go/Node, module path, npm lockfile, Ubuntu/GitHub Actions, single-module and Docker Compose v2 proposals.
- [x] Task 2: Go module/API liveness route and React/Vite shell with pinned package lock; no Compose/database images added.
- [x] Go tests/vet/build pass, including `/live`, unknown-path 404, and non-GET 405. Frontend npm ci/test/build pass under approved Node 26.14.0/npm 11.21.3; source-contract test is static, not runtime DOM/a11y verification.
- [x] Rerun frontend npm ci/test/build in Node `26.14.0`/npm `11.21.3` environment; all pass with no engine warning.
- [x] Task 3 local PostgreSQL/TimescaleDB + Valkey Compose setup validated; named-volume persistence and clean stop tested.
- [x] Full `scripts/check.sh` passed from the user terminal with approved PATH: Go test, npm ci, frontend source-contract test, Vite build, and Compose config validation; stderr empty.
- [ ] Verify GitHub Actions workflow from a clean checkout and record run evidence. Images/license/security still require review before production use.
- [ ] Verify reproducible build/test gate; record evidence before advancing.

Status: No product code work has started. See [PROGRESS.md](PROGRESS.md), [BLOCKERS.md](BLOCKERS.md), and [DECISIONS.md](DECISIONS.md).
