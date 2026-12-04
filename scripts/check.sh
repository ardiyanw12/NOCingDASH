#!/usr/bin/env bash
set -euo pipefail

GO_BIN="${GO_BIN:-go}"
GO_TOOLCHAIN="${GO_TOOLCHAIN:-1.27.4}"
NODE_REQUIRED="${NODE_REQUIRED:-v26.14.0}"
NPM_REQUIRED="${NPM_REQUIRED:-11.21.3}"

export GOTOOLCHAIN="go${GO_TOOLCHAIN}"
ACTUAL_GO_VERSION=$("$GO_BIN" version | awk '{print $3}')
if [[ "$ACTUAL_GO_VERSION" != "go${GO_TOOLCHAIN}" ]]; then
  echo "Go ${GO_TOOLCHAIN} required; found ${ACTUAL_GO_VERSION}" >&2
  exit 1
fi
ACTUAL_NODE_VERSION=$(node --version)
if [[ "$ACTUAL_NODE_VERSION" != "$NODE_REQUIRED" ]]; then
  echo "Node ${NODE_REQUIRED} required; found ${ACTUAL_NODE_VERSION}; put the pinned runtime on PATH" >&2
  exit 1
fi
ACTUAL_NPM_VERSION=$(npm --version)
if [[ "$ACTUAL_NPM_VERSION" != "$NPM_REQUIRED" ]]; then
  echo "npm ${NPM_REQUIRED} required; found ${ACTUAL_NPM_VERSION}; put the pinned runtime on PATH" >&2
  exit 1
fi
"$GO_BIN" -C backend test ./...
"$GO_BIN" -C backend vet ./...
"$GO_BIN" -C backend build -o /tmp/nocingdash-api ./...

npm ci --prefix apps/web --ignore-scripts --no-audit --no-fund
npm test --prefix apps/web
npm run build --prefix apps/web

POSTGRES_PASSWORD=task4-validation-only docker compose config --quiet
