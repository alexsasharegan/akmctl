# check

Use it before every commit and after every record edit. Exit code 0 is clean or warnings only, 1 means errors. Read-only.

```
$ akmctl check
docs/work/261029-atxk-add-json-output.md: [E] WK6 status active requires a non-empty ## Next
1 errors, 2 warnings (not shown; akmctl check --warnings prints them)
$ akmctl check --warnings
docs/work/261029-atxk-add-json-output.md: [W] CL1 active item has no claimed_by
docs/work/261029-atxk-add-json-output.md: [E] WK6 status active requires a non-empty ## Next
1 errors, 2 warnings
```

The text view prints every error and only the number of warnings; `--warnings` prints them all, and so do `--rules` and `--format json`. Before a commit the errors are what matter; read the warnings when you change the records they name.

Each finding is `[E|W] <rule> <message>`; fix the file the line names, then run it again. Rule ids are in the AKM specification (`docs/spec`).

Files changed: none.

Errors: `unreadable` when the manifest or a record cannot be parsed in a way that stops the check.
