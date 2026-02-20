# Apollo Agent Operating Notes

This file defines how agents should work in this repo.

## Quick operating loop

1. align on requested behavior
2. inspect target package + tests
3. change smallest viable surface
4. validate locally (package tests -> wider tests)
5. update docs when user-visible behavior shifts

## Mission focus

Build and maintain a local-first commit triage tool, not a generic git dashboard.

Prioritize:
1. reliable commit detection/ingest
2. durable local review state
3. fast keyboard-first triage UX

## Architecture contract

Respect this layering:
- `models` -> domain types/constants only
- `storage` -> persistence only
- `ingest` -> git extraction/parsing only
- `notifier` -> notification transport only
- `watcher` -> fs events only
- `tui` -> presentation + interaction only
- `cmd/apollo` -> orchestration only

Avoid cross-layer leakage (example: no SQL in TUI, no Bubble Tea in storage).

## Change protocol

For behavior changes:
1. write or adjust tests first
2. keep change scoped to one layer when possible
3. run smallest relevant test set, then broader suite
4. update docs when behavior/flow changes

Minimum validation matrix:
- touched package tests
- `make test`
- include `make test-integration` for cross-layer behavior changes

Execution order expectation:
- run the narrowest relevant tests first
- broaden only after narrow tests pass
- for watcher/concurrency-sensitive work, include `make test-race`

## Navigation protocol for agents

Before deep work:
1. read `AGENTS.md`
2. open target package + its tests
3. load matching skill from `.agents/skills/*`

Skill entrypoints:
- Go implementation: `.agents/skills/golang-pro/SKILL.md`
- Go tests/TDD: `.agents/skills/golang-testing/SKILL.md`, `.agents/skills/test-driven-development/SKILL.md`
- TUI work: `.agents/skills/bubbletea/SKILL.md`, `.agents/skills/terminal-ui/SKILL.md`
- workflow isolation: `.agents/skills/using-git-worktrees/SKILL.md`

## Existing behavior to keep stable

- default statuses: `unreviewed|reviewed|ignored`
- DB path default: `<repo>/.apollo.db`
- initial seed uses last N commits (default 50)
- incremental ingest uses latest known hash -> `HEAD`
- notifier tries desktop first, then terminal fallback
- TUI keybindings listed in `README.md`

## CLI/runtime reality checks

- current app accepts repo path as positional argument only
- if no repo arg and no config override, code currently falls back to a hardcoded local path
- avoid documenting speculative flags/env vars unless implemented

## Practical implementation notes

- `internal/watcher` is implemented/tested but not yet integrated in `main`.
- `internal/tui/VisibleCommits()` currently returns full list; filtering UI is partly surfaced but not applied there yet.
- preserve sqlite WAL mode unless a migration strategy is introduced.

## If uncertain

Do not guess silently.
- document assumption in PR/notes, or
- add a test that locks expected behavior, then implement against it.
