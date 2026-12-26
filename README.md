![Lifetime Banner](brand/readme-banner.png)

# Lifetime

<p>
  <img src="https://img.shields.io/badge/SWCS_Foundation-Lifetime-10b981?style=flat&logo=activity&logoColor=white" alt="SWCS Foundation" />
  <img src="https://img.shields.io/badge/Version-v0.1.0-131a26?style=flat" alt="Version" />
  <img src="https://img.shields.io/badge/Build-Single_Binary_(go%3Aembed)-059669?style=flat" alt="Single Binary" />
  <img src="https://img.shields.io/badge/CGO__ENABLED-0_(Pure_Go)-00ADD8?style=flat&logo=go&logoColor=white" alt="CGO_ENABLED=0" />
  <img src="https://img.shields.io/badge/Database-Pure--Go_SQLite_(WAL)-003B57?style=flat&logo=sqlite&logoColor=white" alt="Pure-Go SQLite" />
  <img src="https://img.shields.io/badge/Docker-Alpine_Multi--Stage-2496ED?style=flat&logo=docker&logoColor=white" alt="Docker" />
  <img src="https://img.shields.io/badge/Auth-JWT_HS256_%2B_TOTP-f59e0b?style=flat" alt="JWT + TOTP" />
  <img src="https://img.shields.io/badge/UI-Mobile_Responsive-6366f1?style=flat" alt="Mobile Responsive" />
</p>

**Lifetime** is a lightweight, self-hosted uptime monitoring application and public status page built by **SWCS Foundation**. It compiles into a **single self-contained Go binary** with the **Vue 3 frontend embedded** (`//go:embed all:web/dist`) and uses **Pure-Go SQLite** (`CGO_ENABLED=0`) with zero external database or runtime dependencies.

### Backend Stack
<p>
  <img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/GoFiber-v2.52.16-00ACD7?style=flat" alt="GoFiber v2" />
  <img src="https://img.shields.io/badge/GORM-v1.31.2-0f766e?style=flat" alt="GORM" />
  <img src="https://img.shields.io/badge/glebarez%2Fsqlite-v1.11.0-003B57?style=flat&logo=sqlite&logoColor=white" alt="glebarez/sqlite" />
  <img src="https://img.shields.io/badge/gofiber%2Fwebsocket-v2.2.1-0284c7?style=flat" alt="WebSocket" />
  <img src="https://img.shields.io/badge/golang--jwt-v5.4.0-d97706?style=flat&logo=jsonwebtokens&logoColor=white" alt="JWT" />
  <img src="https://img.shields.io/badge/pquerna%2Fotp-v1.5.0-7c3aed?style=flat" alt="TOTP" />
  <img src="https://img.shields.io/badge/validator-v10.30.6-2563eb?style=flat" alt="Validator" />
  <img src="https://img.shields.io/badge/godotenv-v1.5.1-475569?style=flat" alt="godotenv" />
</p>

### Frontend & Tooling Stack
<p>
  <img src="https://img.shields.io/badge/Vue-3.5.47-4FC08D?style=flat&logo=vuedotjs&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/Vite-8.4.2-646CFF?style=flat&logo=vite&logoColor=white" alt="Vite" />
  <img src="https://img.shields.io/badge/Tailwind_CSS-4.3.5-06B6D4?style=flat&logo=tailwindcss&logoColor=white" alt="Tailwind CSS" />
  <img src="https://img.shields.io/badge/Pinia-4.1.0-ffd859?style=flat&logo=pinia&logoColor=131a26" alt="Pinia" />
  <img src="https://img.shields.io/badge/Pinia_Colada-2.0.4-f59e0b?style=flat" alt="Pinia Colada" />
  <img src="https://img.shields.io/badge/Vue_Router-5.6.1-3fb984?style=flat" alt="Vue Router" />
  <img src="https://img.shields.io/badge/ky-2.3.0-0ea5e9?style=flat" alt="ky" />
  <img src="https://img.shields.io/badge/Zod-4.6.7-3E67B1?style=flat&logo=zod&logoColor=white" alt="Zod" />
  <img src="https://img.shields.io/badge/OTPAuth-9.6.0-8b5cf6?style=flat" alt="OTPAuth" />
  <img src="https://img.shields.io/badge/QRCode-1.5.4-131a26?style=flat" alt="QRCode" />
  <img src="https://img.shields.io/badge/Lucide_Vue-1.0.0-F56565?style=flat" alt="Lucide" />
  <img src="https://img.shields.io/badge/Vitest-5.1.2-6E9F18?style=flat&logo=vitest&logoColor=white" alt="Vitest" />
  <img src="https://img.shields.io/badge/Playwright-1.65.2-2EAD33?style=flat&logo=playwright&logoColor=white" alt="Playwright" />
</p>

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
