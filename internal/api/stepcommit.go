package api

import (
	"strings"

	"github.com/alexsasharegan/akmctl/internal/record"
)

// StepOf names the AKM step that takes a record from before (as last committed;
// nil when it is new) to after (as it is now), with the detail of the subject,
// the way the write operations name it in their commit object (ADR 261030-tbkh).
// It returns "", "" when the change is not a step: an edit of a section, a field
// or a Log line. `akmctl commit` uses it (ADR 261215-0e7m).
func StepOf(before, after *record.Record) (step, detail string) {
	if after == nil {
		return "", ""
	}
	if before == nil {
		return "file", strings.Join(strings.Fields(after.Str("title")), " ")
	}
	if after.Type != record.Work {
		return "", ""
	}
	bs, as := before.Status(), after.Status()
	bc, ac := before.Str("claimed_by"), after.Str("claimed_by")
	switch {
	case as == "done" && bs != "done":
		return "close", "done"
	case as == "dropped" && bs != "dropped":
		return "drop", "dropped"
	case ac != "" && ac != bc:
		return "claim", "claimed by " + ac
	case bc != "" && ac == "":
		return "release", "released"
	}
	step = statusStep(bs, as)
	switch step {
	case "":
		return "", ""
	case "block":
		return step, "blocked on " + blockersOf(after)
	}
	return step, map[string]string{"ready": "ready", "start": "started", "unblock": "unblocked"}[step]
}

// blockersOf is blockerList for a loaded record.
func blockersOf(r *record.Record) string {
	v, ok := r.Fields["blocked_by"]
	return blockerText(v, ok)
}

// StepMessage is the message of a step commit, as the commit object gives it:
// subject, blank line, the AKM-Step and AKM-Item trailers.
func StepMessage(step, id, detail string) string {
	m, _ := commitObj(step, id, detail).Get("message")
	return m.(string)
}
