# Redoubt — Project Plan

## Overview

A single-binary Go application providing a suite of offline-first management tools for
disaster preparedness: inventory, logistics, and logging for food/water, firearms &
ammunition, and communications, with room to grow additional modules over time.

Distributed as a single compiled binary (no install step). Runs on a laptop,
Raspberry Pi, or directly from a USB stick. Works fully offline — no internet
dependency at build-time-embedded-asset load or at runtime.

## Runtime Model

On launch, the binary:
1. Opens (or creates) a SQLite database file located next to the executable
   (override via `-db <path>` flag).
2. Runs any pending schema migrations automatically.
3. Starts an HTTP server on `localhost:<port>` (default port TBD) and opens the
   user's default browser to it. If running headless (e.g. Pi over SSH), prints
   the URL instead of attempting to launch a browser.
4. Optionally binds to `0.0.0.0` (via flag) so other devices on a local
   network/mesh can access the dashboard — e.g. one Pi acting as a shared
   "household dashboard."

No cloud services, no external API calls, no telemetry.

## Architecture

```
Browser (localhost or LAN)
        │  HTTP + HTMX
        ▼
Go HTTP server (stdlib net/http, Go 1.22+ pattern routing)
        │
        ▼
Service layer (internal/<module>)
        │
        ▼
SQLite (modernc.org/sqlite — pure Go, no cgo)
        │
        ▼
prepper.db (same dir as binary by default)
```

### Key technical decisions (locked in)

| Concern | Decision |
|---|---|
| SQLite driver | `modernc.org/sqlite` (pure Go, no cgo) — required for clean cross-compilation to ARM (Pi) without a C toolchain |
| DB location | Same directory as the executable by default; overridable via `-db` flag |
| Frontend | Server-rendered HTML + HTMX. No JS build pipeline, no npm — keeps the binary self-contained and easy to cross-compile/embed |
| Asset embedding | All HTML/CSS/JS/migrations embedded via `go:embed` — binary is the entire product |
| HTTP routing | Standard library `net/http` only, no external router dependency |
| Cross-compilation | `goreleaser` for multi-arch builds: linux/amd64, linux/arm64, linux/arm (Pi) |
| Auth | Optional local password gate (off by default), relevant if the dashboard is bound to a shared local network |
| Sensitive data at rest | Armory (serial numbers) and Documents Vault modules should support optional local encryption (e.g. `age` or `nacl/secretbox`) since the DB file itself could be lost or stolen |
| Config | Flags only by default; optional `config.yaml` next to the binary for persistent settings (port, bind address, household size, units) |
| Licensing | TBD — likely an offline-verifiable signed license file since the product has no internet connection to phone home to |

## Data Model Pattern

Every module follows the same three-layer shape so new modules are mechanical to add:

1. **model** — Go struct + corresponding SQLite table
2. **store** — plain CRUD (`List`, `Create`, `Update`, `Delete`, plus module-specific
   queries like `ExpiringWithin(days)`)
3. **handler** — HTTP handlers returning HTML fragments (HTMX) under `/<module>/*`,
   mounted into the main router

### Shared/cross-cutting tables
- `settings` — household size, unit preferences (imperial/metric), location labels.
  Needed from day one since Food & Water's "days of supply" calculator depends on
  household size.

## Modules

### Phase 1 (build first)

**Food & Water** — two separate tables (not a combined table with a type
discriminator), joined together only in the UI/reporting layer:

- `food_items`: name, category, quantity, unit, calories_per_unit, expires_at,
  location, notes
- `water_items`: name/source, gallons, purification_method, expires_at (if
  applicable), location, notes
- Shared calculator: total calories ÷ household_size ÷ 2000/day, and total
  gallons ÷ household_size ÷ 1 gal/day → "days of supply" for each, surfaced
  together in one dashboard view
- Expiration/rotation warnings, color-coded (expired / expiring soon / good)
- Basic CRUD UI: sortable/filterable inventory table, quick add/edit/delete

### Phase 2

- **Armory** — firearms (make/model/serial — local-only, consider encryption),
  ammunition by caliber, magazines, cleaning/maintenance log, round-count tracking
- **Comms Log** — radio frequencies (GMRS/FRS/HAM), contact roster, net schedules,
  message log, signal reports

### Phase 3 (additional modules, in rough priority order)

- **Medical/First Aid** — supplies with expiration tracking, prescriptions, basic
  protocol references
- **Power & Fuel** — generator run hours, fuel stock (gas/diesel/propane) with
  stabilizer rotation reminders, solar/battery bank status
- **Bug-Out / Go-Bag Checklist** — per-person kits, weight tracking, gear condition
- **Documents Vault** — encrypted local storage for scanned IDs, deeds, insurance
- **Skills & Training Log** — certifications and drills with expiration tracking
- **Barter/Financial** — precious metals, cash reserves, barter-goods inventory
- **Water Sources & Maps** — offline waypoints (lat/long), notes on wells/streams/
  filtration points
- **Situational Journal** — dated freeform log entries

## Open Questions for Plan Mode to Resolve

- Default HTTP port and whether it should be configurable via flag vs config file
  vs both
- Exact migration tooling approach (hand-rolled versioned SQL files via `go:embed`
  vs a lightweight migration library)
- Whether Armory/Documents encryption is opt-in per-module or a single app-wide
  encrypted-at-rest mode
- Licensing/distribution mechanism specifics
- Repo/module layout details (package naming, `internal/` boundaries) — propose
  a concrete directory tree before writing code

## Explicit Non-Goals (for now)

- No cloud sync, accounts, or telemetry of any kind
- No mobile app — the local web UI is responsive but this is not a native app project
- No JS framework/build step (React, Vue, etc.) — HTMX + server-rendered HTML only