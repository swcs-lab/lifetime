#!/usr/bin/env bash
set -e
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$DIR"

GOPATH_BIN="$(go env GOPATH 2>/dev/null)/bin"
export PATH="$PATH:$GOPATH_BIN:$HOME/go/bin:/opt/homebrew/bin:/usr/local/bin"
mkdir -p ./bin

(cd web && npm run build)

CGO_ENABLED=0 go build -buildvcs=false -o ./bin/lifetime-air .
