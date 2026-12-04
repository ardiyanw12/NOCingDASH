# Changelog

## Implementation changelog

### 2026-12-04 — Phase 0 Task 4 CI command setup
- Added `scripts/check.sh` as shared local/CI command sequence and `.github/workflows/ci.yml` for approved Ubuntu 24.04, Go 1.27.4, Node 26.14.0, Compose v2.
- User reran `scripts/check.sh` with approved Go/Node PATH; captured output confirms Go test, npm ci, frontend source-contract test and production build passed with stderr empty; Compose config command completed without error. GitHub Actions workflow has not run; CI-run evidence remains pending.

### 2026-12-04 — Phase 0 Task 3 local Compose
- Added Compose services for TimescaleDB/PostgreSQL 18 and Valkey 9 with verified image digests, named volumes, healthchecks, and required local password interpolation.
- Added `.env.example`; verified `.env` is ignored and absent. No credentials committed.
- Config validation passed with temporary non-secret interpolation; both services became healthy, synthetic DB/Valkey records survived restart, and both stopped cleanly.
- Images/license and production configuration review remain before release; no CI or Phase 0 reproducibility gate claimed.

### 2026-12-04 — Phase 0 Task 2 foundation
- Added backend Go module and minimal `GET /live` handler with a passing `httptest` test; Go tests/vet/build passed with Go 1.27.4.
- Added React/Vite TypeScript shell, package lock, and Node built-in static source-contract check (not rendered DOM accessibility verification); npm clean install/build/test passed on Node 26.14.0/npm 11.21.3.
- Review fix: liveness handler now serves only `GET /live`; unknown paths return 404 and non-GET methods return 405, covered by Go regression tests.
- Added `.gitignore` rules for `.env`, node_modules, build output and generated local artifacts; verified `.env` ignored and not created.
- Compose and CI were completed later in this workstream; see Task 3/4 entries. Node 26.14.0 runtime validation passed. GitHub Actions clean-checkout workflow execution remains unverified; Phase 0 roadmap gate is still open.

### 2026-12-04 — Phase 0 Task 1 planning
- Recorded inspected baseline: no project manifests, CI workflow, `.gitignore`, or Go tool; available host Node/npm/Docker Compose versions are observations, not approved pins.
- Recorded unresolved Phase 0 toolchain, supported-environment, and reproducibility decisions in `BLOCKERS.md` and `DECISIONS.md`.
- Planning only: no manifests, dependencies, `.env`, application tests, or product code were created/run.

### 2026-12-04 — Root documentation reconciliation
- Made `docs/` the canonical source for product, module, framework, dependency and license docs.
- Preserved all 30 root product file paths as pointers to their content-confirmed canonical owners; no files deleted.
- Preserved PRD v1.1 requirements and dependency/framework/license policy in canonical docs; current protocol exclusion supersedes older text.
- Restored README navigation and AGENTS workflow roles; moved architecture/framework guidance out of changelog.
- Root pointer and local Markdown link checks passed; optional missing contract/test/regression docs remain warnings.

### 2026-12-04 — Documentation audit
- Added project documentation inventory at `docs/DOCUMENTATION_AUDIT.md`.
- Reconciled canonical `docs/` requirements to exclude TR-369/USP/MQTT per approved scope; no product code or protocol implementation changed.
- Added factual project trackers: `PROGRESS.md`, `TASKS.md`, `BLOCKERS.md`, and `DECISIONS.md`.
- Root duplicate documentation remains unaudited; Phase 0 has not started and its gate has not passed.
