#!/usr/bin/env bash
set -euo pipefail

REPO="swcs-lab/lifetime"
GITHUB_API="https://api.github.com/repos/${REPO}/releases/latest"
BINARY_NAME="lifetime"
LAUNCHD_LABEL="tech.swcs.lifetime"
CF_SERVICE_NAME="lifetime-cloudflare"
CF_LAUNCHD_LABEL="tech.swcs.lifetime-cloudflare"
CF_GITHUB_API="https://api.github.com/repos/cloudflare/cloudflared/releases/latest"
CF_BIN=""
TMP_DIR=""

cleanup_tmp() {
  if [ -n "${TMP_DIR:-}" ] && [ -d "${TMP_DIR}" ]; then
    rm -rf "${TMP_DIR}"
  fi
}
trap cleanup_tmp EXIT

info()  { printf "\033[1;32m==>\033[0m %s\n" "$*"; }
warn()  { printf "\033[1;33m[warn]\033[0m %s\n" "$*"; }
error() { printf "\033[1;31m[error]\033[0m %s\n" "$*" >&2; exit 1; }

print_banner() {
  printf "\033[1;32m"
  cat <<'EOF'
  _     ___ _____ _____ _____ ___ __  __ _____
 | |   |_ _|  ___| ____|_   _|_ _|  \/  | ____|
 | |    | || |_  |  _|   | |  | || |\/| |  _|
 | |___ | ||  _| | |___  | |  | || |  | | |___
 |_____|___|_|   |_____| |_| |___|_|  |_|_____|
EOF
  printf "\033[0m"
  printf "  SWCS Foundation · Self-Hosted Uptime Monitor\n"
  printf "  https://github.com/%s\n\n" "$REPO"
}

detect_os() {
  case "$(uname -s)" in
    Linux*)  echo "linux" ;;
    Darwin*) echo "darwin" ;;
    *)       error "Unsupported OS: $(uname -s). Lifetime supports Linux and macOS." ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)             error "Unsupported architecture: $(uname -m). Lifetime supports amd64 and arm64." ;;
  esac
}

detect_local_ips() {
  if command -v ip >/dev/null 2>&1; then
    ip -4 -o addr show scope global 2>/dev/null | awk '{print $4}' | cut -d/ -f1 | awk '!seen[$0]++' || true
  elif command -v ifconfig >/dev/null 2>&1; then
    ifconfig 2>/dev/null | awk '/inet / && $2 != "127.0.0.1" {print $2}' | awk '!seen[$0]++' || true
  fi
}

detect_public_ip() {
  local ip_val=""
  ip_val="$(curl -fsS --max-time 3 https://api.ipify.org 2>/dev/null || curl -fsS --max-time 3 https://ifconfig.me 2>/dev/null || true)"
  ip_val="$(printf "%s" "$ip_val" | tr -d '[:space:]')"
  if printf "%s" "$ip_val" | grep -qE '^[0-9]{1,3}(\.[0-9]{1,3}){3}$'; then
    echo "$ip_val"
  fi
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

ensure_path_profile() {
  local dir="$1"
  if echo ":$PATH:" | grep -q ":${dir}:"; then
    return
  fi
  local export_line="export PATH=\"${dir}:\$PATH\""
  for rc in "${HOME}/.zshrc" "${HOME}/.bashrc" "${HOME}/.profile"; do
    if [ -f "$rc" ] && ! grep -Fq "$dir" "$rc"; then
      printf "\n# Added by Lifetime installer\n%s\n" "$export_line" >> "$rc"
      info "Added ${dir} to PATH in ${rc}"
    fi
  done
  export PATH="${dir}:${PATH}"
}

verify_checksum() {
  local file_path="$1"
  local checksum_file="$2"
  local asset_name="$3"

  local expected
  expected="$(grep -E "[[:space:]]${asset_name}\$" "$checksum_file" | awk '{print $1}' | head -n 1 || true)"
  if [ -z "$expected" ]; then
    warn "Checksum entry for ${asset_name} not found; skipping verification."
    return
  fi

  local actual=""
  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$file_path" | awk '{print $1}')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$file_path" | awk '{print $1}')"
  else
    warn "No sha256sum/shasum found; skipping checksum verification."
    return
  fi

  if [ "$expected" != "$actual" ]; then
    error "Checksum mismatch for ${asset_name}! Expected ${expected}, got ${actual}."
  fi
  info "SHA256 checksum verified."
}

stop_service_if_running() {
  local os="$1"
  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1; then
    if systemctl is-active --quiet lifetime 2>/dev/null; then
      info "Stopping existing lifetime systemd service..."
      sudo systemctl stop lifetime || true
    fi
  elif [ "$os" = "darwin" ]; then
    local plist="${HOME}/Library/LaunchAgents/${LAUNCHD_LABEL}.plist"
    if [ -f "$plist" ]; then
      launchctl bootout "gui/$(id -u)/${LAUNCHD_LABEL}" 2>/dev/null || launchctl unload "$plist" 2>/dev/null || true
    fi
  fi
  if pgrep -x "$BINARY_NAME" >/dev/null 2>&1; then
    pkill -x "$BINARY_NAME" || true
    sleep 1
  fi
}

setup_linux_systemd() {
  local bin_path="$1"
  local data_dir="/var/lib/lifetime"
  local unit_file="/etc/systemd/system/lifetime.service"

  info "Configuring systemd service (auto-start on boot + auto-restart)..."
  sudo mkdir -p "$data_dir"
  sudo tee "$unit_file" >/dev/null <<EOF
[Unit]
Description=Lifetime Uptime Monitor (SWCS Foundation)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=${data_dir}
ExecStart=${bin_path}
Restart=always
RestartSec=3
Environment=APP_ENV=production
Environment=PORT=3000
Environment=LIFETIME_DB_PATH=${data_dir}/database.db

[Install]
WantedBy=multi-user.target
EOF

  sudo systemctl daemon-reload
  sudo systemctl enable lifetime
  sudo systemctl restart lifetime
}

setup_macos_launchd() {
  local bin_path="$1"
  local data_dir="${HOME}/.local/share/lifetime"
  local launch_dir="${HOME}/Library/LaunchAgents"
  local plist="${launch_dir}/${LAUNCHD_LABEL}.plist"

  info "Configuring macOS LaunchAgent (auto-start on login + auto-restart)..."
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
  <key>WorkingDirectory</key>
  <string>${data_dir}</string>
  <key>EnvironmentVariables</key>
  <dict>
    <key>APP_ENV</key>
    <string>production</string>
    <key>PORT</key>
    <string>3000</string>
    <key>LIFETIME_DB_PATH</key>
    <string>${data_dir}/database.db</string>
  </dict>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>${data_dir}/lifetime.log</string>
  <key>StandardErrorPath</key>
  <string>${data_dir}/lifetime.log</string>
</dict>
</plist>
EOF

  launchctl bootout "gui/$(id -u)/${LAUNCHD_LABEL}" 2>/dev/null || launchctl unload "$plist" 2>/dev/null || true
  launchctl bootstrap "gui/$(id -u)" "$plist" 2>/dev/null || launchctl load -w "$plist"
}

setup_background_fallback() {
  local bin_path="$1"
  local data_dir="${HOME}/.local/share/lifetime"
  mkdir -p "$data_dir"
  info "Starting Lifetime in background (nohup)..."
  APP_ENV=production PORT=3000 LIFETIME_DB_PATH="${data_dir}/database.db" \
    nohup "$bin_path" > "${data_dir}/lifetime.log" 2>&1 < /dev/null &
}

start_and_enable_service() {
  local os="$1"
  local bin_path="$2"
  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    setup_linux_systemd "$bin_path"
  elif [ "$os" = "darwin" ]; then
    setup_macos_launchd "$bin_path"
  else
    setup_background_fallback "$bin_path"
  fi
}

find_cloudflared_bin() {
  if command -v cloudflared >/dev/null 2>&1; then
    command -v cloudflared
  elif [ -x "/usr/local/bin/cloudflared" ]; then
    echo "/usr/local/bin/cloudflared"
  elif [ -x "/opt/homebrew/bin/cloudflared" ]; then
    echo "/opt/homebrew/bin/cloudflared"
  fi
}

is_cloudflared_service_configured() {
  local os="$1"
  if [ "$os" = "linux" ] && { [ -f "/etc/systemd/system/${CF_SERVICE_NAME}.service" ] || [ -f "/etc/systemd/system/cloudflared.service" ]; }; then
    return 0
  elif [ "$os" = "darwin" ] && [ -f "${HOME}/Library/LaunchAgents/${CF_LAUNCHD_LABEL}.plist" ]; then
    return 0
  elif pgrep -x cloudflared >/dev/null 2>&1; then
    return 0
  elif [ -n "$(find_cloudflared_bin || true)" ]; then
    return 0
  fi
  return 1
}

stop_cloudflared_service_if_running() {
  local os="$1"
  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1; then
    if systemctl is-active --quiet "$CF_SERVICE_NAME" 2>/dev/null; then
      info "Stopping ${CF_SERVICE_NAME} systemd service..."
      sudo systemctl stop "$CF_SERVICE_NAME" || true
    fi
  elif [ "$os" = "darwin" ]; then
    local plist="${HOME}/Library/LaunchAgents/${CF_LAUNCHD_LABEL}.plist"
    if [ -f "$plist" ]; then
      launchctl bootout "gui/$(id -u)/${CF_LAUNCHD_LABEL}" 2>/dev/null || launchctl unload "$plist" 2>/dev/null || true
    fi
  fi
}

restart_cloudflared_service_if_configured() {
  local os="$1"
  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1 && [ -f "/etc/systemd/system/${CF_SERVICE_NAME}.service" ]; then
    sudo systemctl restart "$CF_SERVICE_NAME"
  elif [ "$os" = "darwin" ]; then
    local plist="${HOME}/Library/LaunchAgents/${CF_LAUNCHD_LABEL}.plist"
    if [ -f "$plist" ]; then
      launchctl bootstrap "gui/$(id -u)" "$plist" 2>/dev/null || launchctl load -w "$plist"
    fi
  fi
}

install_or_update_cloudflared() {
  local os="$1"
  local arch="$2"
  [ -n "$TMP_DIR" ] || TMP_DIR="$(mktemp -d)"

  info "Checking latest cloudflared release..."
  local cf_json cf_latest
  cf_json="$(curl -fsSL -H "Accept: application/vnd.github+json" "$CF_GITHUB_API" 2>/dev/null || true)"
  cf_latest="$(printf "%s" "$cf_json" | grep -oE '"tag_name"[[:space:]]*:[[:space:]]*"[^"]+"' | head -n 1 | sed -E 's/.*"([^"]+)"$/\1/' || true)"

  local existing_cf
  existing_cf="$(find_cloudflared_bin || true)"
  if [ -n "$existing_cf" ]; then
    local cf_current
    cf_current="$("$existing_cf" --version 2>/dev/null | awk '{print $3}' | head -n 1 || echo "unknown")"
    if [ -n "$cf_latest" ] && [ "$cf_current" = "$cf_latest" ]; then
      info "cloudflared is already up to date (${cf_current})."
      CF_BIN="$existing_cf"
      return
    fi
    if [ -n "$cf_latest" ]; then
      info "Updating cloudflared from ${cf_current} -> ${cf_latest}..."
    else
      info "Updating cloudflared..."
    fi
    stop_cloudflared_service_if_running "$os"
  else
    info "Installing cloudflared ${cf_latest:-latest}..."
  fi

  local cf_dl="${TMP_DIR}/cloudflared"
  if [ "$os" = "linux" ]; then
    curl -#fL "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-${arch}" -o "$cf_dl"
  else
    local tgz_path="${TMP_DIR}/cloudflared.tgz"
    curl -#fL "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-darwin-${arch}.tgz" -o "$tgz_path"
    tar -xzf "$tgz_path" -C "$TMP_DIR"
  fi
  chmod +x "$cf_dl"

  local cf_dir cf_target
  if [ -n "$existing_cf" ]; then
    cf_dir="$(dirname "$existing_cf")"
  else
    cf_dir="$(resolve_install_dir)"
  fi
  cf_target="${cf_dir}/cloudflared"

  if [ -w "$cf_dir" ] 2>/dev/null || { [ ! -e "$cf_dir" ] && mkdir -p "$cf_dir" 2>/dev/null; }; then
    mv -f "$cf_dl" "$cf_target"
  else
    info "Elevated permissions required to install cloudflared to ${cf_dir}..."
    sudo mkdir -p "$cf_dir"
    sudo mv -f "$cf_dl" "$cf_target"
    sudo chmod +x "$cf_target"
  fi

  ensure_path_profile "$cf_dir"
  restart_cloudflared_service_if_configured "$os"
  info "cloudflared ready at ${cf_target} ($("$cf_target" --version 2>/dev/null | awk '{print $3}' || echo "installed"))."
  CF_BIN="$cf_target"
}

setup_cloudflared_service() {
  local os="$1"
  local cf_bin="$2"
  local cf_token="$3"

  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    local unit_file="/etc/systemd/system/${CF_SERVICE_NAME}.service"
    info "Configuring ${CF_SERVICE_NAME} systemd service (auto-start on boot + auto-restart)..."
    sudo tee "$unit_file" >/dev/null <<EOF
[Unit]
Description=Lifetime Cloudflare Tunnel (SWCS Foundation)
After=network-online.target lifetime.service
Wants=network-online.target

[Service]
Type=simple
ExecStart=${cf_bin} tunnel --no-autoupdate run --token ${cf_token}
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
    sudo systemctl daemon-reload
    sudo systemctl enable "$CF_SERVICE_NAME"
    sudo systemctl restart "$CF_SERVICE_NAME"
    info "${CF_SERVICE_NAME} service is running and enabled on boot."
  elif [ "$os" = "darwin" ]; then
    local data_dir="${HOME}/.local/share/lifetime"
    local launch_dir="${HOME}/Library/LaunchAgents"
    local plist="${launch_dir}/${CF_LAUNCHD_LABEL}.plist"
    mkdir -p "$data_dir" "$launch_dir"
    info "Configuring macOS LaunchAgent ${CF_LAUNCHD_LABEL} (auto-start + auto-restart)..."
    cat > "$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>${CF_LAUNCHD_LABEL}</string>
  <key>ProgramArguments</key>
  <array>
    <string>${cf_bin}</string>
    <string>tunnel</string>
    <string>--no-autoupdate</string>
    <string>run</string>
    <string>--token</string>
    <string>${cf_token}</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>${data_dir}/cloudflared.log</string>
  <key>StandardErrorPath</key>
  <string>${data_dir}/cloudflared.log</string>
</dict>
</plist>
EOF
    launchctl bootout "gui/$(id -u)/${CF_LAUNCHD_LABEL}" 2>/dev/null || launchctl unload "$plist" 2>/dev/null || true
    launchctl bootstrap "gui/$(id -u)" "$plist" 2>/dev/null || launchctl load -w "$plist"
    info "${CF_SERVICE_NAME} LaunchAgent is running and enabled on startup."
  else
    local data_dir="${HOME}/.local/share/lifetime"
    mkdir -p "$data_dir"
    nohup "$cf_bin" tunnel --no-autoupdate run --token "$cf_token" > "${data_dir}/cloudflared.log" 2>&1 < /dev/null &
    info "cloudflared started in background (log: ${data_dir}/cloudflared.log)."
  fi
}

prompt_cloudflare_tunnel() {
  local os="$1"
  local arch="$2"

  if is_cloudflared_service_configured "$os"; then
    info "Cloudflare Tunnel is already installed. Checking for cloudflared updates..."
    install_or_update_cloudflared "$os" "$arch" || true
    return
  fi

  local cf_answer="n"
  if [ -r /dev/tty ]; then
    printf "\nApakah ingin menambahkan Cloudflare Tunnel? [y/N]: " > /dev/tty
    IFS= read -r cf_answer < /dev/tty || cf_answer="n"
  fi

  case "$cf_answer" in
    y|Y)
      local cf_token=""
      if [ -r /dev/tty ]; then
        printf "Masukkan Cloudflare Tunnel Token: " > /dev/tty
        IFS= read -r cf_token < /dev/tty || cf_token=""
      fi
      cf_token="$(printf "%s" "$cf_token" | tr -d '[:space:]')"
      if [ -z "$cf_token" ]; then
        warn "Cloudflare Tunnel Token kosong, melewati konfigurasi Cloudflare Tunnel."
        return
      fi
      install_or_update_cloudflared "$os" "$arch"
      setup_cloudflared_service "$os" "$CF_BIN" "$cf_token"
      ;;
  esac
}

print_runtime_summary() {
  local os="$1"
  local bin_path="$2"
  local version="$3"

  sleep 1
  local pid=""
  pid="$(pgrep -o "$BINARY_NAME" 2>/dev/null || true)"

  local ips public_ip primary_ip="127.0.0.1"
  ips="$(detect_local_ips)"
  public_ip="$(detect_public_ip)"
  if [ -n "$ips" ]; then
    primary_ip="$(printf "%s\n" "$ips" | head -n 1)"
  fi

  printf "\n\033[1;32m================ Lifetime Status ================\033[0m\n"
  printf "  Version   : %s\n" "$version"
  printf "  Binary    : %s\n" "$bin_path"
  printf "  Local URL : http://127.0.0.1:3000\n"
  if [ -n "$ips" ]; then
    while IFS= read -r ip_addr; do
      [ -n "$ip_addr" ] && printf "  Network   : http://%s:3000\n" "$ip_addr"
    done <<< "$ips"
  fi
  if [ -n "$public_ip" ]; then
    printf "  Public URL: http://%s:3000\n" "$public_ip"
  fi
  printf "  Admin URL : http://%s:3000/login\n" "$primary_ip"

  if [ -n "$pid" ]; then
    local rss_kb mem_pct rss_mb
    rss_kb="$(ps -p "$pid" -o rss= 2>/dev/null | tr -d '[:space:]' || echo "0")"
    mem_pct="$(ps -p "$pid" -o %mem= 2>/dev/null | tr -d '[:space:]' || echo "0.0")"
    rss_mb="$(awk -v kb="${rss_kb:-0}" 'BEGIN { printf "%.2f", kb/1024 }')"
    printf "  PID       : %s\n" "$pid"
    printf "  RAM Usage : %s MB (%s%% MEM)\n" "$rss_mb" "$mem_pct"
    if [ -r "/proc/${pid}/status" ]; then
      local vm_rss vm_peak
      vm_rss="$(awk '/^VmRSS:/ {print $2 " " $3}' "/proc/${pid}/status" 2>/dev/null || true)"
      vm_peak="$(awk '/^VmPeak:/ {print $2 " " $3}' "/proc/${pid}/status" 2>/dev/null || true)"
      [ -n "$vm_rss" ] && printf "  Proc Mem  : VmRSS %s | VmPeak %s\n" "$vm_rss" "${vm_peak:-n/a}"
    fi
  else
    warn "Lifetime process PID not detected yet."
  fi

  printf "\n  Commands:\n"
  printf "    lifetime version\n"
  printf "    lifetime reset totp\n"
  if [ "$os" = "linux" ] && command -v systemctl >/dev/null 2>&1; then
    printf "    systemctl status lifetime\n"
    printf "    journalctl -u lifetime -f\n"
    if [ -f "/etc/systemd/system/${CF_SERVICE_NAME}.service" ]; then
      printf "    systemctl status %s\n" "$CF_SERVICE_NAME"
      printf "    journalctl -u %s -f\n" "$CF_SERVICE_NAME"
    fi
  elif [ "$os" = "darwin" ]; then
    printf "    launchctl list | grep lifetime\n"
  fi
  printf "=================================================\n"
}

main() {
  print_banner
  command -v curl >/dev/null 2>&1 || error "curl is required to install Lifetime."

  local os arch asset_name latest_tag
  os="$(detect_os)"
  arch="$(detect_arch)"
  asset_name="${BINARY_NAME}-${os}-${arch}"

  info "Detected platform: ${os}/${arch}"
  info "Checking latest release from https://github.com/${REPO}..."

  local release_json
  release_json="$(curl -fsSL -H "Accept: application/vnd.github+json" "$GITHUB_API")"
  latest_tag="$(printf "%s" "$release_json" | grep -oE '"tag_name"[[:space:]]*:[[:space:]]*"[^"]+"' | head -n 1 | sed -E 's/.*"([^"]+)"$/\1/')"

  if [ -z "$latest_tag" ]; then
    error "Could not determine latest release tag from GitHub."
  fi

  local existing_bin=""
  if command -v "$BINARY_NAME" >/dev/null 2>&1; then
    existing_bin="$(command -v "$BINARY_NAME")"
  elif [ -x "/usr/local/bin/${BINARY_NAME}" ]; then
    existing_bin="/usr/local/bin/${BINARY_NAME}"
  elif [ -x "/opt/homebrew/bin/${BINARY_NAME}" ]; then
    existing_bin="/opt/homebrew/bin/${BINARY_NAME}"
  elif [ -x "${HOME}/.local/bin/${BINARY_NAME}" ]; then
    existing_bin="${HOME}/.local/bin/${BINARY_NAME}"
  fi

  local is_upgrade=false
  if [ -n "$existing_bin" ]; then
    local current_version
    current_version="$("$existing_bin" version 2>/dev/null | head -n 1 | tr -d '[:space:]' || echo "unknown")"
    info "Existing installation found at ${existing_bin} (version: ${current_version})"
    if [ "$current_version" = "$latest_tag" ]; then
      info "Lifetime is already up to date (${latest_tag}). Ensuring service is running..."
      start_and_enable_service "$os" "$existing_bin"
      prompt_cloudflare_tunnel "$os" "$arch"
      print_runtime_summary "$os" "$existing_bin" "$current_version"
      exit 0
    fi
    is_upgrade=true
    info "Upgrading Lifetime from ${current_version} -> ${latest_tag}..."
  else
    info "Installing Lifetime ${latest_tag}..."
  fi

  TMP_DIR="$(mktemp -d)"

  local base_url="https://github.com/${REPO}/releases/download/${latest_tag}"
  info "Downloading ${asset_name}..."
  curl -#fL "${base_url}/${asset_name}" -o "${TMP_DIR}/${BINARY_NAME}"
  if curl -fsSL "${base_url}/checksums.txt" -o "${TMP_DIR}/checksums.txt" 2>/dev/null; then
    verify_checksum "${TMP_DIR}/${BINARY_NAME}" "${TMP_DIR}/checksums.txt" "$asset_name"
  fi

  chmod +x "${TMP_DIR}/${BINARY_NAME}"

  stop_service_if_running "$os"

  local install_dir target_path
  if [ -n "$existing_bin" ]; then
    install_dir="$(dirname "$existing_bin")"
  else
    install_dir="$(resolve_install_dir)"
  fi
  target_path="${install_dir}/${BINARY_NAME}"

  if [ -w "$install_dir" ] 2>/dev/null || { [ ! -e "$install_dir" ] && mkdir -p "$install_dir" 2>/dev/null; }; then
    mv -f "${TMP_DIR}/${BINARY_NAME}" "$target_path"
  else
    info "Elevated permissions required to install to ${install_dir}..."
    sudo mkdir -p "$install_dir"
    sudo mv -f "${TMP_DIR}/${BINARY_NAME}" "$target_path"
    sudo chmod +x "$target_path"
  fi

  ensure_path_profile "$install_dir"
  start_and_enable_service "$os" "$target_path"

  local installed_ver
  installed_ver="$("$target_path" version 2>/dev/null || echo "$latest_tag")"
  if [ "$is_upgrade" = true ]; then
    info "Lifetime upgraded successfully to ${installed_ver} (${target_path})."
  else
    info "Lifetime installed successfully (${installed_ver}) at ${target_path}."
  fi
  prompt_cloudflare_tunnel "$os" "$arch"
  print_runtime_summary "$os" "$target_path" "$installed_ver"
}

main "$@"
