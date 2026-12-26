#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

MSG_FILE="$ROOT_DIR/.agents/scripts/COMMIT_MSG"

if [ ! -f "$MSG_FILE" ] || [ -z "$(tr -d '[:space:]' < "$MSG_FILE")" ]; then
  echo "Error: .agents/scripts/COMMIT_MSG is missing or empty."
  exit 1
fi

git add -A

if git diff --cached --quiet; then
  echo "Nothing to commit; working tree is clean."
  rm -f "$MSG_FILE"
  bash "$ROOT_DIR/.agents/scripts/hot_reload_key.sh"
  exit 0
fi

git commit -F "$MSG_FILE"
rm -f "$MSG_FILE"
bash "$ROOT_DIR/.agents/scripts/hot_reload_key.sh"
echo "Auto-commit completed."
