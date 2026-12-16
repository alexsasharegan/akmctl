package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

const claimsRepo = "../../testdata/api/repos/claims"

func runIn(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(append(args, "--repo", dir), &out, &errb, ".")
	return code, out.String(), errb.String()
}

// TestClaimTakesItsNameFromAKMAgent: AKM_AGENT stands in for a missing --as,
// the flag wins, and with neither the error names both (work item 261215-zkc7).
func TestClaimTakesItsNameFromAKMAgent(t *testing.T) {
	t.Setenv(AgentEnv, "env-agent")
	code, out, errs := runIn(t, claimsRepo, "claim", "261022-e5f6", "--dry-run", "--format", "json")
	if code != 0 || !strings.Contains(out, `"claimed_by":"env-agent"`) {
		t.Fatalf("from the environment: code %d, out %s, err %s", code, out, errs)
	}
	code, out, errs = runIn(t, claimsRepo, "claim", "261022-e5f6", "--as", "flag-agent", "--dry-run", "--format", "json")
	if code != 0 || !strings.Contains(out, `"claimed_by":"flag-agent"`) || strings.Contains(out, "env-agent") {
		t.Fatalf("the flag did not win: code %d, out %s, err %s", code, out, errs)
	}
	t.Setenv(AgentEnv, "  ")
	code, out, errs = runIn(t, claimsRepo, "claim", "261022-e5f6", "--dry-run")
	if code != 2 || out != "" || !strings.Contains(errs, "--as <name>") || !strings.Contains(errs, "AKM_AGENT") {
		t.Fatalf("with neither: code %d, out %q, err %q", code, out, errs)
	}
}

// TestCheckPrintsErrorsAndCountsWarnings: the text view of check hides warnings
// unless --warnings (or --rules) asks for them; errors, JSON and exit codes are
// unchanged (work item 261215-zkc7).
func TestCheckPrintsErrorsAndCountsWarnings(t *testing.T) {
	code, out, _ := runIn(t, claimsRepo, "check", "--as-of", "2026-10-28")
	if code != 0 || strings.Contains(out, "[W]") || out != "0 errors, 1 warnings (not shown; akmctl check --warnings prints them)\n" {
		t.Fatalf("quiet: code %d, out %q", code, out)
	}
	code, out, _ = runIn(t, claimsRepo, "check", "--as-of", "2026-10-28", "--warnings")
	if code != 0 || strings.Count(out, "[W]") != 1 || !strings.HasSuffix(out, "0 errors, 1 warnings\n") {
		t.Fatalf("--warnings: code %d, out %q", code, out)
	}
	code, out, _ = runIn(t, claimsRepo, "check", "--as-of", "2026-10-28", "--format", "json")
	if code != 0 || !strings.Contains(out, `"severity":"W"`) {
		t.Fatalf("json: code %d, out %q", code, out)
	}
	code, out, _ = runIn(t, "../../testdata/api/repos/broken", "check", "--as-of", "2026-10-28")
	if code != 1 || strings.Count(out, "[E]") != 3 || !strings.HasSuffix(out, "3 errors, 0 warnings\n") {
		t.Fatalf("errors: code %d, out %q", code, out)
	}
	code, _, errs := runIn(t, claimsRepo, "ls", "--warnings")
	if code != 2 || !strings.Contains(errs, "--warnings belongs to check") {
		t.Fatalf("ls --warnings: code %d, err %q", code, errs)
	}
}

// TestPathPrintsWhereARecordLives: akmctl path prints one line, the record's
// repository-relative path (or the absolute one with --abs), a closed item's path
// in done/ included; an unknown id exits 2 (work item 261215-zkc7).
func TestPathPrintsWhereARecordLives(t *testing.T) {
	code, out, errs := runIn(t, repo, "path", "261022-e5f6")
	if code != 0 || out != "docs/work/261022-e5f6-document-the-exit-codes.md\n" || errs != "" {
		t.Fatalf("open item: code %d, out %q, err %q", code, out, errs)
	}
	code, out, _ = runIn(t, repo, "path", "261010-j9k0")
	if code != 0 || out != "docs/work/done/261010-j9k0-choose-a-licence.md\n" {
		t.Fatalf("closed item: code %d, out %q", code, out)
	}
	code, out, _ = runIn(t, repo, "path", "--abs", "261010-j9k0")
	want, _ := filepath.Abs(filepath.Join(repo, "docs/work/done/261010-j9k0-choose-a-licence.md"))
	if code != 0 || out != want+"\n" {
		t.Fatalf("--abs: code %d, out %q, want %q", code, out, want)
	}
	code, out, errs = runIn(t, repo, "path", "261099-zzzz")
	if code != 2 || out != "" || !strings.Contains(errs, "not_found") {
		t.Fatalf("unknown id: code %d, out %q, err %q", code, out, errs)
	}
	code, _, errs = runIn(t, repo, "path")
	if code != 2 || !strings.Contains(errs, "usage: akmctl path <id>") {
		t.Fatalf("no id: code %d, err %q", code, errs)
	}
}

// TestUsageErrorsTeach: an enum error lists the allowed values and the usage
// line, help lists the values, enum values are read in any case, and a refused
// claim prints the commands that fix it (work item 261215-zkc7).
func TestUsageErrorsTeach(t *testing.T) {
	code, _, errs := runIn(t, repo, "new", "project", "x")
	if code != 2 || !strings.Contains(errs, "allowed values for kind: work, adr") || !strings.Contains(errs, "usage: akmctl new <work|adr> [slug] [flags]") || !strings.Contains(errs, "--kind feature|bug|chore|spike") {
		t.Fatalf("new project: code %d, err %q", code, errs)
	}
	code, _, errs = runIn(t, repo, "close", "261022-e5f6", "finished", "--dry-run")
	if code != 2 || !strings.Contains(errs, "allowed values for status: done, dropped") {
		t.Fatalf("close finished: code %d, err %q", code, errs)
	}
	code, _, errs = runIn(t, repo, "migrate", "--mode", "nope")
	if code != 2 || !strings.Contains(errs, "allowed values for --mode: report, plan, apply-safe, handoff") {
		t.Fatalf("migrate --mode: code %d, err %q", code, errs)
	}
	code, _, errs = runIn(t, repo, "set", "261022-e5f6", "--status", "ready", "--dry-run")
	if code != 2 || !strings.Contains(errs, "akmctl set <id> status=ready") || !strings.Contains(errs, "usage: akmctl set") {
		t.Fatalf("set --status: code %d, err %q", code, errs)
	}
	code, _, errs = runIn(t, repo, "show", "261022-e5f6", "extra")
	if code != 2 || !strings.Contains(errs, "usage: akmctl show [id] [flags]") {
		t.Fatalf("show extra: code %d, err %q", code, errs)
	}
	// help lists the values
	var out, errb bytes.Buffer
	Run([]string{"section", "--help"}, &out, &errb, ".")
	if !strings.Contains(out.String(), "--mode <replace|append>") {
		t.Fatalf("section help: %q", out.String())
	}
	out.Reset()
	Run([]string{"ls", "--help"}, &out, &errb, ".")
	if !strings.Contains(out.String(), "--status <a,b>  (each one of: raw, ready, active, blocked, done, dropped,") {
		t.Fatalf("ls help: %q", out.String())
	}
	// any case
	code, outs, errs := runIn(t, repo, "section", "261022-e5f6", "Next", "--mode", "Append", "--text", "more", "--dry-run")
	if code != 0 {
		t.Fatalf("--mode Append: code %d, out %q, err %q", code, outs, errs)
	}
	code, outs, errs = runIn(t, repo, "ls", "--status", "READY", "--format", "IDS")
	if code != 0 || outs != "261022-e5f6\n" {
		t.Fatalf("--status READY: code %d, out %q, err %q", code, outs, errs)
	}
	// JSON keeps the API's error alone
	code, outs, errs = runIn(t, repo, "new", "project", "x", "--format", "json")
	if code != 2 || errs != "" || !strings.Contains(outs, `"ok":false`) {
		t.Fatalf("json: code %d, out %q, err %q", code, outs, errs)
	}
	// claim refusals print the fix
	code, _, errs = runIn(t, "../../testdata/api/repos/claimsnonext", "claim", "261022-e5f6", "--as", "a", "--dry-run")
	if code != 2 || !strings.Contains(errs, `akmctl section 261022-e5f6 Next --text "<the next step>"`) {
		t.Fatalf("empty Next: code %d, err %q", code, errs)
	}
	code, _, errs = runIn(t, claimsRepo, "claim", "261026-m1n2", "--as", "a", "--dry-run")
	if code != 2 || !strings.Contains(errs, "akmctl set 261026-m1n2 status=ready") || !strings.Contains(errs, "akmctl section 261026-m1n2 Goal") {
		t.Fatalf("raw: code %d, err %q", code, errs)
	}
}
