---
id: "261215-0e7m"
title: An opt-in akmctl commit stages a step's paths and commits with its message
summary: "Proposed: akmctl commit runs check, stages named paths and commits with the step message; narrows the never-commits rule of 261029-nyv6"
status: proposed
date: 2026-12-15
---

# An opt-in akmctl commit stages a step's paths and commits with its message

## Context

A review of 115 agent sessions in the maintainer's vault (work item 261215-zkc7) found the commit step to be a chain an agent types by hand every time: an `akmctl` write, `akmctl check`, `git add -- <paths>`, then `git commit -F -` with the step's message and the `AKM-Item` and `Assisted-by` trailers typed out (about 400 calls carried an `AKM-Item` trailer typed by hand; 325 runs of three or more such calls). The maintainer asked for an `akmctl commit <id> [paths...]` that does the chain.

Two accepted ADRs say the tool never stages or commits: 261029-nyv6 (only the `akm-commit` skill commits) and 261030-tbkh (the tool returns a `commit` object and still never commits; an opt-in `--commit` flag that stages only the reported paths was left open for a later item). Their reasons still hold for the API and the HTTP binding: the tool cannot know which code belongs to a step, hooks, signing and a dirty tree become its error paths, and the workbench would commit on a click. Work item 261215-zkc7 therefore does not build the command; this draft is for the maintainer to accept, change or reject.

## Considered Options

- Keep the rule; agents go on typing the chain. The skill text already gives the message, so this is the status quo.
- A read-only helper that prints the `git add` and `git commit` commands with the message filled in. It saves typing but not turns: the agent still runs two more commands.
- A command of the CLI binding only, `akmctl commit <id> [paths...]`, opt-in by the manifest's `git_commits: true`, that runs the error-level check, stages the item's current file and the paths given (by path, never `git add -A`), and commits with the message the last step of that item would return, plus trailers. Not an API operation, so the HTTP binding and the workbench never commit.
- An API operation `commit`. Rejected: the HTTP binding would commit on a click, which 261030-tbkh rules out.

## Decision

Proposed: the CLI-binding command.

- `akmctl commit <id> [paths...]` refuses unless `git_commits` is true and the root is a git work tree.
- It runs `check` and stops on any error (warnings do not stop it).
- It stages the item's current path (wherever it lives, as `akmctl path` finds it; after a `close`, the old path too when git still has it) and each path given, each by path with `git add --`; nothing else.
- The message is the one the tool already builds (`commitObj` in `internal/api/commit.go`) for the item's last step, found from the item's status and its Log, or a plain `<id>: <subject>` with the `AKM-Item` trailer when the change is not a step. `-m`/`--message` replaces the subject and body; the `AKM-` trailers stay.
- Extra trailers come from repeatable `--trailer "Key: value"` and from the environment variable `AKM_COMMIT_TRAILERS` (one trailer per line, or separated by `;`), placed after the `AKM-` trailers with no blank line, so an agent sets `Assisted-by: ...` once per session.
- It runs `git commit -F -` with the configured author, so hooks and signing run as for a commit by hand; a failing hook is the command's failure, and the staged paths are left staged.
- It prints the new commit's hash.

On acceptance this ADR supersedes the sentence "the tool never stages or commits" in 261029-nyv6 and 261030-tbkh for this one command of the CLI binding, and `docs/architecture.md`'s invariant changes to match.

## Consequences

- Agents make a step commit in one call, with trailers they set once. The `akm-commit` skill would say to use it where `git_commits` is on.
- The tool gains a third use of git, the first that writes to it. Its errors (a hook, a signing prompt, an index lock, a dirty index holding other staged files) become the tool's to report. A dirty index needs a rule: refuse when paths other than those named are already staged, or commit only the named paths with `git commit -- <paths>`.
- Finding "the last step" from a record needs a rule the tool does not have today; the simpler form takes the step as a flag (`--step claim`).

## Confirmation

None yet: this is a proposal. If accepted, the work item that builds it adds tests in a temporary git repository (staging only named paths, the trailer order, `git_commits: false` refused, an error-level finding refused, a failing hook reported).

## Review

Drafted 2026-12-15 by an agent for work item 261215-zkc7, at the maintainer's request for the command; not accepted.

## Revert

Delete this file and run `akmctl index`; nothing implements it.
