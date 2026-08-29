# Redoubt

A single-binary, offline-first toolkit for disaster preparedness: inventory,
logistics, and logging for food & water, firearms & ammunition, and
communications, with room to grow additional modules over time.

No cloud services, no accounts, no telemetry. Runs on a laptop, a Raspberry
Pi, or a USB stick.

## Modules

- **Dashboard** — household overview: days of supply, expiration warnings, status across modules
- **Food** / **Water** — inventory, calorie/litre tracking, expiration warnings, days-of-supply calculator
- **Armory** — firearms, ammunition, magazines, cleaning/maintenance log
- **Comms** — radio frequencies, contact roster, net schedules, message log, signal reports
- **Settings** — household size and location label (metric units throughout)

Planned: Medical/First Aid, Power & Fuel, Bug-Out Checklist, Documents Vault,
Skills & Training Log, Barter & Financial, Situational Journal.

## Build & run

Requires Go 1.27+.

```sh
git clone https://github.com/USERNAME/redoubt.git
cd redoubt
go build -o redoubt .
cp config.example.yaml config.yaml
./redoubt
```

This opens a dashboard at `localhost:8080` by default. See
`config.example.yaml` for available settings (port, bind address, database
path, household size).

Check which build you're running with:

```sh
./redoubt -version
```

## Releases

Tagged commits (`git tag vX.Y.Z && git push --tags`) are built by
[goreleaser](https://goreleaser.com) into `linux/amd64`, `linux/arm64`, and
`linux/arm` (Raspberry Pi) binaries with version info embedded via
`-ldflags`. See `.goreleaser.yaml`.

## Architecture

- Go standard library `net/http` for routing, server-rendered `html/template` + HTMX for the frontend — no JS framework, no build step
- SQLite via `modernc.org/sqlite` (pure Go, no cgo) for easy cross-compilation to ARM/Pi
- All HTML/CSS/JS/migrations embedded into the binary via `go:embed`

See [`brief.md`](brief.md) for the full project plan.

## License

MIT — see [LICENSE](LICENSE).
