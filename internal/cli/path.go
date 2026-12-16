package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/alexsasharegan/akmctl/internal/api"
)

// runPath is `akmctl path <id> [--abs]`: the path of one record, wherever it lives
// (a closed work item is in done/), on one line with nothing else, so a shell can
// take it whole: f="$(akmctl path <id>)". It is the find operation with plain
// output; --abs joins it to the repository root (work item 261215-zkc7).
func runPath(args []string, stdout, stderr io.Writer, cwd string) int {
	repoDir, given, abs := cwd, false, false
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--abs":
			abs = true
		case a == "--repo" && i+1 < len(args):
			i++
			repoDir, given = args[i], true
		case strings.HasPrefix(a, "--repo="):
			repoDir, given = a[len("--repo="):], true
		case strings.HasPrefix(a, "-") && a != "-":
			fmt.Fprintf(stderr, "akmctl path: unknown flag %q\nusage: akmctl path <id> [--abs] [--repo <dir>]\n", a)
			return 2
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		fmt.Fprintln(stderr, "akmctl path: give one record id\nusage: akmctl path <id> [--abs] [--repo <dir>]")
		return 2
	}
	repo, err := openRepo("path", repoDir, given)
	if err != nil {
		fmt.Fprintln(stderr, "akmctl path:", err)
		return 2
	}
	resp, aerr := api.Run(repo, api.Info{Name: "akmctl", Version: Version}, "find", api.Request{"id": pos[0]})
	if aerr != nil {
		fmt.Fprintf(stderr, "akmctl path: %s: %s\n", aerr.Code, aerr.Message)
		if aerr.Code == "not_found" {
			fmt.Fprintln(stderr, "(akmctl ls --status raw,ready,active,blocked,done,dropped lists every work item; akmctl search <words> finds one by title)")
		}
		return 2
	}
	p, _ := resp.Get("path")
	out := fmt.Sprint(p)
	if abs {
		root, ferr := filepath.Abs(repo.Root)
		if ferr != nil {
			root = repo.Root
		}
		out = filepath.Join(root, filepath.FromSlash(out))
	}
	fmt.Fprintln(stdout, out)
	return 0
}
