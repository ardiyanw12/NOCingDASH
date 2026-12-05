# ADR 0001: PostgreSQL driver through pgx stdlib

- Status: Accepted for Phase 0 integration; operational validation pending
- Date: 2026-12-05

## Context

The API uses `database/sql` for PostgreSQL readiness but had no registered driver. The project requires pinned dependency versions and review of upstream, compatibility, transitive dependencies, license, security, and maintenance before adoption (`docs/DEPENDENCY_POLICY.md`). The user approved `github.com/jackc/pgx/v5 v5.13.0` on 2026-12-05.

## Decision

Use pgx v5.13.0 through its `database/sql` stdlib adapter, imported as `github.com/jackc/pgx/v5/stdlib`, which registers the driver name `pgx`. Pin the exact module version in `backend/go.mod` and commit `backend/go.sum` with application changes.

## Evidence and limitations

- Upstream tag and release: https://github.com/jackc/pgx/releases/tag/v5.13.0; tag commit `1e38d71d74e94fd3b35cbe5b3415109a870d5b91`, dated 2026-11-11.
- Go module metadata: https://proxy.golang.org/github.com/jackc/pgx/v5/@v/v5.13.0.mod; upstream `go` directive is 1.25.0, compatible on paper with project Go 1.27.4.
- Exact-tag license is MIT: https://raw.githubusercontent.com/jackc/pgx/v5.13.0/LICENSE.
- Upstream security advisories state fixes in v5.12.0 for two High-severity issues and v5.13.0 for GHSA-w9rp-vfrh-q8vv: https://github.com/jackc/pgx/security/advisories.
- Go module graph, Go 1.27.4 tests/build, and `database/sql` driver registration have been checked locally. Full transitive license inventory, vulnerability scan, SBOM, and clean-checkout CI for this change remain pending.

## Consequences

- API can register pgx and use `sql.Open("pgx", ...)` when `DATABASE_DRIVER=pgx` and `DATABASE_URL` are configured.
- Local `sslmode=disable` is for loopback development only; production must configure TLS verification.
- Do not claim production readiness or full dependency-policy closure until scan, license inventory, SBOM, PostgreSQL/Compose integration tests, and clean CI evidence are recorded.
