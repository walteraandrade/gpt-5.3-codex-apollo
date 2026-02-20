# Apollo Agent Guide

Purpose: help any coding agent get productive fast without breaking architecture.

## 60-second startup checklist

1. read `AGENTS.md`
2. read `README.md`
3. open target package + its tests
4. load matching skill from `.agents/skills/*`
5. run smallest relevant tests before wider suite

## What this project is

Apollo is a local-first Go terminal app for commit review triage.

Core user loop:
1. detect commits in a local repo
2. ingest commit metadata into local SQLite
3. notify user that review may be needed
4. triage status in TUI (`unreviewed|reviewed|ignored`)

## Current runtime architecture

Primary executable: `cmd/apollo/main.go`

Current startup flow:
1. load defaults from `internal/config/config.go`
2. resolve repo path and DB path (`<repo>/.apollo.db`)
3. open DB + apply schema (`internal/storage/storage.go`)
4. upsert repo record
5. run ingest (`internal/ingest/ingest.go`)
6. notify for newly ingested commits (`internal/notifier/notifier.go`)
7. launch Bubble Tea TUI (`internal/tui/*`)

Important: `internal/watcher/watcher.go` exists and is tested, but is not yet wired into `main.go`.

## Operator commands (quick reference)

- build: `make build`
- run: `make run` or `./bin/apollo <repo-path>`
- unit/full: `make test`
- race: `make test-race`
- coverage: `make test-coverage`
- integration: `make test-integration`

## Directory map (read this first)

- `cmd/apollo/` entrypoint wiring
- `internal/config/` locked v1 defaults + tests
- `internal/models/` domain structs/constants
- `internal/storage/` sqlite schema + persistence API
- `internal/ingest/` git log parsing + incremental ingest
- `internal/notifier/` desktop notify with terminal fallback
- `internal/watcher/` fsnotify debounce watcher
- `internal/tui/` Bubble Tea model/update/view
- `test/integration/` end-to-end ingest/notify/status flow
- `.agents/skills/` local skill library (agent navigation target)

## Invariants to preserve

1. Local-first: no remote services required.
2. SQLite stays source of truth for review state.
3. Status set remains exactly: `unreviewed`, `reviewed`, `ignored`.
4. Default UX starts from unreviewed triage.
5. Ingest remains idempotent (dedupe by commit hash).
6. Terminal fallback notification remains available.
7. Tests remain table-driven where practical.

## Non-goals (do not drift)

- no cloud sync or network dependency in core flow
- no status expansion beyond `unreviewed|reviewed|ignored` unless explicitly requested
- no cross-layer shortcuts (e.g. SQL in TUI, Bubble Tea in storage)

## Skill routing (agent navigation)

Use this table before coding:

| Task | Skill |
|---|---|
| Go architecture/perf/interfaces | `.agents/skills/golang-pro/SKILL.md` |
| Go testing approach | `.agents/skills/golang-testing/SKILL.md` |
| Go implementation patterns | `.agents/skills/golang-patterns/SKILL.md` |
| Bubble Tea UI behavior/layout | `.agents/skills/bubbletea/SKILL.md` |
| Generic terminal UX patterns | `.agents/skills/terminal-ui/SKILL.md` |
| Strict TDD workflow | `.agents/skills/test-driven-development/SKILL.md` |
| Isolated branch workspace | `.agents/skills/using-git-worktrees/SKILL.md` |
| Sprint/task planning | `.agents/skills/sprint-planner/SKILL.md` |

## Fast file-level playbooks

### Add/modify ingest behavior
- Read: `internal/ingest/ingest.go`, `internal/ingest/ingest_test.go`
- Verify:
  - first run seeds bounded history
  - second run only ingests new commits
  - parse stays tolerant to malformed lines
  - empty repo handling still returns cleanly (no hard failure on seed)

### Add/modify storage behavior
- Read: `internal/storage/storage.go`, `internal/storage/storage_test.go`
- Verify:
  - migration remains backward compatible
  - filters `all/unreviewed/reviewed/ignored` return expected sets
  - review transitions set/clear `reviewed_at` correctly
  - WAL pragma still applied in `storage.Open`

### Add/modify TUI behavior
- Read: `internal/tui/app.go`, `internal/tui/update.go`, `internal/tui/view.go`, `internal/tui/update_test.go`
- Verify:
  - keybindings stay stable (`j,k,f,r,u,i,q`)
  - filter cycle order preserved
  - selected commit status write-through still works

### Wire watcher into app loop
- Read: `internal/watcher/watcher.go`, `internal/watcher/watcher_test.go`, `cmd/apollo/main.go`
- Verify:
  - debounce behavior preserved
  - no goroutine leaks on shutdown
  - ingest + notify path remains idempotent under bursts

## Test commands

- unit: `make test`
- race: `make test-race`
- coverage: `make test-coverage`
- integration: `make test-integration`

## Validation matrix (minimum)

- package tests for touched code
- `make test`
- `make test-integration` when behavior crosses ingest/storage/notifier/tui boundaries
- run race tests for concurrency-sensitive changes (`watcher`, async paths)

## Common pitfalls

- Do not assume filter state is applied in TUI list; current `VisibleCommits()` returns full list.
- Do not remove `ignored`; it is part of v1 defaults and tests.
- Do not add network dependencies for core workflow.
- Do not break sqlite WAL setup in `storage.Open`.
- Do not assume CLI flag parsing exists; current entrypoint reads positional repo arg only.

## Definition of done for agent changes

1. architecture invariants still true
2. relevant unit tests pass
3. integration tests pass when touched area crosses boundaries
4. docs updated if behavior changed
