#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

echo "==> [1/4] Linting & building frontend (web/dist)..."
(cd web && npm run lint && npm run build)

echo "==> [2/4] Running golangci-lint..."
if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run
else
  echo "⚠️  golangci-lint not found, skipping lint."
fi

echo "==> [3/4] Running Go tests..."
CGO_ENABLED=0 go test ./...

echo "==> [4/4] Building single binary (CGO_ENABLED=0)..."
mkdir -p bin
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/lifetime .

echo "✅ All checks passed! Single binary ready at bin/lifetime"
