# Apollo

Local-first terminal app for commit review triage.

Apollo watches local git history at startup, stores review state in local SQLite, notifies for newly detected commits, and gives a keyboard-first TUI to triage status.

## What It Does

- Ingests commit metadata from a local repo.
- Stores review state in `<repo>/.apollo.db`.
- Preserves status vocabulary: `unreviewed`, `reviewed`, `ignored`.
- Sends desktop notifications first, terminal fallback second.
- Opens a Bubble Tea TUI focused on unreviewed triage.

## Quick Start

Requirements:
- Go 1.21+
- A local git repo

Build:

```bash
make build
```

Run against a repo path (recommended):

```bash
./bin/apollo /absolute/or/relative/repo/path
```

You can also run without building:

```bash
make run
```

Notes:
- If no repo path is provided, Apollo uses the current working directory.
- If DB path is not set, Apollo uses `<repo>/.apollo.db`.
- First run seeds last `N` commits (default `50`).
- Later runs ingest only commits from latest known hash to `HEAD`.

## Runtime Flow

Startup order in `cmd/apollo/main.go`:
1. Load defaults from `internal/config`.
2. Resolve repo path and DB path.
3. Open SQLite and apply migrations.
4. Upsert repo record.
5. Run ingest.
6. Notify for newly ingested commits.
7. Launch TUI.

`internal/watcher` exists and is tested, but is not yet wired into `main`.

## Keybindings

| Key | Action |
|-----|--------|
| `j` / down | Move down |
| `k` / up | Move up |
| `f` | Cycle filter (`unreviewed -> reviewed -> ignored -> all`) |
| `r` | Mark selected commit `reviewed` |
| `u` | Mark selected commit `unreviewed` |
| `i` | Mark selected commit `ignored` |
| `q` / `Ctrl+C` | Quit |

## Notifications

Desktop notifier behavior:
- Linux: `notify-send`
- macOS: `osascript`
- Unsupported or failure: terminal fallback (stderr)

## Tests

Run targeted tests first, then full suite:

```bash
# all packages
make test

# race detector
make test-race

# coverage summary
make test-coverage

# integration package only
make test-integration
```

Integration command under the hood:

```bash
go test -tags=integration ./test/integration/...
```

## Repo Layout

- `cmd/apollo/` orchestration entrypoint
- `internal/config/` defaults and config struct
- `internal/models/` domain types/constants
- `internal/storage/` schema and persistence API
- `internal/ingest/` git extraction/parsing
- `internal/notifier/` desktop + terminal notify path
- `internal/watcher/` fsnotify debounce watcher
- `internal/tui/` Bubble Tea model/update/view
- `test/integration/` end-to-end flow tests

## Current Constraints

- Single local repo per run (v1 behavior).
- Local-only operation (no remote service dependency).
- SQLite is source of truth for review state.

## Related Docs

- Agent guide: `AGENTS.md`
- Agent operating notes: `CLAUDE.md`
- Concept brief: `APOLLO_CONCEPT_BRIEF.md`
