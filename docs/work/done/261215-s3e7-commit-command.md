---
id: "261215-s3e7"
title: "akmctl commit: stage by path and commit a step with its message, when git_commits is on"
status: done
kind: feature
decisions: [261215-0e7m]
created: 2026-12-15
updated: 2026-12-15
closed: 2026-12-15
---

# akmctl commit: stage by path and commit a step with its message, when git_commits is on

## Goal

Build `akmctl commit <id> [path...]` as ADR 261215-0e7m says. The maintainer accepted the ADR in chat on 2026-12-15 ("if you have Git on, then I think that this is totally worth doing, that we should include a commit setup") and asked for it in the same pull request as the agent ergonomics work (261215-zkc7).

Done when:

- [x] With `git_commits` off the command refuses and touches nothing; outside a git work tree it refuses.
- [x] It runs the error-level check and stops on an error, staging nothing.
- [x] It stages the item's file (and its old path after a close) and each path given, by path, and commits only those paths; other staged files stay staged.
- [x] The message is the step message the write operations print, with `-m`/`--message` for the detail and body, repeatable `--trailer` and `AKM_COMMIT_TRAILERS`; a change that is not a step needs `-m`. It prints the hash.
- [x] ADR 261215-0e7m accepted; ADRs 261029-nyv6 and 261030-tbkh carry an errata note pointing at it; the index regenerated.
- [x] Tests, CHANGELOG, help with an example, glossary, API spec, architecture, README, skills (both copies).

## Next

## Outcome

1. `akmctl commit <id> [path...]` in internal/cli/commit.go, with `-m`/`--message`, repeatable `--trailer`, `AKM_COMMIT_TRAILERS` and `--dry-run`. The step comes from `api.StepOf` (the item at HEAD against now) and the message from `api.StepMessage`, the code the write operations use. It refuses with `git_commits` off or outside a work tree, stops on a check error with nothing staged, and commits only the named paths (`git commit -F - -- <paths>`).
2. Proof: `TestCommitMakesTheStepCommit` and `TestCommitRefusals` (temporary git repositories) and `TestStepOf`. Used for this item's own claim commit and code commit.
3. ADR 261215-0e7m accepted (maintainer, in chat, 2026-12-15); errata notes in 261029-nyv6 and 261030-tbkh; index regenerated. Docs: CHANGELOG, help and example, glossary, API spec sections 5 and 7, architecture, README, AGENTS.md and its template, the akm and akm-commit skills (both copies) with a new `commit` reference; the init conformance cases and the commitson fixture follow.

Verified: gofmt, go vet (and GOOS=windows on the changed packages), go test -race ./... pass; npm run format:check and schemas pass; akmctl check 0 errors.

## Log

- 2026-12-15: filed.
- 2026-12-15 21:28-07:00: claimed (claude-opus-5-5-agent-ergonomics).
- 2026-12-15 21:32-07:00: ticked "With `git_commits` off the command refuses and touches nothing; outside a git work tree it refuses.": TestCommitMakesTheStepCommit, TestCommitRefusals, TestStepOf; docs listed in the CHANGELOG entry
- 2026-12-15 21:32-07:00: ticked "It runs the error-level check and stops on an error, staging nothing.": TestCommitMakesTheStepCommit, TestCommitRefusals, TestStepOf; docs listed in the CHANGELOG entry
- 2026-12-15 21:32-07:00: ticked "It stages the item's file (and its old path after a close) and each path given, by path, and commits only those paths; other staged files stay staged.": TestCommitMakesTheStepCommit, TestCommitRefusals, TestStepOf; docs listed in the CHANGELOG entry
- 2026-12-15 21:32-07:00: ticked "The message is the step message the write operations print, with `-m`/`--message` for the detail and body, repeatable `--trailer` and `AKM_COMMIT_TRAILERS`; a change that is not a step needs `-m`. It prints the hash.": TestCommitMakesTheStepCommit, TestCommitRefusals, TestStepOf; docs listed in the CHANGELOG entry
- 2026-12-15 21:32-07:00: ticked "ADR 261215-0e7m accepted; ADRs 261029-nyv6 and 261030-tbkh carry an errata note pointing at it; the index regenerated.": TestCommitMakesTheStepCommit, TestCommitRefusals, TestStepOf; docs listed in the CHANGELOG entry
- 2026-12-15 21:32-07:00: ticked "Tests, CHANGELOG, help with an example, glossary, API spec, architecture, README, skills (both copies).": TestCommitMakesTheStepCommit, TestCommitRefusals, TestStepOf; docs listed in the CHANGELOG entry
- 2026-12-15 21:32-07:00: Built akmctl commit (internal/cli/commit.go, api.StepOf and api.StepMessage); accepted ADR 261215-0e7m with errata notes on 261029-nyv6 and 261030-tbkh; conformance init cases list the new commit reference; the commitson fixture carries the new akm-commit skill.
