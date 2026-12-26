# AGENTS.md — Lifetime (SWCS Foundation)

Project guidelines and architecture rules for AI agents and contributors working on **Lifetime** by **SWCS Foundation**.

**Lifetime** is a lightweight, self-hosted uptime monitoring application (an UptimeRobot alternative) designed to be fast, minimal, and effortless to install via a **single-line `curl | bash` installer** or **Docker image**. It compiles into a **single self-contained Go binary** with the **Vue.js frontend embedded** (`//go:embed all:web/dist`) and uses **Pure-Go SQLite** (`CGO_ENABLED=0`) with zero external database or runtime dependencies.

---

## Tech Stack

- **Backend (`server/` & `main.go`)**:
  - **Go** (`CGO_ENABLED=0` mandatory)
  - **GoFiber v2** (`github.com/gofiber/fiber/v2`) — HTTP API, SSE/WebSocket live status, static SPA serving
  - **GORM** (`gorm.io/gorm`) + **Pure-Go SQLite** (`github.com/glebarez/sqlite`) — WAL mode enabled
  - **Validator** (`github.com/go-playground/validator/v10`), `godotenv`, `bcrypt`, JWT (single/multi-admin auth)
  - **Monitor Engine**: Native Go goroutine worker pool + `time.Ticker` scheduler (HTTP/HTTPS, TCP, DNS, Ping, SSL expiry, Heartbeat/Push)
  - **Notification Dispatchers**: Webhook, Discord, Slack, Telegram, SMTP Email
- **Frontend (`web/`)**:
  - **Vue 3** (TypeScript, `<script setup>`, Vite)
  - **Tailwind CSS v4** (`@tailwindcss/vite`)
  - **Vue Router**, **Pinia**, **`@pinia/colada`** (or `ky` HTTP client)
  - **Icons**: `lucide-vue-next` (or `vue-icons-plus`)
- **Single-Binary Embed & Distribution**:
  - `main.go` embeds `web/dist` via `//go:embed all:web/dist` and `fs.Sub(embeddedFrontend, "web/dist")` (modeled after `sawang-template/main.go`).
  - `install.sh`: `curl -fsSL <release-url>/install.sh | bash` for Linux/macOS (`amd64`/`arm64`).
  - `Dockerfile`: Multi-stage build (`node:22-alpine` -> `golang:alpine` `CGO_ENABLED=0` -> `alpine` / `scratch`) with `/app/bin/lifetime` and `/app/storage`.

---

## Architecture Rules

### 1. Single-Binary & Embedded Frontend (`main.go`)
- `main.go` **MUST** embed the built Vue.js bundle using:
  ```go
  //go:embed all:web/dist
  var embeddedFrontend embed.FS
  ```
- Extract `webFS, err := fs.Sub(embeddedFrontend, "web/dist")` and pass it to the router.
- The router **MUST** serve `/api/v1/*` routes first, static assets from `webFS`, and fall back to `index.html` for client-side Vue Router history routes (never intercepting `/api/*`).
- Always ensure `web/dist` is built before running `go build`.
- All compiled binaries **MUST** be placed in `bin/` (e.g., `bin/lifetime`), never in the repository root or `tmp/`.

### 2. Pure-Go SQLite & Storage Discipline
- **NEVER** introduce CGO dependencies (such as `mattn/go-sqlite3`). Every build **MUST** succeed with `CGO_ENABLED=0`.
- Use `github.com/glebarez/sqlite` with WAL mode (`_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)`).
- All SQLite `.db` files **MUST** live inside `storage/` (default: `storage/lifetime.db`; in Docker: `/app/storage/lifetime.db`). Unit tests may use `:memory:`.
- On graceful shutdown (`SIGINT` / `SIGTERM`), `main.go` **MUST** stop monitor workers cleanly, shut down Fiber, execute `PRAGMA wal_checkpoint(TRUNCATE);`, and close the SQL connection.

### 3. Backend Modular Structure (`server/`)
- **`server/config/`**: Environment config (`godotenv`) and Pure-Go SQLite initialization + auto-migration.
- **`server/core/`**: Shared infrastructure:
  - `response/`: Standardized JSON response helpers (`Success`, `Created`, `Error`, `Paginated`).
  - `security/`: Password hashing (`bcrypt`), JWT middleware, API token validation.
  - `monitor/`: Probe runners (HTTP, TCP, DNS, Ping, SSL), worker pool, incident state machine (`UP` / `DOWN` / `DEGRADED`).
  - `notifier/`: Alert channels (Webhook, Discord, Slack, Telegram, Email).
- **`server/modules/<name>/`**: Self-contained feature modules (e.g., `auth`, `monitors`, `incidents`, `status_pages`, `notifications`, `settings`):
  - `model/<name>.model.go` (GORM models & DTOs)
  - `service/<name>.service.go` (business logic & validation)
  - `handler/<name>.handler.go` (GoFiber v2 `func(c *fiber.Ctx) error`)
  - `<name>.router.go` (`Routes(v1, db)` & `PublicRoutes(...)`)
  - `<name>.generate.go` (`Migrate(db)`)
- **`server/router/`**: Registers `/api/v1/*`, `/health`, `/status/:slug` (public status page API), and embedded SPA fallback.
- **GoFiber v2 Only**: Never import `github.com/gofiber/fiber/v3`.

### 4. Frontend Modular Structure (`web/src/`)
- **`web/src/views/`**: Feature pages (`dashboard/`, `monitors/`, `incidents/`, `status-pages/`, `notifications/`, `settings/`, `auth/`, `public/`).
- **`web/src/services/`**: Typed HTTP client (`http.ts`) and per-module API services.
- **`web/src/stores/`**: Pinia stores (`authStore.ts`, `themeStore.ts`, `monitorStore.ts`).
- **`web/src/components/`**: Reusable UI components (status badges, uptime sparklines/bars, response-time charts, modals).
- **`web/src/routers/`**: Modular Vue Router configuration.
- **No Native Browser Dialogs**: Never use `window.alert()`, `window.confirm()`, or `window.prompt()`. Use custom modal/toast components.
- **English Identifiers**: All code symbols, DB tables/columns, and API fields must use English.

---

## Standard Commands

- **Verify all (FE lint/build, BE lint, Go tests, `CGO_ENABLED=0` build)**:
  ```sh
  ./.agents/scripts/verify.sh
  ```
- **Build single binary (`web/dist` + `bin/lifetime`)**:
  ```sh
  ./.agents/scripts/build_binary.sh
  ```
- **Run locally**:
  ```sh
  make run
  ```
- **Build multi-arch release binaries (`bin/releases/`)**:
  ```sh
  ./.agents/scripts/build_release.sh
  ```
- **Auto commit & hot-reload trigger**:
  Write commit message to `.agents/scripts/COMMIT_MSG` and run `bash .agents/scripts/auto_commit.sh` (never `git push` unless requested).

---

## `.agents/` Directory Guide

- **`.agents/rules/`**: Architectural constraints (Pure-Go SQLite, Single-Binary Embed, GoFiber v2 modular backend, Vue 3 modular frontend, REST JSON standard, naming conventions).
- **`.agents/scripts/`**: Automation scripts (`verify.sh`, `build_binary.sh`, `build_release.sh`, `clear_sqlite.sh`).
- **`.agents/skills/`**: Domain guides for agents (`single-binary-embed`, `uptime-monitor-engine`, `curl-docker-distribution`, `sqlite-pure-go`).
- **`.agents/workflows/`**: Step-by-step playbooks (`verify-and-run.md`, `add-monitor-type.md`, `add-notifier.md`, `release-build.md`).
