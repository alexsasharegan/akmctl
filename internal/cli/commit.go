package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"

	"github.com/alexsasharegan/akmctl/internal/api"
	"github.com/alexsasharegan/akmctl/internal/record"
)

// TrailersEnv names the environment variable that adds trailers to every commit
// `akmctl commit` makes: one "Key: value" per line, or separated by ";".
const TrailersEnv = "AKM_COMMIT_TRAILERS"

var reTrailer = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*: \S.*$`)

const commitUsage = "usage: akmctl commit <id> [path...] [-m <message>] [--trailer \"Key: value\"]... [--dry-run]"

// runCommit is `akmctl commit <id> [path...]` (ADR 261215-0e7m): with git_commits
// on, it runs the error-level check, stages the item's file (and its old path after
// a close) and the paths given, each by path, and commits them, and only them, with
// the step message the write operations return, plus trailers. With git_commits
// off it touches nothing. It is a command of the CLI binding, not an API operation,
// so the HTTP binding never commits.
func runCommit(args []string, stdout, stderr io.Writer, cwd string) int {
	repoDir, given, dry := cwd, false, false
	var pos, flagTrailers []string
	message, hasMessage := "", false
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		value := func() (string, bool) {
			if hasVal {
				return val, true
			}
			if i+1 < len(args) {
				i++
				return args[i], true
			}
			return "", false
		}
		switch name {
		case "--dry-run":
			dry = true
		case "--repo":
			v, ok := value()
			if !ok {
				fmt.Fprintln(stderr, "akmctl commit: --repo needs a directory")
				return 2
			}
			repoDir, given = v, true
		case "-m", "--message":
			v, ok := value()
			if !ok || strings.TrimSpace(v) == "" {
				fmt.Fprintf(stderr, "akmctl commit: %s needs a message\n%s\n", name, commitUsage)
				return 2
			}
			message, hasMessage = v, true
		case "--trailer":
			v, ok := value()
			if !ok {
				fmt.Fprintf(stderr, "akmctl commit: --trailer needs \"Key: value\"\n%s\n", commitUsage)
				return 2
			}
			flagTrailers = append(flagTrailers, v)
		default:
			if strings.HasPrefix(a, "-") && a != "-" {
				fmt.Fprintf(stderr, "akmctl commit: unknown flag %q\n%s\n", a, commitUsage)
				return 2
			}
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		fmt.Fprintf(stderr, "akmctl commit: give the item's id\n%s\n", commitUsage)
		return 2
	}
	id, extra := pos[0], pos[1:]
	trailers, err := commitTrailers(os.Getenv(TrailersEnv), flagTrailers)
	if err != nil {
		fmt.Fprintln(stderr, "akmctl commit:", err)
		return 2
	}
	repo, err := openRepo("commit", repoDir, given)
	if err != nil {
		fmt.Fprintln(stderr, "akmctl commit:", err)
		return 2
	}
	if !repo.GitCommits() {
		fmt.Fprintln(stderr, "akmctl commit: git_commits is off in the manifest, so akmctl does not touch git; commit by hand, or turn it on with akmctl config git-commits on")
		return 2
	}
	if !record.InGitRepo(repo.Root) {
		fmt.Fprintf(stderr, "akmctl commit: %s is not inside a git work tree\n", repo.Root)
		return 2
	}
	info := api.Info{Name: "akmctl", Version: Version}
	found, aerr := api.Run(repo, info, "find", api.Request{"id": id})
	if aerr != nil {
		fmt.Fprintf(stderr, "akmctl commit: %s: %s\n", aerr.Code, aerr.Message)
		return 2
	}
	pv, _ := found.Get("path")
	cur := fmt.Sprint(pv)
	var after *record.Record
	for _, r := range repo.ByID(id) {
		if r.Path == cur {
			after = r
		}
	}
	if after == nil {
		fmt.Fprintf(stderr, "akmctl commit: cannot read %s\n", cur)
		return 2
	}
	// the error-level check: warnings do not stop a commit
	res, aerr := api.Run(repo, info, "check", api.Request{})
	if aerr != nil {
		fmt.Fprintf(stderr, "akmctl commit: check failed: %s: %s\n", aerr.Code, aerr.Message)
		return 2
	}
	if n, _ := res.Get("errors"); n != 0 {
		checkText(stderr, res, false)
		fmt.Fprintln(stderr, "akmctl commit: check found errors; fix them, then commit again (nothing was staged)")
		return 1
	}
	// the item as last committed, wherever it was then
	old, err := committedPaths(repo, id)
	if err != nil {
		fmt.Fprintln(stderr, "akmctl commit:", err)
		return 2
	}
	var before *record.Record
	for _, p := range old {
		if text, gerr := git(repo.Root, nil, "show", "HEAD:./"+p); gerr == nil {
			if r, rerr := record.FromText(p, after.Type, id, []byte(text)); rerr == nil {
				before = r
				break
			}
		}
	}
	step, detail := api.StepOf(before, after)
	msg, err := commitMessage(id, step, detail, message, hasMessage, trailers)
	if err != nil {
		fmt.Fprintln(stderr, "akmctl commit:", err)
		return 2
	}
	paths := []string{cur}
	for _, p := range old {
		if p != cur {
			paths = append(paths, p) // a close moved it: the old path is a removal
		}
	}
	for _, p := range extra {
		if !containsStr(paths, p) {
			paths = append(paths, p)
		}
	}
	if dry {
		fmt.Fprintln(stdout, "would commit (dry run; nothing staged):")
		for _, l := range strings.Split(strings.TrimSuffix(msg, "\n"), "\n") {
			fmt.Fprintln(stdout, "  "+l)
		}
		for _, p := range paths {
			fmt.Fprintln(stdout, "  stage:", p)
		}
		return 0
	}
	if out, err := git(repo.Root, nil, append([]string{"add", "--"}, paths...)...); err != nil {
		fmt.Fprintf(stderr, "akmctl commit: git add failed: %v\n%s", err, out)
		return 2
	}
	// only the named paths: anything else already staged stays staged and out of this commit
	if out, err := git(repo.Root, strings.NewReader(msg), append([]string{"commit", "-q", "-F", "-", "--"}, paths...)...); err != nil {
		fmt.Fprintf(stderr, "akmctl commit: git commit failed (the paths stay staged): %v\n%s", err, out)
		return 2
	}
	sha, _ := git(repo.Root, nil, "rev-parse", "HEAD")
	subject, _, _ := strings.Cut(msg, "\n")
	fmt.Fprintf(stdout, "%s %s\n", strings.TrimSpace(sha), subject)
	return 0
}

// commitTrailers reads the trailers of the environment variable (one per line or
// separated by ";") and of the flags, in that order, without repeats.
func commitTrailers(env string, flags []string) ([]string, error) {
	var out []string
	add := func(t, from string) error {
		t = strings.TrimSpace(t)
		if t == "" {
			return nil
		}
		if !reTrailer.MatchString(t) {
			return fmt.Errorf("trailer %q from %s is not \"Key: value\"", t, from)
		}
		if !containsStr(out, t) {
			out = append(out, t)
		}
		return nil
	}
	for _, t := range strings.FieldsFunc(env, func(r rune) bool { return r == '\n' || r == ';' }) {
		if err := add(t, TrailersEnv); err != nil {
			return nil, err
		}
	}
	for _, t := range flags {
		if err := add(t, "--trailer"); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// commitMessage builds the message. A step commit is the tool's step message
// (subject <id>(<step>): <detail>, then AKM-Step and AKM-Item); -m replaces the
// detail with its first line and puts the rest above the trailers. A change that
// is not a step needs -m and gets the subject <id>: <first line> and no AKM-
// trailers, since AKM-Item alone marks a step commit that commits would fail
// (rule CM2). The extra trailers follow, in the same block.
func commitMessage(id, step, detail, message string, hasMessage bool, trailers []string) (string, error) {
	first, body := "", ""
	if hasMessage {
		m := strings.TrimSpace(strings.ReplaceAll(message, "\r\n", "\n"))
		first, body, _ = strings.Cut(m, "\n")
		first, body = strings.TrimSpace(first), strings.TrimSpace(body)
	}
	var subject, akm string
	if step != "" {
		if hasMessage {
			detail = first
		}
		std := api.StepMessage(step, id, detail)
		subject, akm, _ = strings.Cut(std, "\n\n")
	} else {
		if !hasMessage {
			return "", fmt.Errorf("%s has no step to commit (its status and claim are as last committed); give the subject with -m \"...\"", id)
		}
		subject = id + ": " + first
	}
	block := akm
	if len(trailers) > 0 {
		if block != "" {
			block += "\n"
		}
		block += strings.Join(trailers, "\n")
	}
	msg := subject
	if body != "" {
		msg += "\n\n" + body
	}
	if block != "" {
		msg += "\n\n" + block
	}
	return msg + "\n", nil
}

// committedPaths lists the files at HEAD that hold the record id, in the work
// and ADR folders (with done/), by the <id>- prefix of the file name. A repository
// with no commit yet has none.
func committedPaths(repo *record.Repo, id string) ([]string, error) {
	if _, err := git(repo.Root, nil, "rev-parse", "-q", "--verify", "HEAD"); err != nil {
		return nil, nil
	}
	out, err := git(repo.Root, nil, "ls-tree", "-r", "--name-only", "HEAD", "--", repo.WorkDir(), repo.ADRDir())
	if err != nil {
		return nil, fmt.Errorf("git ls-tree failed: %v", err)
	}
	var ps []string
	for _, l := range strings.Split(out, "\n") {
		if b := path.Base(l); strings.HasPrefix(b, id+"-") && strings.HasSuffix(b, ".md") {
			ps = append(ps, l)
		}
	}
	return ps, nil
}

func git(root string, stdin io.Reader, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr, cmd.Stdin = &out, &out, stdin
	err := cmd.Run()
	return out.String(), err
}

func containsStr(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
