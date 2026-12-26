#!/usr/bin/env bash
set -e

DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$DIR"

# Resolve target port from env -> .env -> default 3000
TARGET_PORT="${PORT:-}"
if [ -z "$TARGET_PORT" ] && [ -f "$DIR/.env" ]; then
  TARGET_PORT=$(grep -E '^[[:space:]]*PORT=' "$DIR/.env" 2>/dev/null | tail -n1 | cut -d'=' -f2- | tr -d "\"'[:space:]" || true)
fi
TARGET_PORT="${TARGET_PORT:-3000}"

kill_pids() {
  local pids="$1"
  local label="$2"
  if [ -z "$pids" ]; then
    return 0
  fi

  local pid
  for pid in $pids; do
    if [ -n "$pid" ] && [ "$pid" != "$$" ] && [ "$pid" != "$PPID" ] && kill -0 "$pid" 2>/dev/null; then
      echo "🧹 [$label] Stopping lingering process PID $pid on port $TARGET_PORT..."
      kill -TERM "$pid" 2>/dev/null || true
    fi
  done

  sleep 0.5

  for pid in $pids; do
    if [ -n "$pid" ] && [ "$pid" != "$$" ] && [ "$pid" != "$PPID" ] && kill -0 "$pid" 2>/dev/null; then
      echo "⚡ [$label] Force-killing stubborn process PID $pid on port $TARGET_PORT..."
      kill -KILL "$pid" 2>/dev/null || true
    fi
  done
}

# 1. Kill any process currently listening on TARGET_PORT (e.g. :3000)
if command -v lsof >/dev/null 2>&1; then
  PORT_PIDS=$(lsof -nP -tiTCP:"$TARGET_PORT" -sTCP:LISTEN 2>/dev/null || true)
  kill_pids "$PORT_PIDS" "air-port-cleanup"
elif command -v fuser >/dev/null 2>&1; then
  fuser -k "${TARGET_PORT}/tcp" >/dev/null 2>&1 || true
fi

# 2. Also clean up any stray tmp/main binary belonging to this workspace
if command -v pgrep >/dev/null 2>&1; then
  STRAY_PIDS=$(pgrep -f "$DIR/tmp/main" 2>/dev/null || true)
  kill_pids "$STRAY_PIDS" "air-stray-cleanup"
fi

exit 0
