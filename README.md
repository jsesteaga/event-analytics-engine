# Event Analytics Engine

A small Go API for event analytics: ingest events, summarize daily counts, measure funnels, track weekly retention, and view per-user timelines.

## Quick start

**Terminal 1 — start the server:**

```powershell
go run .
```

**Terminal 2 — load sample data and try the API:**

Use the `pulse` CLI (easiest) or curl against `http://localhost:8080`.

```powershell
go run ./cmd/pulse seed
go run ./cmd/pulse summary
go run ./cmd/pulse funnel
go run ./cmd/pulse retention
go run ./cmd/pulse timeline --user alice
```

Set `PULSE_URL` if your server isn't on `http://localhost:8080`.

## CLI commands

| Command | What it does |
|---------|--------------|
| `pulse seed` | POST sample events (alice, bob, charlie) |
| `pulse summary --from 2026-03-01 --to 2026-03-31` | Daily event counts |
| `pulse funnel --steps page_view,signup,subscription_started --from ... --to ...` | Funnel conversion |
| `pulse retention --entry signup --return feature_used --from ... --to ...` | Weekly cohort retention |
| `pulse timeline --user alice` | One user's event history |

All commands have sensible defaults for `--from` / `--to` (March 2026).

```powershell
go run ./cmd/pulse help
```

## API endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/events` | Ingest events (JSON array) |
| GET | `/summary?from=&to=` | Daily counts + totals |
| GET | `/funnel?steps=a,b,c&from=&to=` | Ordered funnel |
| GET | `/retention?entry_event=&return_event=&from=&to=&weeks=4` | Weekly retention cohorts |
| GET | `/users/{id}/timeline?from=&to=` | Single user timeline (404 if unknown user) |

## Project layout

```
api.go          HTTP handlers (API layer)
service.go      Business logic (service layer)
repository.go   SQLite queries (repository layer)
main.go         Server entrypoint
cmd/pulse/      Simple CLI client
cmd/seed/       Bulk random data generator (optional)
```

## Tests

```powershell
go test ./...
```

## Bulk seed (optional)

For a bigger dataset directly into SQLite (bypasses the API):

```powershell
go run ./cmd/seed --db ./pulse.db
```

Then start the server with `go run .`.
