# Blockers

No unresolved blockers from root-document reconciliation.

## Phase 0 — remaining blockers and checks

- **Task 4 local checks:** User ran `PATH=/home/ardiyanw/.nvm/versions/node/v26.14.0/bin:/home/ardiyanw/.local/lib/go/bin:$PATH bash scripts/check.sh`; captured output shows Go unit tests passed, npm ci installed 24 packages, frontend source-contract test passed, and Vite build succeeded; stderr empty. The script ends with Compose config validation using a temporary password and emitted no error, so local script exited successfully.
- **CI/reproducibility gate:** `.github/workflows/ci.yml` has not run on GitHub Actions from a clean checkout. Go module cache is disabled pending nested-module cache validation; CI egress/setup are unverified. Local `scripts/check.sh` now passes, but roadmap gate remains open until CI clean-checkout evidence is recorded.
- **Toolchain:** approved baseline is Go `1.27.4`, Node `26.14.0`, npm `11.21.3`, Ubuntu 24.04 LTS x86_64 + GitHub Actions Ubuntu, module `github.com/ardiyanw12/NOCingDASH/backend`, single Go module, Compose v2. The default session PATH resolves older Node/npm; use approved NVM bin path explicitly.
- `.gitignore` ignores `.env`, Node dependencies, build outputs, and generated artifacts; `.env.example` remains trackable. No `.env` exists.
- Frontend source-contract test is static source matching, not rendered DOM/accessibility-tree validation. Compose images are pinned for local validation; their license/security and production suitability review remain outstanding.
- `.gitignore` ignores `.env`, Node dependencies, build outputs, and generated artifacts; `.env.example` remains trackable. Verified `.env` absent and ignored.
- Frontend `npm ci`, source-contract check and build pass using Node 26.14.0/npm 11.21.3. The test is a static source check, not rendered DOM/accessibility-tree validation.
- PostgreSQL/TimescaleDB and Valkey tags/digests are pinned in local Compose and ran healthy/persistent, but license/security review and production suitability remain unverified. No production claim.
