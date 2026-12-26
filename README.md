# Lifetime

**Lifetime** is a lightweight, self-hosted uptime monitoring application and public status page built by **SWCS Foundation**. It compiles into a **single self-contained Go binary** with the **Vue 3 frontend embedded** (`//go:embed all:web/dist`) and uses **Pure-Go SQLite** (`CGO_ENABLED=0`) with zero external database or runtime dependencies.

---

## Features

- **Multi-Protocol Uptime Monitoring**: Concurrent Go probe engine supporting `HTTP(S)` (status code + keyword matching), `TCP`, `DNS`, `Ping`, and `Heartbeat` checks.
- **Public Status Pages**:
  - `/` — Overall operational status, 90-day uptime bar strip with interactive tooltips, 24h/7d/30d/90d overall uptime, and recent status updates.
  - `/history` — Weekly navigable incident & status update history.
  - `/:id` — Per-monitor detail page with 90-day uptime, response-time area chart (`Avg`, `Max`, `Min` ms), and paginated event logs.
  - `/:id/calendar` — Multi-month uptime calendar view with monitor switcher and per-day tooltips.
- **Admin Control Panel (`/app/*`)**:
  - Protected by **JWT** (`HS256`) authentication at `/login` (password-only login; default initial password `12345678` stored in `settings` with forced password change on first sign-in).
  - **Dashboard** (`/app/dashboard`), **Analytics** (`/app/analytics`), **Servers** (`/app/servers`), **Reports** (`/app/reports` with CSV export), and **Settings** (`/app/settings`).
- **Mobile-Responsive**: Built mobile-first for phones, tablets, and desktops.

---

## Tech Stack

- **Backend**: Go (`CGO_ENABLED=0`), GoFiber v2, GORM + Pure-Go SQLite (`github.com/glebarez/sqlite` in WAL mode), JWT, `bcrypt`.
- **Frontend**: Vue 3 (TypeScript, `<script setup>`), Tailwind CSS v4, Vue Router, Pinia, `@pinia/colada`, `ky`, `zod`, `lucide-vue-next`.
- **Distribution**: Single binary (`bin/lifetime`) or multi-stage Docker image.

---

## Quick Start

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

Open `http://localhost:3000` for the public status page, or `http://localhost:3000/login` for the admin dashboard (default password: `12345678`).

### 2. Development with Hot Reload (`air`)

```sh
air
```

Editing files and running `bash .agents/scripts/hot_reload_key.sh` rebuilds `web/dist` + `bin/lifetime-air` and triggers automatic browser reload via `/ws/hot-reload`.

### 3. Docker

```sh
docker build -t swcs/lifetime:latest .
docker run -d --name lifetime -p 3000:3000 -v "$(pwd)/storage:/app/storage" swcs/lifetime:latest
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `3000` | HTTP server port |
| `LIFETIME_DB_PATH` | `storage/lifetime.db` | Pure-Go SQLite database path |
| `JWT_SECRET` | `lifetime-dev-secret-change-me` | Secret key for signing admin JWTs |
| `HOT_RELOAD` | `true` | Enable `/ws/hot-reload` WebSocket (disabled in `APP_ENV=production`) |

---

## Verification

Run the full verification suite (frontend lint/typecheck/build, `golangci-lint`, Go tests, and `CGO_ENABLED=0` binary build):

```sh
./.agents/scripts/verify.sh
```
