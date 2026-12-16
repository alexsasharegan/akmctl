---
id: "261215-s3e7"
title: "akmctl commit: stage by path and commit a step with its message, when git_commits is on"
status: active
kind: feature
decisions: [261215-0e7m]
created: 2026-12-15
updated: 2026-12-15
claimed_by: claude-opus-5-5-agent-ergonomics
claimed_at: 2026-12-16T04:28
---

# akmctl commit: stage by path and commit a step with its message, when git_commits is on

## Goal

Build `akmctl commit <id> [path...]` as ADR 261215-0e7m says. The maintainer accepted the ADR in chat on 2026-12-15 ("if you have Git on, then I think that this is totally worth doing, that we should include a commit setup") and asked for it in the same pull request as the agent ergonomics work (261215-zkc7).

Done when:

- [ ] With `git_commits` off the command refuses and touches nothing; outside a git work tree it refuses.
- [ ] It runs the error-level check and stops on an error, staging nothing.
- [ ] It stages the item's file (and its old path after a close) and each path given, by path, and commits only those paths; other staged files stay staged.
- [ ] The message is the step message the write operations print, with `-m`/`--message` for the detail and body, repeatable `--trailer` and `AKM_COMMIT_TRAILERS`; a change that is not a step needs `-m`. It prints the hash.
- [ ] ADR 261215-0e7m accepted; ADRs 261029-nyv6 and 261030-tbkh carry an errata note pointing at it; the index regenerated.
- [ ] Tests, CHANGELOG, help with an example, glossary, API spec, architecture, README, skills (both copies).

## Next

Accept the ADR, add the errata notes, document the command.

## Log

- 2026-12-15: filed.
- 2026-12-15 21:28-07:00: claimed (claude-opus-5-5-agent-ergonomics).
