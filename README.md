# NOCingDASH

Integrated network operations platform for ISP operations. Product direction, requirements, architecture, and phase gates live in canonical documentation under `docs/`.

## Start here

- [Product goals](docs/GOAL.md)
- [Product requirements (PRD)](docs/PRD.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Technology standards](docs/TECH_STACK.md)
- [Framework candidates](docs/FRAMEWORKS.md)
- [Library catalog](docs/LIBRARIES.md)
- [Dependency policy](docs/DEPENDENCY_POLICY.md)
- [License compliance policy](docs/LICENSE_COMPLIANCE.md)
- [Roadmap](docs/ROADMAP.md)
- [Acceptance criteria](docs/ACCEPTANCE_CRITERIA.md)
- [API contract](docs/API.md)
- [Security](docs/SECURITY.md)
- [Database design](docs/DATABASE.md)
- [Testing strategy](docs/TESTING.md)
- [Documentation audit and root-file mapping](docs/DOCUMENTATION_AUDIT.md)

Module specifications are indexed in [`docs/modules/README.md`](docs/modules/README.md). Agent workflow and implementation rules live in [`AGENTS.md`](AGENTS.md). Documentation-reconciliation tracking lives in `PROGRESS.md`, `TASKS.md`, `BLOCKERS.md`, `DECISIONS.md`, and `CHANGELOG.md`; Phase 0 implementation has not started.

## Development checks

Run `bash scripts/check.sh` to execute backend tests/vet/build, frontend lockfile install/test/build, and Compose configuration validation. Requires Go 1.27.4, Node 26.14.0/npm, and Docker Compose v2. The script writes build output only to ignored `/tmp`/`dist` paths and supplies a temporary non-secret value for Compose config validation; it does not create `.env` or start services. Individual checks pass locally; wrapper completion and GitHub Actions execution still require verification.

See [roadmap](docs/ROADMAP.md) for phase sequence and gates. These checks do not mean the Phase 0 clean-checkout CI/reproducibility gate has passed. Workflow details: [CI notes](.github/workflows/README.md).
