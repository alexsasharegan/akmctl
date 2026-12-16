package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/alexsasharegan/akmctl/internal/api"
)

// examples holds one usage line per command. A command with no entry fails
// TestEveryCommandHasHelp, so a new command cannot ship without one.
var examples = map[string]string{
	"bases":   "akmctl bases",
	"board":   "akmctl board",
	"check":   "akmctl check",
	"claim":   "akmctl claim 261101-m3pv --as claude-sonnet-5-5",
	"close":   `akmctl close 261101-m3pv done --outcome "What was done and why."`,
	"commit":  `akmctl commit 261101-m3pv internal/cli/cli.go --trailer "Assisted-by: Claude Code"`,
	"commits": "akmctl commits",
	"history": "akmctl history --range origin/main..HEAD",
	"config":  "akmctl config git-commits on --dry-run",
	"find":    "akmctl find 261101-m3pv",
	"index":   "akmctl index",
	"init":    "akmctl init --yes",
	"log":     `akmctl log 261101-m3pv "Found the flag parser in cli.go."`,
	"ls":      "akmctl ls --status ready,active --fields title",
	"migrate": "akmctl migrate --mode report",
	"path":    "akmctl path 261101-m3pv --abs",
	"preview": "akmctl preview --writes writes.json",
	"apply":   "akmctl apply --writes writes.json",
	"new":     "akmctl new work fix-the-parser --parent 261101-m3pv --kind bug",
	"release": "akmctl release 261101-m3pv",
	"remove":  "akmctl remove 261101-m3pv 2",
	"search":  "akmctl search toast duration",
	"section": `akmctl section 261101-m3pv Next --text "The next step."`,
	"set":     "akmctl set 261101-m3pv priority=2",
	"show":    "akmctl show 261101-m3pv",
	"agents":  "akmctl agents > /tmp/AGENTS.shipped.md",
	"skills":  "akmctl skills status",
	"split":   "akmctl split 261101-m3pv parse-flags write-docs --kind chore",
	"tick":    `akmctl tick 261101-m3pv 1 --evidence "go test passes"`,
	"ui":      "akmctl ui --open",
	"version": "akmctl version",
	"when":    "akmctl when 261101-m3pv",
}

// commandNames lists every command help covers: the operations and ui.
func commandNames() []string {
	names := append(api.Operations(), "ui", "agents", "split", "path", "commit")
	sort.Strings(names)
	return names
}

// commandUsage prints the flags and an example for one command.
func commandUsage(w io.Writer, op string) {
	if op == "ui" {
		fmt.Fprintf(w, "usage: akmctl ui [flags]\n\nflags:\n  --port <n>  port to listen on (default: any free port)\n  --open      open the workbench in the browser\n\nexample:\n  %s\n", examples[op])
		return
	}
	if op == "split" {
		fmt.Fprintf(w, "usage: akmctl split [id] [slug...] [flags]\n\nflags:\n  --kind <kind>      the kind of every child\n  --priority <n>     the priority of every child (default: the parent's)\n  --as-of <text>\n  --repo <dir>  --format json|table|ids\n\nFiles one raw work item per slug under <id> (each is a `new`), prints each one's commit message, then what the parent still needs: its Goal and Next, its claim and its status. It edits none of that.\n\nexample:\n  %s\n", examples[op])
		return
	}
	if op == "commit" {
		fmt.Fprintf(w, "usage: akmctl commit <id> [path...] [flags]\n\nflags:\n  -m, --message <text>      the subject (its first line) and body; for a step it replaces the detail after <id>(<step>):\n  --trailer \"Key: value\"    a trailer after the AKM- trailers (repeatable)\n  --dry-run                 print the message and the paths; stage nothing\n  --repo <dir>\n\nOnly when git_commits is on in the manifest (with it off, akmctl never touches git). Runs check and stops on an error; stages the item's file (and its old path after a close) and each path given, by path, never git add -A; commits those paths only, with the message the write operations print: <id>(<step>): <detail> and the AKM-Step and AKM-Item trailers. A change that is not a step needs -m and gets <id>: <subject>. More trailers come from $%s (one per line, or separated by ;). Prints the new commit's hash and subject.\n\nexample:\n  %s\n", TrailersEnv, examples[op])
		return
	}
	if op == "path" {
		fmt.Fprintf(w, "usage: akmctl path <id> [flags]\n\nflags:\n  --abs         print the absolute path (default: relative to the repository root)\n  --repo <dir>\n\nPrints the path of one record and nothing else, wherever it lives (a closed work item is under done/), so a shell can take it whole even when it holds spaces. An unknown id prints an error and exits 2.\n\nexample:\n  %s\n", examples[op])
		return
	}
	if op == "agents" {
		fmt.Fprintf(w, "usage: akmctl agents [--repo <dir>]\n\nPrints the AGENTS.md that init would write for this repository (records folder and wikilinks read from the manifest). Read-only: it never writes AGENTS.md; compare it with yours and keep what you judge.\n\nexample:\n  %s\n", examples[op])
		return
	}
	pos := positional[op]
	skip := map[string]bool{}
	var head strings.Builder
	for _, p := range pos {
		skip[p] = true
		if spec, ok := api.Param(op, p); ok && spec.Enum != nil {
			head.WriteString(" <" + enumText(spec.Enum, "|") + ">")
			continue
		}
		head.WriteString(" [" + p + "]")
	}
	fmt.Fprintf(w, "usage: akmctl %s%s [flags]\n", op, head.String())
	params := api.Params(op)
	var names []string
	for k := range params {
		if !skip[k] {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	fmt.Fprintf(w, "\nflags:\n")
	for _, k := range names {
		flag := "--" + strings.ReplaceAll(k, "_", "-")
		if spec, _ := api.Param(op, k); spec.Enum != nil {
			if spec.Kind == "strings" {
				fmt.Fprintf(w, "  %s <a,b>  (each one of: %s)\n", flag, enumText(spec.Enum, ", "))
			} else {
				fmt.Fprintf(w, "  %s <%s>\n", flag, enumText(spec.Enum, "|"))
			}
			continue
		}
		switch params[k] {
		case "bool":
			fmt.Fprintf(w, "  %s\n", flag)
		case "strings":
			fmt.Fprintf(w, "  %s <a,b>\n", flag)
		case "int":
			fmt.Fprintf(w, "  %s <n>\n", flag)
		case "object":
			fmt.Fprintf(w, "  %s <json>  (a JSON object, for example '{\"priority\":2}')\n", flag)
		default:
			fmt.Fprintf(w, "  %s <text>\n", flag)
		}
	}
	if op == "set" {
		fmt.Fprintf(w, "  fields are key=value arguments (or --changes with a JSON object); a list field takes commas: blocked_by=a,b (a JSON array or [a,b] is read as the same list; null empties it)\n")
	}
	if op == "check" {
		fmt.Fprintf(w, "  --warnings  print every warning; by default the text view prints the errors and only the number of warnings (--rules and --format json show all)\n")
	}
	if _, ok := params["as"]; ok {
		fmt.Fprintf(w, "  --as is read from $%s when the flag is left out; the flag wins\n", AgentEnv)
	}
	if op == "new" {
		fmt.Fprintf(w, "  --parent <id>  --kind <kind>  --priority <n>  (a work item's fields; any other field: --field key=value)\n")
	}
	fmt.Fprintf(w, "  --repo <dir>  --format json|table|ids  (every command; ids prints the id of each record a command lists, creates or changes)\n")
	fmt.Fprintf(w, "\nexample:\n  %s\n", examples[op])
}

// wantsHelp reports whether a command's own arguments ask for its help.
func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}
