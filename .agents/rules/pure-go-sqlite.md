# Rule: Pure-Go SQLite & Storage Discipline

1. **Zero CGO**:
   - **NEVER** import `github.com/mattn/go-sqlite3` or any CGO-dependent package.
   - Always use `github.com/glebarez/sqlite` (Pure-Go SQLite driver for GORM).
   - Every `go build` and CI/release build **MUST** pass with `CGO_ENABLED=0`.

2. **Storage Location**:
   - All persistent SQLite files **MUST** live in `storage/` (default: `storage/lifetime.db`, configurable via `LIFETIME_DB_PATH`).
   - Docker deployments mount `/app/storage` as a persistent volume.
   - Unit tests may use `:memory:`.

3. **SQLite Pragmas & Graceful Shutdown**:
   - Initialize SQLite with WAL mode and busy timeout:
     ```
     file:storage/lifetime.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)
     ```
   - On `SIGINT` / `SIGTERM`, cancel background monitor workers first, shut down Fiber, execute `PRAGMA wal_checkpoint(TRUNCATE);`, and close `sql.DB`.
