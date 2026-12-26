---
name: sqlite-pure-go
description: Pure-Go SQLite (glebarez/sqlite) configuration, WAL concurrency, and retention pruning for Lifetime.
---

# Skill: Pure-Go SQLite (`glebarez/sqlite`)

## 1. Connection & Pragmas
Always open SQLite with WAL mode and a generous busy timeout so concurrent monitor workers and API reads do not hit `SQLITE_BUSY`:

```go
dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)", dbPath)
db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
```

## 2. Connection Pool Tuning
For SQLite in Go, restrict writer contention by setting:
```go
sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(1)
```
(Or use a dedicated write channel/queue for high-frequency `monitor_checks` inserts.)

## 3. Data Retention
Monitor checks grow continuously. Include a periodic background pruner (e.g., hourly) that deletes `monitor_checks` older than `RETENTION_DAYS` (default `30` days) and runs `PRAGMA optimize;`.
