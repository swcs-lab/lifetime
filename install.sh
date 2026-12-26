#!/usr/bin/env bash
set -euo pipefail

REPO="swcs-lab/lifetime"
GITHUB_API="https://api.github.com/repos/${REPO}/releases/latest"
BINARY_NAME="lifetime"

info()  { printf "\033[1;32m==>\033[0m %s\n" "$*"; }
warn()  { printf "\033[1;33m[warn]\033[0m %s\n" "$*"; }
error() { printf "\033[1;31m[error]\033[0m %s\n" "$*" >&2; exit 1; }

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

resolve_install_dir() {
  # Prefer standard PATH directories so `lifetime` is directly runnable everywhere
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
    if [ -f "$rc" ]; then
      if ! grep -Fq "$dir" "$rc"; then
        printf "\n# Added by Lifetime installer\n%s\n" "$export_line" >> "$rc"
        info "Added ${dir} to PATH in ${rc}"
      fi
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

main() {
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
      info "Lifetime is already up to date (${latest_tag})."
      exit 0
    fi
    is_upgrade=true
    info "Upgrading Lifetime from ${current_version} -> ${latest_tag}..."
  else
    info "Installing Lifetime ${latest_tag}..."
  fi

  local tmp_dir
  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' EXIT

  local base_url="https://github.com/${REPO}/releases/download/${latest_tag}"
  info "Downloading ${asset_name}..."
  curl -fsSL "${base_url}/${asset_name}" -o "${tmp_dir}/${BINARY_NAME}"
  if curl -fsSL "${base_url}/checksums.txt" -o "${tmp_dir}/checksums.txt" 2>/dev/null; then
    verify_checksum "${tmp_dir}/${BINARY_NAME}" "${tmp_dir}/checksums.txt" "$asset_name"
  fi

  chmod +x "${tmp_dir}/${BINARY_NAME}"

  local install_dir target_path
  if [ -n "$existing_bin" ]; then
    install_dir="$(dirname "$existing_bin")"
  else
    install_dir="$(resolve_install_dir)"
  fi
  target_path="${install_dir}/${BINARY_NAME}"

  if [ -w "$install_dir" ] 2>/dev/null || [ ! -e "$install_dir" ] && mkdir -p "$install_dir" 2>/dev/null; then
    mv -f "${tmp_dir}/${BINARY_NAME}" "$target_path"
  else
    info "Elevated permissions required to install to ${install_dir}..."
    sudo mkdir -p "$install_dir"
    sudo mv -f "${tmp_dir}/${BINARY_NAME}" "$target_path"
    sudo chmod +x "$target_path"
  fi

  ensure_path_profile "$install_dir"

  local installed_ver
  installed_ver="$("$target_path" version 2>/dev/null || echo "$latest_tag")"
  if [ "$is_upgrade" = true ]; then
    info "Lifetime upgraded successfully to ${installed_ver} (${target_path})."
  else
    info "Lifetime installed successfully (${installed_ver}) at ${target_path}."
  fi
  info "Run 'lifetime' to start the server, or 'lifetime version' to check the version."
}

main "$@"
