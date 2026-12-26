#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

VERSION="${1:-dev}"
OUT_DIR="bin/releases"
mkdir -p "$OUT_DIR"

echo "==> Building frontend (web/dist)..."
(cd web && npm run build)

PLATFORMS=(
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
)

for platform in "${PLATFORMS[@]}"; do
  GOOS="${platform%/*}"
  GOARCH="${platform#*/}"
  OUT_NAME="lifetime-${GOOS}-${GOARCH}"
  CLIENT_OUT_NAME="lifetime-client-${GOOS}-${GOARCH}"
  echo "==> Compiling ${OUT_NAME} (${VERSION})..."
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    go build -ldflags="-s -w -X main.Version=${VERSION}" \
    -o "${OUT_DIR}/${OUT_NAME}" .
  echo "==> Compiling ${CLIENT_OUT_NAME} (${VERSION})..."
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    go build -ldflags="-s -w -X lifetime/server/version.AppVersion=${VERSION}" \
    -o "${OUT_DIR}/${CLIENT_OUT_NAME}" ./cmd/lifetime-client
done

echo "==> Generating SHA256 checksums..."
(cd "$OUT_DIR" && shasum -a 256 lifetime-* > checksums.txt)

echo "✅ Release binaries ready in ${OUT_DIR}/"
