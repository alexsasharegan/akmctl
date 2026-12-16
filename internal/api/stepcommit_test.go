package api

import (
	"testing"

	"github.com/alexsasharegan/akmctl/internal/record"
)

func workRec(t *testing.T, fm string) *record.Record {
	t.Helper()
	r, err := record.FromText("docs/work/261101-m3pv-x.md", record.Work, "261101-m3pv", []byte("---\nid: 261101-m3pv\ntitle: Fix  the parser\n"+fm+"---\n\n# Fix the parser\n"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestStepOf names the step between two versions of a record as the write
// operations do (ADR 261215-0e7m).
func TestStepOf(t *testing.T) {
	ready := workRec(t, "status: ready\n")
	active := workRec(t, "status: active\n")
	claimed := workRec(t, "status: active\nclaimed_by: a\n")
	taken := workRec(t, "status: active\nclaimed_by: b\n")
	blocked := workRec(t, "status: blocked\nblocked_by: [261101-aaaa, 261101-bbbb]\n")
	cases := []struct {
		name          string
		before, after *record.Record
		step, detail  string
	}{
		{"new", nil, ready, "file", "Fix the parser"},
		{"ready", workRec(t, "status: raw\n"), ready, "ready", "ready"},
		{"claim", ready, claimed, "claim", "claimed by a"},
		{"takeover", claimed, taken, "claim", "claimed by b"},
		{"release", claimed, ready, "release", "released"},
		{"start", ready, active, "start", "started"},
		{"block", active, blocked, "block", "blocked on 261101-aaaa, 261101-bbbb"},
		{"unblock", blocked, ready, "unblock", "unblocked"},
		{"close", claimed, workRec(t, "status: done\n"), "close", "done"},
		{"drop", ready, workRec(t, "status: dropped\n"), "drop", "dropped"},
		{"edit", claimed, claimed, "", ""},
	}
	for _, c := range cases {
		if s, d := StepOf(c.before, c.after); s != c.step || d != c.detail {
			t.Errorf("%s: got %q %q, want %q %q", c.name, s, d, c.step, c.detail)
		}
	}
	if m := StepMessage("claim", "261101-m3pv", "claimed by a"); m != "261101-m3pv(claim): claimed by a\n\nAKM-Step: claim\nAKM-Item: 261101-m3pv" {
		t.Errorf("message %q", m)
	}
}
