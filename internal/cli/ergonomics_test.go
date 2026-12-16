package cli

import (
	"bytes"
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
