#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

rm -f storage/*.db storage/*.db-wal storage/*.db-shm
echo "✅ Cleared SQLite database files in storage/"
