#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

echo "==> Building frontend (web/dist)..."
(cd web && npm run build)

echo "==> Building Pure-Go single binary (bin/lifetime)..."
mkdir -p bin
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/lifetime .

echo "✅ Built bin/lifetime ($(du -h bin/lifetime | cut -f1))"
