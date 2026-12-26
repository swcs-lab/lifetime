---
name: uptime-monitor-engine
description: Architecture and design guide for Lifetime's concurrent Go uptime monitoring engine, probe types, incident state machine, and notifications.
---

# Skill: Uptime Monitor Engine

## 1. Core Concepts
Lifetime runs a lightweight in-process scheduler (`server/core/monitor/`) using Go goroutines and `context.Context` for clean cancellation.

- **Monitor**: Target configuration (`name`, `type`, `target`, `interval_seconds`, `timeout_ms`, `retries`, `expected_status`, `keyword`, `is_active`).
- **Probe Types**:
  - `http`: HTTP/HTTPS request with status code check, optional keyword match, and TLS certificate expiry inspection.
  - `tcp`: `net.DialTimeout("tcp", target, timeout)`.
  - `dns`: `net.Resolver` lookup (`A`, `AAAA`, `CNAME`, `TXT`, `MX`).
  - `ping`: ICMP or TCP-ping fallback (no root privileges required when using unprivileged UDP/TCP fallback).
  - `heartbeat`: Passive push endpoint (`/api/v1/heartbeat/:token`) that marks `DOWN` if no ping arrives within `interval_seconds + grace_seconds`.

## 2. State Machine & Retries
Avoid false positives by requiring `retries` consecutive failures before transitioning `UP -> DOWN`:
1. `UP` + probe fail -> `PENDING` (increment `consecutive_failures`).
2. `consecutive_failures >= retries` -> transition to `DOWN`, open an **Incident**, and dispatch **Notifications**.
3. `DOWN` + probe success -> transition to `UP`, resolve the active **Incident** (`resolved_at`, `duration_seconds`), and dispatch recovery **Notification**.

## 3. Graceful Shutdown
Pass a root `workerCtx, cancelWorkers := context.WithCancel(context.Background())` to the engine. On `SIGINT`/`SIGTERM`, call `cancelWorkers()` and wait for active probes (`sync.WaitGroup`) before closing SQLite.
