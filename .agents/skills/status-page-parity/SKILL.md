---
name: status-page-parity
description: 100% UI/UX and API parity specification modeled on status.mekari.com (/, /history, /:id, /:id/calendar) for Lifetime's public status pages.
---

# Skill: Public Status Page 100% Parity (`status.mekari.com`)

Lifetime's public status pages replicate 100% of the structure, visual tokens, and interactions of `status.mekari.com`:

## 1. Visual Design Tokens
- **Font**: `Roboto` (`400`, `700`)
- **Colors**:
  - Primary dark text: `#131a26`
  - Muted text: `#687790`
  - Border / divider: `#e5e5e5`
  - Up / Operational (Green): `#3bd671` (hover/dark: `#26b859` / `#2bcd63`)
  - Down / Outage (Red): `#df484a` (hover/dark: `#db3235` / `#d02427`)
  - Surface: `#ffffff` (light mode default), soft page background

## 2. Routes & Page Coverage

### A. `/` — Status Overview
1. **Header**: Brand title (`h1`) on left; `"Service status"` + `"Last updated <time> | Next update in <counter> sec."` (60s auto-refresh) on right.
2. **Overall Status Banner**: Big status dot + overall status headline (`"All systems operational"` / `"X monitors down"`) + latest downtime summary.
3. **Monitors List (`Uptime Last 90 days` + `Calendar` link)**:
   - Monitor name (links to `/:monitorId`), type/interval, uptime %, status badge, and **90-day daily uptime bar** with per-day hover tooltip (`date`, `ratio%`, `color`).
   - Pagination when needed.
4. **Overall Uptime Card**: 4-column grid with dividers (`Last 24 hours`, `Last 7 days`, `Last 30 days`, `Last 90 days`).
5. **Status Updates (`Last 7 days`)**: Announcement/incident feed card + `"Status update history"` link to `/history`.
6. **Floating Stats Bar (bottom-right)**: Status dot + `Total`, `Up`, `Down`, `Paused` counts.
7. **Footer**: `Fullscreen mode` toggle + `Alert sound on/off` toggle on left; legal/brand links on right.

### B. `/history` — Status Update History
1. **Header**: Brand title + `"← See the current status"` (`/`) on left; `"Service status"` / `"Updates history view"` on right.
2. **Navigation**: `"Status update history"` + `←` / datepicker / `→` week/range navigator.
3. **Weekly Feed Card**: Date-grouped incident & status update timeline with empty state (`"No updates for this date."`).

### C. `/:monitorId` — Monitor Detail
1. **Header**: Brand title + `"← Back to list"` (`/`) on left; `"Last updated ... | Next update in 60 sec."` on right.
2. **Detail Status Banner**: Big status dot + Monitor Name + `"Checked every X minute(s)"` + latest downtime summary.
3. **Uptime Card (`Last 90 days`)**: `"View full history"` link to `/:monitorId/calendar` + 90-day bar.
4. **Overall Uptime Card**: 4-column grid (`Last 24 hours`, `Last 7 days`, `Last 30 days`, `Last 90 days`).
5. **Response Time Card (`Last 90 days`)**: Area chart (`#3bd671` gradient fill) + 3-column metrics (`Avg. response time`, `Max. response time`, `Min. response time` in ms).
6. **Recent Events Table**: Columns `Event`, `Date-Time`, `Reason` (HTTP/error code + short & full detail), `Duration` + `"Load more events"` pagination.

### D. `/:monitorId/calendar` — Monitor Calendar View
1. **Header**: Brand title + `"← See the current status"` (`/:monitorId`) on left; `"Service status"` / `"Calendar"` on right.
2. **Controls**: Monitor name + Monitor switcher dropdown + `←` / datepicker / `→` period navigator.
3. **Calendar Grid**: Multi-month reversed-chronological grid where each day cell is color-coded by daily uptime % with hover tooltip.
