# find

Use it to turn an id into a file path, so you can open it or stage it by path. Read-only. `--name` does the same for a note name, the target of a wikilink such as `[[Project Notes]]`.

```
$ akmctl find 261029-atxk
docs/work/261029-atxk-add-json-output.md
```

```
$ akmctl find --name "Project Notes"
Projects/Project Notes.md
```

`akmctl path <id>` prints the same path and nothing else, or the absolute one with `--abs`, for a shell variable: `f="$(akmctl path 261029-atxk)"`. It finds a closed item in `done/` too, and a path with spaces stays whole inside the quotes. Do not glob for a record (`ls docs/work/<id>-*.md`): the item moves to `done/` when it closes. An unknown id exits 2 and prints nothing on stdout.

Files changed: none.

Errors: `invalid_request` for a malformed id, `not_found` when no file has it, `ambiguous` when several do (`details.paths`). Give an id or a name, not both. A name matches a Markdown file by its name without `.md` (case ignored, folders optional) anywhere under the repository root except hidden folders.
