---
id: "261215-0e7m"
title: An opt-in akmctl commit stages a step's paths and commits with its message
summary: With git_commits on, akmctl commit runs check, stages named paths and commits with the step message; with it off the tool never touches git
status: accepted
date: 2026-12-15
---

# An opt-in akmctl commit stages a step's paths and commits with its message

## Context

A review of 115 agent sessions in the maintainer's vault (work item 261215-zkc7) found the commit step to be a chain an agent types by hand every time: an `akmctl` write, `akmctl check`, `git add -- <paths>`, then `git commit -F -` with the step's message and the `AKM-Item` and `Assisted-by` trailers typed out (about 400 calls carried an `AKM-Item` trailer typed by hand; 325 runs of three or more such calls). The maintainer asked for an `akmctl commit <id> [paths...]` that does the chain.

Two accepted ADRs say the tool never stages or commits: 261029-nyv6 (only the `akm-commit` skill commits) and 261030-tbkh (the tool returns a `commit` object and still never commits; an opt-in `--commit` flag that stages only the reported paths was left open for a later item). Their reasons still hold for the API and the HTTP binding: the tool cannot know which code belongs to a step, hooks, signing and a dirty tree become its error paths, and the workbench would commit on a click. The repository's `git_commits` setting already says whether commits are wanted at all, and a repository with it off must keep a tool that never touches git.

## Considered Options

- Keep the rule; agents go on typing the chain. The skill text already gives the message, so this is the status quo.
- A read-only helper that prints the `git add` and `git commit` commands with the message filled in. It saves typing but not turns: the agent still runs two more commands.
- A command of the CLI binding only, `akmctl commit <id> [paths...]`, available only when the manifest's `git_commits` is true, that runs the error-level check, stages the paths it names and commits them with the step message. Not an API operation, so the HTTP binding and the workbench never commit.
- An API operation `commit`. Rejected: the HTTP binding would commit on a click, which 261030-tbkh rules out.

## Decision

The CLI-binding command, `akmctl commit <id> [path...]`.

- It refuses, and touches nothing, unless `git_commits` is true in the manifest; the message says so and names `akmctl config git-commits on`. It refuses outside a git work tree. With `git_commits` off the tool still never stages, commits or pushes.
- It runs `check` and stops on any error, with nothing staged; warnings do not stop it.
- It stages, each by path with `git add --`, the item's current file, its old path when the file moved since the last commit (a `close`), and each path given; never `git add -A`. It then commits those paths only (`git commit -F - -- <paths>`), so files someone else staged stay staged and out of the commit.
- The step is the difference between the item as committed at `HEAD` and as it is now: a new file is `file`; a move to `done` or `dropped` is `close` or `drop`; a new `claimed_by` is `claim`; a removed one is `release`; otherwise the status change names `ready`, `start`, `block` or `unblock`, as `set` does. The message is the one the write operations return for that step (`<id>(<step>): <detail>`, `AKM-Step`, `AKM-Item`, ADR 261030-tbkh), built by the same code. `-m`/`--message` replaces the detail with its first line and puts the rest as the body above the trailers.
- A change that is not a step (a section, a field, a Log line) needs `-m` and gets the subject `<id>: <first line>` with no `AKM-` trailer, because an `AKM-Item` trailer alone marks a step commit that `commits` would fail (rule CM2).
- Extra trailers come from the environment variable `AKM_COMMIT_TRAILERS` (one per line, or separated by `;`) and then from repeatable `--trailer "Key: value"`, without repeats, in the same block after the `AKM-` trailers, so an agent sets `Assisted-by: ...` once per session.
- Git runs with the configured author, so hooks and signing run as for a commit by hand; a failing hook is the command's failure and the paths stay staged. `--dry-run` prints the message and the paths and stages nothing.
- It prints the new commit's hash and subject.

This narrows one sentence of ADRs 261029-nyv6 and 261030-tbkh, "the tool never stages or commits", for this one command when `git_commits` is on; the rest of both stands. Each carries an errata note pointing here.

## Consequences

- Agents make a step commit in one call, with trailers they set once. The `akm-commit` skill says to use it.
- The tool gains its first use of git that writes. Its errors (a hook, a signing prompt, an index lock) are reported with git's own output.
- The step is read from `HEAD`, so two steps made before one commit are described by their net change (`ready` then `claim` is a `claim`).
- The API, the HTTP binding and the workbench are unchanged and never commit.

## Confirmation

`TestCommitMakesTheStepCommit` and `TestCommitRefusals` in `internal/cli` (a temporary git repository: only the named paths are committed, a staged file of someone else stays staged, the trailer order, a close commits a rename, a non-step change needs `-m`, `git_commits` off and an error-level finding are refused), and `TestStepOf` in `internal/api`.

## Review

Drafted 2026-12-15 by an agent for work item 261215-zkc7 as `proposed`. Accepted by Alexander in chat on 2026-12-15, scoped to `git_commits` on ("if you have Git on, then I think that this is totally worth doing, that we should include a commit setup"), and built under work item 261215-s3e7 in the same pull request (#114).

## Revert

Remove `internal/cli/commit.go`, its tests, `StepOf` and `StepMessage` in `internal/api/stepcommit.go`, the help, glossary, spec, README and skill lines, and the errata notes in 261029-nyv6 and 261030-tbkh; set this ADR to `deprecated`.
