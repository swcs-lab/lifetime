![Lifetime Banner](brand/readme-banner.png)

# Lifetime

<p>
  <img src="https://img.shields.io/badge/SWCS_Foundation-Lifetime-10b981?style=flat&logo=activity&logoColor=white" alt="SWCS Foundation" />
  <img src="https://img.shields.io/badge/Go-1.27_(CGO__ENABLED%3D0)-00ADD8?style=flat&logo=go&logoColor=white" alt="Go 1.27 Pure Go" />
  <img src="https://img.shields.io/badge/GoFiber-v2-00ACD7?style=flat" alt="GoFiber v2" />
  <img src="https://img.shields.io/badge/SQLite-Pure--Go_WAL-003B57?style=flat&logo=sqlite&logoColor=white" alt="Pure-Go SQLite" />
  <img src="https://img.shields.io/badge/Vue_3-Tailwind_v4-4FC08D?style=flat&logo=vuedotjs&logoColor=white" alt="Vue 3 + Tailwind v4" />
  <img src="https://img.shields.io/badge/Docker-Scratch_Multi--Arch-2496ED?style=flat&logo=docker&logoColor=white" alt="Docker Scratch" />
</p>

**Lifetime** is a lightweight, self-hosted uptime monitoring application and public status page built by **SWCS Foundation**. It compiles into a **single self-contained Go binary** with the **Vue 3 frontend embedded** (`//go:embed all:web/dist`) and uses **Pure-Go SQLite** (`CGO_ENABLED=0`) with zero external database or runtime dependencies.

---

## Quick Start

### 1. One-Line Installer / Upgrader (`curl | bash`)

Supports Linux & macOS (`amd64` / `arm64`). Automatically detects your OS/architecture, verifies SHA256 checksums, installs `lifetime` into your `PATH`, and upgrades existing installations when a newer release is available:

```sh
curl -fsSL https://raw.githubusercontent.com/swcs-lab/lifetime/main/install.sh | bash
```

Then run directly from anywhere:

```sh
lifetime
```

Useful CLI commands:

```sh
lifetime version      # Check installed version
lifetime reset totp   # Disable TOTP 2FA directly in storage/database.db
```

To uninstall:

```sh
curl -fsSL https://raw.githubusercontent.com/swcs-lab/lifetime/main/uninstall.sh | bash
```

### 2. Docker (`swcslab/lifetime`)

```sh
docker run -d \
  --name lifetime \
  -p 3000:3000 \
  -v "$(pwd)/storage:/app/storage" \
  swcslab/lifetime:latest
```

Open `http://localhost:3000` for the public status page, or `http://localhost:3000/login` for the admin dashboard (default password: `12345678`).

---

## Features

![Lifetime Preview](brand/image.png)

- **Multi-Protocol Uptime Monitoring**: Concurrent Go probe engine supporting `HTTP(S)` (status code + keyword matching), `TCP`, `DNS`, `Ping`, and `Heartbeat` checks.
- **Public Status Pages**:
  - `/` — Overall operational status, 90-day uptime bar strip with interactive tooltips, 24h/7d/30d/90d overall uptime, and recent status updates.
  - `/history` — Weekly navigable incident & status update history.
  - `/server/:id` — Per-monitor detail page (UUIDv7) with 90-day uptime, response-time area chart (`Avg`, `Max`, `Min` ms), and paginated event logs.
  - `/server/:id/calendar` — Multi-month uptime calendar view with monitor switcher and per-day tooltips.
- **Admin Control Panel (`/app/*`)**:
  - Protected by **JWT** (`HS256`) authentication at `/login` (password-only login; default initial password `12345678` stored in `settings` with forced password change on first sign-in) with optional **TOTP 2FA**.
  - **Dashboard** (`/app/dashboard`), **Analytics** (`/app/analytics`), **Servers** (`/app/servers`), **Reports** (`/app/reports` with CSV export), **Notifications** (`/app/notifications`), **Backup** (`/app/backup`), and **Settings** (`/app/settings`).
- **Mobile-Responsive**: Built mobile-first for phones, tablets, and desktops.

---

## Tech Stack

- **Backend**: Go (`CGO_ENABLED=0`), GoFiber v2, GORM + Pure-Go SQLite (`github.com/glebarez/sqlite` in WAL mode), JWT, `bcrypt`, `pquerna/otp`.
- **Frontend**: Vue 3 (TypeScript, `<script setup>`), Tailwind CSS v4, Vue Router, Pinia, `@pinia/colada`, `ky`, `zod`, `lucide-vue-next`.
- **Distribution**: Single binary (`bin/lifetime`) or multi-stage Docker image (`swcslab/lifetime`).

---

## Development

### 1. Local Build & Run

```sh
# Copy environment config
cp .env.example .env

# Install frontend dependencies and build single binary
cd web && npm install --legacy-peer-deps && cd ..
./.agents/scripts/build_binary.sh

# Run the self-contained server
./bin/lifetime
```

### 2. Development with Hot Reload (`air`)

```sh
air
```

Editing files and running `bash .agents/scripts/auto_commit.sh` rebuilds `web/dist` + `bin/lifetime-air` and triggers automatic browser reload via `/ws/hot-reload`.

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `3000` | HTTP server port |
| `LIFETIME_DB_PATH` | `storage/database.db` | Pure-Go SQLite master database path (yearly records stored in `storage/<YYYY>.db`) |
| `JWT_SECRET` | `lifetime-dev-secret-change-me` | Secret key for signing admin JWTs |
| `HOT_RELOAD` | `true` | Enable `/ws/hot-reload` WebSocket (disabled in `APP_ENV=production`) |

---

## Verification

Run the full verification suite (frontend lint/typecheck/build, `golangci-lint`, Go tests, and `CGO_ENABLED=0` binary build):

```sh
./.agents/scripts/verify.sh
```
