# dtc

desktop trash can — a local ticket box. It stores, views and lists tickets: one ticket records an
idea together with the approach already decided for working on it, so the idea is not lost. Later an
agent, on the user's request, connects to the box, reads tickets and updates them when the work is
finished.

Stack:

- Go 1.25 + [miso](https://github.com/curtisnewbie/miso) `v0.4.19` — web server, config, SQLite.
- JavaScript frontend, embedded in the binary and hosted by miso at `/static` (`internal/static`).
- SQLite, file `~/.dtc/dtc.db`, created on startup.

The app's tickets live in its SQLite database. They are not this repo's workflow tickets: specs and
implementation tickets for changing dtc itself stay in `.scratch/` (see the agent skills below).

## Layout

```
main.go                 // miso.BootstrapServer, nothing else
conf.yml                // miso config
internal/server/        // bootstrap wiring, callbacks, version
internal/config/        // props and defaults; sqlite path
internal/web/           // route registration (misoapi generated body)
internal/domain/        // domain logic
internal/repo/          // data access
internal/static/        // embedded frontend, served at /static
doc/schema/             // schema.sql baseline + alter_ddl.sql increments
doc/agents/             // workflow docs
```

## Build and run

```
go build ./...
go test ./...
go run .                # http://127.0.0.1:7788, UI at /static
```

## Database

SQLite at `~/.dtc/dtc.db`, connected by the miso sqlite middleware; `internal/config` resolves the
path and creates `~/.dtc` before the component bootstraps. The schema record is `doc/schema/`:
`schema.sql` is the current full baseline, `alter_ddl.sql` the append-only increments. A table
change updates both.

## Agent skills

### Issue tracker

Feature tickets and specs live as markdown under `.scratch/`. See `doc/agents/issue-tracker.md`.

### Triage labels

The five default triage labels, one string per role. See `doc/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `doc/adr/` at the repo root. See `doc/agents/domain.md`.

### Code review

Read before writing and when reviewing code. See `doc/agents/code-review.md`.
