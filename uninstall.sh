#!/usr/bin/env bash
set -euo pipefail

BINARY_NAME="lifetime"
CLIENT_BINARY_NAME="lifetime-client"
LAUNCHD_LABEL="tech.swcs.lifetime"
CF_SERVICE_NAME="lifetime-cloudflare"
CF_LAUNCHD_LABEL="tech.swcs.lifetime-cloudflare"
CLIENT_SERVICE_NAME="lifetime-client"
CLIENT_LAUNCHD_LABEL="tech.swcs.lifetime-client"

info() { printf "\033[1;32m==>\033[0m %s\n" "$*"; }
warn() { printf "\033[1;33m[warn]\033[0m %s\n" "$*"; }

remove_file() {
  local target="$1"
  if [ ! -e "$target" ]; then
    return
  fi
  if [ -w "$(dirname "$target")" ]; then
    rm -f "$target"
  elif command -v sudo >/dev/null 2>&1; then
    sudo rm -f "$target"
  else
    warn "Cannot remove ${target}: permission denied."
    return
  fi
  info "Removed: ${target}"
}

remove_dir() {
  local dir="$1"
  if [ ! -d "$dir" ]; then
    return
  fi
  if [ -w "$(dirname "$dir")" ]; then
    rm -rf "$dir"
  elif command -v sudo >/dev/null 2>&1; then
    sudo rm -rf "$dir"
  else
    warn "Cannot remove ${dir}: permission denied."
    return
  fi
  info "Removed database directory: ${dir}"
}

cleanup_services() {
  # Linux systemd cleanup
  if command -v systemctl >/dev/null 2>&1; then
    local reloaded=false
    for svc in lifetime "$CF_SERVICE_NAME" "$CLIENT_SERVICE_NAME"; do
      if systemctl is-active --quiet "$svc" 2>/dev/null; then
        info "Stopping ${svc} systemd service..."
        sudo systemctl stop "$svc" || true
      fi
      if systemctl is-enabled --quiet "$svc" 2>/dev/null; then
        info "Disabling ${svc} systemd service..."
        sudo systemctl disable "$svc" || true
      fi
      if [ -f "/etc/systemd/system/${svc}.service" ]; then
        remove_file "/etc/systemd/system/${svc}.service"
        reloaded=true
      fi
    done
    if [ "$reloaded" = true ]; then
      sudo systemctl daemon-reload || true
    fi
  fi

  # macOS launchd cleanup
  for lbl in "$LAUNCHD_LABEL" "$CF_LAUNCHD_LABEL" "$CLIENT_LAUNCHD_LABEL"; do
    local plist="${HOME}/Library/LaunchAgents/${lbl}.plist"
    if [ -f "$plist" ]; then
      info "Unloading macOS LaunchAgent (${lbl})..."
      launchctl bootout "gui/$(id -u)/${lbl}" 2>/dev/null || launchctl unload "$plist" 2>/dev/null || true
      remove_file "$plist"
    fi
  done

  # Stop any remaining process
  if pgrep -x "$BINARY_NAME" >/dev/null 2>&1; then
    info "Stopping running lifetime process..."
    pkill -x "$BINARY_NAME" || true
  fi
}

main() {
  info "Uninstalling Lifetime..."

  cleanup_services

  local found=false
  for bin_name in "$BINARY_NAME" "$CLIENT_BINARY_NAME"; do
    for path in \
      "$(command -v "$bin_name" 2>/dev/null || true)" \
      "/usr/local/bin/${bin_name}" \
      "/opt/homebrew/bin/${bin_name}" \
      "${HOME}/.local/bin/${bin_name}"
    do
      if [ -n "$path" ] && [ -e "$path" ]; then
        remove_file "$path"
        found=true
      fi
    done
  done
  remove_file "/etc/default/${CLIENT_SERVICE_NAME}"

  if [ "$found" = false ]; then
    warn "No installed lifetime binary found in standard locations."
  fi

  # Ask whether to delete SQLite database & storage (default: No)
  local answer="n"
  if [ -r /dev/tty ]; then
    printf "Apakah database SQLite & folder storage ikut dihapus? [y/N]: " > /dev/tty
    IFS= read -r answer < /dev/tty || answer="n"
  else
    printf "Apakah database SQLite & folder storage ikut dihapus? [y/N]: "
    IFS= read -r answer || answer="n"
  fi

  case "$answer" in
    y|Y)
      remove_dir "./storage"
      remove_dir "/var/lib/lifetime"
      remove_dir "${HOME}/.local/share/lifetime"
      info "Database dan storage telah dihapus."
      ;;
    *)
      # Clean up only log file if keeping database
      rm -f "${HOME}/.local/share/lifetime/lifetime.log" 2>/dev/null || true
      info "Database SQLite dipertahankan (tidak dihapus)."
      ;;
  esac

  info "Lifetime uninstall complete."
}

main "$@"
