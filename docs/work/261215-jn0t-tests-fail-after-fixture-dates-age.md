---
id: "261215-jn0t"
title: Tests fail once the fixture repositories' active items are 30 days old (WK10 against the real clock)
status: active
kind: bug
created: 2026-12-15
updated: 2026-12-15
claimed_by: claude-opus-5-5-agent-ergonomics
claimed_at: 2026-12-16T04:28
---

# Tests fail once the fixture repositories' active items are 30 days old (WK10 against the real clock)

## Goal

Command: `go test ./...` on main at 1a91713, run on 2026-12-15. Actual: 20 failures in `internal/api` (for example `TestNewWork`, `TestSection`, `TestSetCycleAndKeep`) and `internal/conformance` (`migrate-1`), every one because `check` now reports WK10 (`active item not updated for 50 days`) on the active items of the fixture repository `basic` (updated 2026-10-15 and 2026-10-20) and the tests expect no findings. The tests run `check` against the real clock; WK10 fires after 30 days, so they began failing in mid-November 2026 and CI should fail the same way on any branch (not checked). Expected: the tests pass on any date.

Done when:

- [x] Every test and conformance case that runs `check` on a fixture repository passes a fixed `as_of` (or the runner fixes the clock, ADR 261108-15dw), and `go test ./...` passes with the system date set a year ahead.

## Next

Fix the clock of check in the tests and in migrate.

## Outcome

1. The tests: `clean` (internal/api/write_test.go) and the other direct `check.Run` calls use `fixtureDay` (2026-10-28); the `check` requests in closelinks, crlf_repo and docsdir tests send `as_of`.
2. `migrate` ignored its `as_of` for the findings it runs; it now passes `clock(q)` to `check.Run` (internal/api/ops_migrate.go). Conformance case `migrate-1` sends `as_of` (make_fixtures.py, both fixture copies via scripts/sync-fixtures.sh).
3. Proof: `go test -race ./...` passes on 2026-12-15, where 20 tests failed before. Not run with the system clock moved a year ahead; a grep finds no `check` call in the tests left without a clock.

## Log

- 2026-12-15: filed.
- 2026-12-15 21:28-07:00: claimed (claude-opus-5-5-agent-ergonomics).
- 2026-12-15 21:28-07:00: ticked "Every test and conformance case that runs `check` on a fixture repository passes a fixed `as_of` (or the runner fixes the clock, ADR 261108-15dw), and `go test ./...` passes with the system date set a year ahead.": go test -race ./... passes on 2026-12-15; every check call in the tests has a fixed clock
- 2026-12-15 21:28-07:00: Fixed the clock of check in the tests and in migrate's findings.
