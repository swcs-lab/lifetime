---
name: curl-docker-distribution
description: Guidelines for Lifetime's curl | bash installer (install.sh) and minimal multi-stage Docker image.
---

# Skill: `curl | bash` & Docker Distribution

## 1. `install.sh` (Single-Binary Installer)
- Detect OS (`uname -s` -> `linux` / `darwin`) and Arch (`uname -m` -> `amd64` / `arm64`).
- Download `lifetime-<os>-<arch>` and `checksums.txt` from GitHub Releases.
- Verify SHA256 checksum (`sha256sum` on Linux, `shasum -a 256` on macOS).
- Install binary to `/usr/local/bin/lifetime` (or `~/.local/bin/lifetime` if non-root).
- Create data directory (`~/.lifetime/storage` or `/var/lib/lifetime/storage`) and optionally print or install a `systemd` unit.

## 2. `Dockerfile` (Multi-Stage Minimal Image)
- **Stage 1 (`node:22-alpine`)**: Build `web/dist`.
- **Stage 2 (`golang:alpine`)**: `CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/lifetime .`.
- **Stage 3 (`alpine:latest` or `gcr.io/distroless/static-debian12`)**:
  - Include `ca-certificates` and `tzdata` (critical for HTTPS monitor TLS verification and timestamps).
  - Copy `/app/bin/lifetime`.
  - Create/mount `/app/storage` for SQLite persistence.
  - Expose default port (e.g. `3000` or `8080`).
