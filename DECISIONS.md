# Decisions

## Confirmed
- Current product scope excludes TR-369, USP Controller, and MQTT infrastructure. Source: user-supplied Master Development Instruction; reconciled canonical docs tracked in [audit DOC-03](docs/DOCUMENTATION_AUDIT.md).
- Product goals remain in `docs/GOAL.md`; do not rename solely to match proposed `GOALS.md` taxonomy. Source: approved product-goals document and task design.
- Phase delivery follows `docs/ROADMAP.md`; acceptance evidence follows `docs/ACCEPTANCE_CRITERIA.md`. Phase 0 has not passed.

## Confirmed — root documentation ownership
- `docs/` and `docs/modules/` are canonical for product, module, framework, dependency, and license documentation; all legacy root product paths remain as pointers. See [audit mapping](docs/DOCUMENTATION_AUDIT.md#root-to-canonical-reconciliation).
- Root `README.md` is navigation, root `AGENTS.md` is agent workflow guidance, and `CHANGELOG.md` is dated history.

## Confirmed — Phase 0 planning choices
- User approved Phase 0 toolchain on 2026-12-04: Go `1.27.4`; Node Active LTS `26.14.0`; npm `11.21.3` with committed `package-lock.json`; Ubuntu 24.04 LTS x86_64 as reproducibility platform; GitHub Actions Ubuntu runner; Go module path `github.com/ardiyanw12/NOCingDASH/backend` with `backend/go.mod`; one module (no `go.work`); Docker Compose v2.
- Backend tests use Go stdlib `testing`. Frontend test runner and optional DOM library are not approved yet; avoid new test dependencies in Task 2 unless Task 1 follow-up obtains version/license approval. Use a native smoke/render check where it genuinely tests accessible shell output.

## Proposals / unresolved
- Full semantic verification of every module requirement against implementation remains outside root-doc reconciliation; see DOC-08 in [audit](docs/DOCUMENTATION_AUDIT.md).
- PostgreSQL/TimescaleDB and Valkey exact image tags/digests remain unselected; they are not needed for Task 2.
- Node/npm are pinned to Node `26.14.0` and npm `11.21.3`; user confirmed these versions are installed in their environment. The current session can invoke them through `/home/ardiyanw/.nvm/versions/node/v26.14.0/bin`. `npm ci`, frontend test, and build have each passed individually with those versions; the aggregate shell script does not expose completion after `npm ci` in this harness. See [Phase 0 plan](docs/superpowers/plans/2026-12-04-phase-0.md) and [blockers](BLOCKERS.md).
