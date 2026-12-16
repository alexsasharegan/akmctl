---
id: "261215-zkc7"
title: "Agent ergonomics: --as from AKM_AGENT, quiet check, path, help that teaches"
status: done
kind: feature
created: 2026-12-15
updated: 2026-12-15
closed: 2026-12-15
decisions: [261215-0e7m]
---

# Agent ergonomics: --as from AKM_AGENT, quiet check, path, help that teaches

## Goal

Make the commands agents run most cost fewer turns. Evidence, from 115 agent sessions in the maintainer's vault: `--help` ran 264 times in 61 sessions, with 128 usage errors (claim refused on an empty Next 27, claim without `--as` 23, claiming a raw item 14, an unknown `--kind` or `new` kind 14, wrong `set`/`section`/`close` forms, `--mode` case); `check` ran 793 times and printed 181 standing warnings (19.9K characters) each time on a clean vault; agents found item paths with `ls` globs that break on spaces, aliases and the move to done/. Approved by the maintainer in chat on 2026-12-15.

Done when:

- [x] `claim` (every command with `--as`) takes its name from `AKM_AGENT` when `--as` is left out; the flag wins; with neither, the error names both. Tests.
- [x] `check` text view prints errors in full and only a count of warnings; `--warnings` prints them all. JSON output and exit codes unchanged; the Windows smoke check (`0 errors`) still matches. Tests.
- [x] `akmctl path <id>` prints the item's repository-relative path wherever it lives (done/ included), `--abs` the absolute one; unknown id exits non-zero with a message. Tests.
- [x] Usage errors teach: an enum parameter's error lists the allowed values, help lists them, a usage error prints the command's usage line, a claim refused on an empty Next prints the `section` command that fixes it, a claim of a raw item says how to make it ready, and enum values are read case-insensitively on the command line. Tests.
- [x] `akmctl commit`: conflicts with ADRs 261029-nyv6 and 261030-tbkh (the tool never stages or commits). Not built; a proposed ADR describes it for the maintainer to decide.
- [x] CHANGELOG Unreleased entries, glossary terms, help, skills (both copies) and README updated.

## Next

## Outcome

1. `AKM_AGENT`: `claim` takes its name from it when `--as` is left out; the flag wins; with neither the command fails naming both (internal/cli/cli.go; `api.Param` exposes a parameter's spec). Proof: `TestClaimTakesItsNameFromAKMAgent`.
2. Quiet `check`: the text view prints errors and `N errors, M warnings (not shown; akmctl check --warnings prints them)`; `--warnings` and `--rules` print all. JSON, exit codes and the `N errors, M warnings` prefix that `scripts/windows-smoke.ps1` matches are unchanged; the `check-broken` golden file did not change. Proof: `TestCheckPrintsErrorsAndCountsWarnings`.
3. `akmctl path <id> [--abs]`: a CLI command over `find` (internal/cli/path.go), done/ included; unknown id exits 2 with nothing on stdout. Proof: `TestPathPrintsWhereARecordLives`.
4. Usage errors teach (internal/cli/teach.go): allowed values in the error and in help, the usage line on usage errors, the fix commands for a claim refused on an empty Next or a raw item, enum values in any case. API errors and JSON unchanged. Proof: `TestUsageErrorsTeach`. `claim --next` not added: ADR 261101-09yd chose the refusal over that parameter.
5. `akmctl commit` not built: accepted ADRs 261029-nyv6 and 261030-tbkh say the tool never stages or commits. Proposed ADR 261215-0e7m carries the design for the maintainer.
6. Docs: CHANGELOG (four entries), glossary ("Agent name variable", "Path command", the Rule row), API spec section 5, help, both copies of the `akm` and `akm-track-work` skills, README (its walkthrough claimed before writing Next, which `claim` refuses; fixed).

Verified: gofmt -l prints nothing, go vet ./... clean, go test -race on internal/cli, internal/initrepo and cmd/akmctl passes, prettier format:check passes, akmctl check 0 errors. `go test ./...` has 20 failures in internal/api and internal/conformance, the same on main, all WK10 against today's clock: filed as 261215-jn0t.

Decision: 261215-0e7m (proposed, not implemented).

## Log

- 2026-12-15: filed.
- 2026-12-15 21:03-07:00: claimed (claude-opus-5-5-agent-ergonomics).
- 2026-12-15 21:04-07:00: ticked "`claim` (every command with `--as`) takes its name from `AKM_AGENT` when `--as` is left out; the flag wins; with neither, the error names both. Tests.": TestClaimTakesItsNameFromAKMAgent
- 2026-12-15 21:04-07:00: AKM_AGENT for --as built in internal/cli (api.Param exposes a parameter's spec). go test ./internal/cli passes; internal/api and internal/conformance have 20 failures that are on main too (WK10 against today's clock in fixtures dated 2026-10).
- 2026-12-15 21:06-07:00: ticked "`check` text view prints errors in full and only a count of warnings; `--warnings` prints them all. JSON output and exit codes unchanged; the Windows smoke check (`0 errors`) still matches. Tests.": TestCheckPrintsErrorsAndCountsWarnings; the golden check-broken view is unchanged
- 2026-12-15 21:06-07:00: check text view: errors in full, a count of warnings; --warnings (and --rules) prints them. JSON and exit codes unchanged; the count line still starts N errors, M warnings for scripts/windows-smoke.ps1.
- 2026-12-15 21:07-07:00: ticked "`akmctl path <id>` prints the item's repository-relative path wherever it lives (done/ included), `--abs` the absolute one; unknown id exits non-zero with a message. Tests.": TestPathPrintsWhereARecordLives
- 2026-12-15 21:07-07:00: akmctl path <id> [--abs] added as a CLI command over find (internal/cli/path.go); runAgents and runPath share openRepo.
- 2026-12-15 21:10-07:00: ticked "Usage errors teach: an enum parameter's error lists the allowed values, help lists them, a usage error prints the command's usage line, a claim refused on an empty Next prints the `section` command that fixes it, a claim of a raw item says how to make it ready, and enum values are read case-insensitively on the command line. Tests.": TestUsageErrorsTeach
- 2026-12-15 21:10-07:00: Usage errors teach (internal/cli/teach.go): enum values in help and errors, the usage line on usage errors, fix commands for claim refusals, enum values in any case. claim --next not added: ADR 261101-09yd chose the refusal over that parameter.
- 2026-12-15 21:11-07:00: ticked "`akmctl commit`: conflicts with ADRs 261029-nyv6 and 261030-tbkh (the tool never stages or commits). Not built; a proposed ADR describes it for the maintainer to decide.": ADR 261215-0e7m (proposed)
- 2026-12-15 21:11-07:00: akmctl commit not built: ADRs 261029-nyv6 and 261030-tbkh (accepted) say the tool never stages or commits. Drafted proposed ADR 261215-0e7m with the command's design for the maintainer. Filed 261215-jn0t for the 20 clock-dependent test failures on main.
- 2026-12-15 21:11-07:00: ticked "CHANGELOG Unreleased entries, glossary terms, help, skills (both copies) and README updated.": CHANGELOG, glossary, spec section 5, help, skills, README
