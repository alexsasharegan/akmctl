package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexsasharegan/akmctl/internal/testutil"
)

// gitRepo copies a fixture repository into a fresh git repository with one
// commit, isolated from the user's git configuration.
func gitRepo(t *testing.T, fixture string) string {
	t.Helper()
	testutil.RequireTool(t, "git")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv(TrailersEnv, "")
	dir := filepath.Join(t.TempDir(), "repo with space")
	testutil.CopyTree(t, filepath.Join("../../testdata/api/repos", fixture), dir)
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "fixture"},
	} {
		gitOut(t, dir, args...)
	}
	return dir
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// TestCommitMakesTheStepCommit: akmctl commit stages the item and the paths
// given, commits only those with the step message and the trailers of the
// environment and the flags, and prints the hash (ADR 261215-0e7m).
func TestCommitMakesTheStepCommit(t *testing.T) {
	dir := gitRepo(t, "commitson")
	if code, _, errs := runIn(t, dir, "set", "261024-g7h8", "status=ready"); code != 0 {
		t.Fatal(errs)
	}
	os.WriteFile(filepath.Join(dir, "code.txt"), []byte("code\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "other.txt"), []byte("staged by someone else\n"), 0o644)
	gitOut(t, dir, "add", "--", "other.txt")
	t.Setenv(TrailersEnv, "Assisted-by: Env Agent; Reviewed-by: Someone")
	code, out, errs := runIn(t, dir, "commit", "261024-g7h8", "code.txt", "--trailer", "Assisted-by: Flag Agent")
	if code != 0 {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	if !strings.HasPrefix(out, head+" 261024-g7h8(unblock): unblocked") {
		t.Fatalf("output %q, HEAD %s", out, head)
	}
	msg := gitOut(t, dir, "log", "-1", "--format=%B")
	want := "261024-g7h8(unblock): unblocked\n\nAKM-Step: unblock\nAKM-Item: 261024-g7h8\nAssisted-by: Env Agent\nReviewed-by: Someone\nAssisted-by: Flag Agent\n"
	if strings.TrimSpace(msg) != strings.TrimSpace(want) {
		t.Fatalf("message:\n%s\nwant:\n%s", msg, want)
	}
	files := gitOut(t, dir, "show", "--name-only", "--format=", "HEAD")
	if files != "code.txt\ndocs/work/261024-g7h8-publish-the-first-release.md\n" {
		t.Fatalf("committed %q", files)
	}
	if st := gitOut(t, dir, "status", "--porcelain", "--untracked-files=no"); st != "A  other.txt\n" {
		t.Fatalf("the other staged file was touched: %q", st)
	}
	if c, o, _ := runIn(t, dir, "commits", "--range", "HEAD~1..HEAD"); c != 0 || !strings.Contains(o, "ok") {
		t.Fatalf("commits: %d %s", c, o)
	}

	// a close moves the file: the old path is committed as a removal
	if code, _, errs := runIn(t, dir, "close", "261024-g7h8", "dropped", "--outcome", "Not needed."); code != 0 {
		t.Fatal(errs)
	}
	rm := filepath.Join(dir, "docs/ROADMAP.md")
	rb, _ := os.ReadFile(rm)
	var keep []string
	for _, l := range strings.SplitAfter(string(rb), "\n") {
		if !strings.Contains(l, "261024-g7h8") {
			keep = append(keep, l)
		}
	}
	os.WriteFile(rm, []byte(strings.Join(keep, "")), 0o644)
	code, out, errs = runIn(t, dir, "commit", "261024-g7h8", "docs/ROADMAP.md", "-m", "no longer needed\n\nThe release moved to another item.")
	if code != 0 {
		t.Fatalf("close: code %d, out %q, err %q", code, out, errs)
	}
	msg = gitOut(t, dir, "log", "-1", "--format=%B")
	if !strings.HasPrefix(msg, "261024-g7h8(drop): no longer needed\n\nThe release moved to another item.\n\nAKM-Step: drop\nAKM-Item: 261024-g7h8\nAssisted-by: Env Agent") {
		t.Fatalf("close message %q", msg)
	}
	if st := gitOut(t, dir, "show", "--name-status", "--format=", "-M", "HEAD"); !strings.Contains(st, "\nR") || !strings.Contains(st, "\tdocs/work/done/261024-g7h8") {
		t.Fatalf("close commit %q", st)
	}

	// a change that is not a step needs -m and carries no AKM- trailer
	if code, _, errs := runIn(t, dir, "section", "261020-a2b3", "Next", "--text", "Write the decoder test."); code != 0 {
		t.Fatal(errs)
	}
	code, _, errs = runIn(t, dir, "commit", "261020-a2b3")
	if code != 2 || !strings.Contains(errs, "give the subject with -m") {
		t.Fatalf("no step, no -m: code %d, err %q", code, errs)
	}
	code, out, _ = runIn(t, dir, "commit", "261020-a2b3", "--message", "next is the decoder test", "--dry-run")
	if code != 0 || !strings.Contains(out, "261020-a2b3: next is the decoder test") || strings.Contains(out, "AKM-") {
		t.Fatalf("dry run %q", out)
	}
	if st := gitOut(t, dir, "status", "--porcelain", "--", "docs"); !strings.HasPrefix(st, " M") {
		t.Fatalf("dry run staged: %q", st)
	}
}

// TestCommitRefusals: git_commits off, an error-level finding, a bad trailer.
func TestCommitRefusals(t *testing.T) {
	off := gitRepo(t, "claims")
	code, _, errs := runIn(t, off, "commit", "261022-e5f6", "-m", "x")
	if code != 2 || !strings.Contains(errs, "git_commits is off") {
		t.Fatalf("off: code %d, err %q", code, errs)
	}
	if n := strings.Count(gitOut(t, off, "log", "--format=%h"), "\n"); n != 1 {
		t.Fatalf("off: %d commits", n)
	}

	dir := gitRepo(t, "commitson")
	code, _, errs = runIn(t, dir, "commit", "261020-a2b3", "--trailer", "not a trailer")
	if code != 2 || !strings.Contains(errs, "is not \"Key: value\"") {
		t.Fatalf("trailer: code %d, err %q", code, errs)
	}
	p := filepath.Join(dir, "docs/work/261020-a2b3-add-json-output-to-ls.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "priority: 2", "kind: project", 1)), 0o644)
	code, _, errs = runIn(t, dir, "commit", "261020-a2b3", "-m", "x")
	if code != 1 || !strings.Contains(errs, "WK11") || !strings.Contains(errs, "nothing was staged") {
		t.Fatalf("check error: code %d, err %q", code, errs)
	}
	if st := gitOut(t, dir, "status", "--porcelain", "--untracked-files=no"); !strings.HasPrefix(st, " M") {
		t.Fatalf("staged after a refusal: %q", st)
	}
}
