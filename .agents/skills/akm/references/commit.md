# commit

Use it to commit an AKM step in one call, when the repository's `git_commits` is on. With it off the command refuses and touches nothing: commit by hand, or not at all.

```
$ export AKM_COMMIT_TRAILERS="Assisted-by: Claude Code (claude-sonnet-5-5)"
$ akmctl claim 261029-atxk
$ akmctl commit 261029-atxk
3f9c2a1e... 261029-atxk(claim): claimed by claude-sonnet-5-5-add-json
$ akmctl commit 261029-atxk internal/cli/ls.go -m "encode ls results as JSON"
```

What it does, in order:

1. Runs `check`; an error stops it, with nothing staged (warnings do not).
2. Works out the step from the item at `HEAD` against the item now: a new file is `file`, a new claim `claim`, a removed claim `release`, `done` or `dropped` is `close` or `drop`, and a status change `ready`, `start`, `block` or `unblock`.
3. Stages the item's file (its old path too, after a `close`) and each path you give, by path, and commits only those paths. Files someone else staged stay staged.
4. Writes the message the write commands print: `<id>(<step>): <detail>`, then `AKM-Step` and `AKM-Item`, then the trailers of `AKM_COMMIT_TRAILERS` (one per line, or separated by `;`) and of each `--trailer "Key: value"`.
5. Prints the new commit's hash and subject.

`-m "<text>"` replaces the detail with its first line; the rest becomes the body. A change that is not a step (a `## Next` checkpoint, a field, a Log line) needs `-m` and gets `<id>: <text>` with no `AKM-` trailer. `--dry-run` prints the message and the paths and stages nothing.

Files changed: none; it writes to git only.

Errors: exit 2 when `git_commits` is off, outside a git work tree, for an unknown id, a trailer that is not `Key: value`, a non-step change without `-m`, or a failing `git` (a hook: the paths stay staged; fix the cause and run it again). Exit 1 when `check` finds an error.
