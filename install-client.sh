#!/usr/bin/env bash
set -euo pipefail

REPO="swcs-lab/lifetime"
GITHUB_API="https://api.github.com/repos/${REPO}/releases/latest"
BINARY_NAME="lifetime-client"
SERVICE_NAME="lifetime-client"
LAUNCHD_LABEL="tech.swcs.lifetime-client"
TMP_DIR=""

SERVER_URL="${LIFETIME_SERVER_URL:-}"
API_KEY="${LIFETIME_API_KEY:-}"
CLIENT_FORMAT="${LIFETIME_CLIENT_FORMAT:-}"

cleanup_tmp() {
  if [ -n "${TMP_DIR:-}" ] && [ -d "${TMP_DIR}" ]; then
    rm -rf "${TMP_DIR}"
  fi
}
trap cleanup_tmp EXIT

info()  { printf "\033[1;32m==>\033[0m %s\n" "$*"; }
warn()  { printf "\033[1;33m[warn]\033[0m %s\n" "$*"; }
error() { printf "\033[1;31m[error]\033[0m %s\n" "$*" >&2; exit 1; }

while [ $# -gt 0 ]; do
  case "$1" in
    --server)
      SERVER_URL="${2:-}"
      shift 2
      ;;
    --key)
      API_KEY="${2:-}"
      shift 2
      ;;
    --format)
      CLIENT_FORMAT="${2:-}"
      shift 2
      ;;
    *)
      error "Unknown argument: $1"
      ;;
  esac
done

[ -n "$SERVER_URL" ] || error "--server <URL> is required."
[ -n "$API_KEY" ] || error "--key <API_KEY> is required."
[ -n "$CLIENT_FORMAT" ] || error "--format <group///url///name|||...> is required."

detect_os() {
  case "$(uname -s)" in
    Linux*)  echo "linux" ;;
    Darwin*) echo "darwin" ;;
    *)       error "Unsupported OS: $(uname -s)." ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)             error "Unsupported architecture: $(uname -m)." ;;
  esac
}

resolve_install_dir() {
  if [ -d "/opt/homebrew/bin" ] && [ -w "/opt/homebrew/bin" ] && echo ":$PATH:" | grep -q ":/opt/homebrew/bin:"; then
    echo "/opt/homebrew/bin"
    return
  fi
  if [ -d "/usr/local/bin" ] && [ -w "/usr/local/bin" ]; then
    echo "/usr/local/bin"
    return
  fi
  if command -v sudo >/dev/null 2>&1; then
    echo "/usr/local/bin"
    return
  fi
  echo "${HOME}/.local/bin"
}

verify_checksum() {
  local file_path="$1"
  local checksum_file="$2"
  local asset_name="$3"

  local expected
  expected="$(grep -E "[[:space:]]${asset_name}\$" "$checksum_file" | awk '{print $1}' | head -n 1 || true)"
  if [ -z "$expected" ]; then
    return
  fi
  local actual=""
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$file_path" | awk '{print $1}')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$file_path" | awk '{print $1}')"
  else
    return
  fi
  if [ "$expected" != "$actual" ]; then
    error "Checksum mismatch for ${asset_name}!"
  fi
  info "SHA256 checksum verified."
}

setup_service() {
  local os="$1"
  local bin_path="$2"

  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    local env_file="/etc/default/${SERVICE_NAME}"
    local unit_file="/etc/systemd/system/${SERVICE_NAME}.service"
    info "Configuring ${SERVICE_NAME} systemd service (auto-start on boot + auto-restart)..."
    sudo tee "$env_file" >/dev/null <<EOF
LIFETIME_SERVER_URL=${SERVER_URL}
LIFETIME_API_KEY=${API_KEY}
LIFETIME_CLIENT_FORMAT=${CLIENT_FORMAT}
EOF
    sudo chmod 600 "$env_file"
    sudo tee "$unit_file" >/dev/null <<EOF
[Unit]
Description=Lifetime Client Agent (SWCS Foundation)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
EnvironmentFile=${env_file}
ExecStart=${bin_path}
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
    sudo systemctl daemon-reload
    sudo systemctl enable "$SERVICE_NAME"
    sudo systemctl restart "$SERVICE_NAME"
    info "${SERVICE_NAME} service is running and connected via SSE."
  elif [ "$os" = "darwin" ]; then
    local data_dir="${HOME}/.local/share/lifetime-client"
    local launch_dir="${HOME}/Library/LaunchAgents"
    local plist="${launch_dir}/${LAUNCHD_LABEL}.plist"
    mkdir -p "$data_dir" "$launch_dir"
    cat > "$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>${LAUNCHD_LABEL}</string>
  <key>ProgramArguments</key>
  <array>
    <string>${bin_path}</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>LIFETIME_SERVER_URL</key>
    <string>${SERVER_URL}</string>
    <key>LIFETIME_API_KEY</key>
    <string>${API_KEY}</string>
    <key>LIFETIME_CLIENT_FORMAT</key>
    <string>${CLIENT_FORMAT}</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>${data_dir}/lifetime-client.log</string>
  <key>StandardErrorPath</key>
  <string>${data_dir}/lifetime-client.log</string>
</dict>
</plist>
EOF
    launchctl bootout "gui/$(id -u)/${LAUNCHD_LABEL}" 2>/dev/null || launchctl unload "$plist" 2>/dev/null || true
    launchctl bootstrap "gui/$(id -u)" "$plist" 2>/dev/null || launchctl load -w "$plist"
    info "${SERVICE_NAME} LaunchAgent is running."
  else
    local data_dir="${HOME}/.local/share/lifetime-client"
    mkdir -p "$data_dir"
    LIFETIME_SERVER_URL="$SERVER_URL" LIFETIME_API_KEY="$API_KEY" LIFETIME_CLIENT_FORMAT="$CLIENT_FORMAT" \
      nohup "$bin_path" > "${data_dir}/lifetime-client.log" 2>&1 < /dev/null &
    info "lifetime-client started in background."
  fi
}

main() {
  command -v curl >/dev/null 2>&1 || error "curl is required."
  local os arch asset_name latest_tag
  os="$(detect_os)"
  arch="$(detect_arch)"
  asset_name="${BINARY_NAME}-${os}-${arch}"

  info "Detected platform: ${os}/${arch}"
  local release_json
  release_json="$(curl -fsSL -H "Accept: application/vnd.github+json" "$GITHUB_API")"
  latest_tag="$(printf "%s" "$release_json" | grep -oE '"tag_name"[[:space:]]*:[[:space:]]*"[^"]+"' | head -n 1 | sed -E 's/.*"([^"]+)"$/\1/')"
  [ -n "$latest_tag" ] || error "Could not determine latest release tag."

  local existing_bin=""
  if command -v "$BINARY_NAME" >/dev/null 2>&1; then
    existing_bin="$(command -v "$BINARY_NAME")"
  elif [ -x "/usr/local/bin/${BINARY_NAME}" ]; then
    existing_bin="/usr/local/bin/${BINARY_NAME}"
  fi

  local need_download=true
  if [ -n "$existing_bin" ]; then
    local cur
    cur="$("$existing_bin" version 2>/dev/null | head -n 1 | tr -d '[:space:]' || echo "unknown")"
    if [ "$cur" = "$latest_tag" ]; then
      info "lifetime-client is already up to date (${latest_tag}). Updating configuration..."
      need_download=false
    fi
  fi

  local install_dir target_path
  if [ -n "$existing_bin" ]; then
    install_dir="$(dirname "$existing_bin")"
  else
    install_dir="$(resolve_install_dir)"
  fi
  target_path="${install_dir}/${BINARY_NAME}"

  if [ "$need_download" = true ]; then
    TMP_DIR="$(mktemp -d)"
    local base_url="https://github.com/${REPO}/releases/download/${latest_tag}"
    info "Downloading ${asset_name} (${latest_tag})..."
    curl -#fL "${base_url}/${asset_name}" -o "${TMP_DIR}/${BINARY_NAME}"
    if curl -fsSL "${base_url}/checksums.txt" -o "${TMP_DIR}/checksums.txt" 2>/dev/null; then
      verify_checksum "${TMP_DIR}/${BINARY_NAME}" "${TMP_DIR}/checksums.txt" "$asset_name"
    fi
    chmod +x "${TMP_DIR}/${BINARY_NAME}"
    if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1 && systemctl is-active --quiet "$SERVICE_NAME" 2>/dev/null; then
      sudo systemctl stop "$SERVICE_NAME" || true
    fi
    if [ -w "$install_dir" ] 2>/dev/null || { [ ! -e "$install_dir" ] && mkdir -p "$install_dir" 2>/dev/null; }; then
      mv -f "${TMP_DIR}/${BINARY_NAME}" "$target_path"
    else
      sudo mkdir -p "$install_dir"
      sudo mv -f "${TMP_DIR}/${BINARY_NAME}" "$target_path"
      sudo chmod +x "$target_path"
    fi
  fi

  setup_service "$os" "$target_path"
  info "lifetime-client (${latest_tag}) ready at ${target_path}."
}

main "$@"
