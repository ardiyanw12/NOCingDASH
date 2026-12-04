# CI workflow notes

`.github/workflows/ci.yml` runs `bash scripts/check.sh` on GitHub-hosted Ubuntu 24.04 for pushes and pull requests. The workflow pins Go 1.27.4 and Node 26.14.0, installs Compose v2, disables Go module cache until the nested-module cache path is configured and verified, and uses read-only repository permissions.

The local check script is the shared command sequence. Individual local checks pass, but wrapper completion output and CI runner execution remain unverified until the workflow runs on GitHub Actions. Do not report the Phase 0 reproducibility gate passed based only on local checks.
