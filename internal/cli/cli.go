// Package cli is the command-line binding of the API: flags in, JSON or text out.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/alexsasharegan/akmctl/internal/api"
	"github.com/alexsasharegan/akmctl/internal/record"
)

// Version of the tool. Releases set it at link time:
// -ldflags "-X github.com/alexsasharegan/akmctl/internal/cli.Version=0.1.0".
var Version = "0.0.0-dev"

// AgentEnv names the environment variable that gives --as its value when the
// flag is left out (claim). The flag wins.
const AgentEnv = "AKM_AGENT"

// positional names the parameter that takes the positional arguments.
var positional = map[string][]string{"search": {"text"}, "show": {"id"}, "find": {"id"}, "when": {"id"}, "new": {"kind", "slug"}, "close": {"id", "status"}, "claim": {"id"}, "release": {"id"}, "init": {"dir"}, "set": {"id"}, "section": {"id", "name"}, "tick": {"id", "item"}, "remove": {"id", "item"}, "log": {"id", "text"}, "skills": {"mode"}}

// Run executes one command line and returns the exit code.
func Run(args []string, stdout, stderr io.Writer, cwd string) int {
	if len(args) == 2 && args[0] == "help" {
		if _, ok := examples[args[1]]; !ok {
			fmt.Fprintf(stderr, "akmctl: unknown command %q (try: akmctl help)\n", args[1])
			return 2
		}
		commandUsage(stdout, args[1])
		return 0
	}
	if len(args) > 1 && wantsHelp(args[1:]) {
		if _, ok := examples[args[0]]; ok {
			commandUsage(stdout, args[0])
			return 0
		}
	}
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		usage(stderr)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	op := args[0]
	if op == "--version" {
		op = "version"
	}
	if op == "ui" {
		return runUI(args[1:], stderr, cwd)
	}
	if op == "agents" {
		return runAgents(args[1:], stdout, stderr, cwd)
	}
	if op == "split" {
		return runSplit(args[1:], stdout, stderr, cwd)
	}
	if op == "path" {
		return runPath(args[1:], stdout, stderr, cwd)
	}
	if op == "commit" {
		return runCommit(args[1:], stdout, stderr, cwd)
	}
	known := api.Params(op)
	if known == nil || !isOp(op) {
		fmt.Fprintf(stderr, "akmctl: unknown command %q (try: akmctl help)\n", op)
		return 2
	}
	format, repoDir, outFile := "table", cwd, ""
	req := api.Request{}
	var pos []string
	yes, noInput := false, false
	showWarnings := false // check: print every warning, not only their count
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		if !strings.HasPrefix(a, "--") || a == "--" {
			pos = append(pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(a[2:], "=")
		value := func() (string, bool) {
			if hasVal {
				return val, true
			}
			if i+1 < len(rest) {
				i++
				return rest[i], true
			}
			return "", false
		}
		switch name {
		case "field":
			v, _ := value()
			k, raw, ok := strings.Cut(v, "=")
			if !ok || k == "" {
				fmt.Fprintln(stderr, "akmctl: --field needs key=value")
				return 2
			}
			m, _ := req["fields"].(map[string]any)
			if m == nil {
				m = map[string]any{}
			}
			m[k] = parseFieldValue(k, raw)
			req["fields"] = m
			continue
		case "parent", "kind", "priority":
			if op != "new" && op != "split" {
				break // not a flag of this command: the generic code below reports it
			}
			v, ok := value()
			if !ok {
				fmt.Fprintf(stderr, "akmctl: --%s needs a value\n", name)
				return 2
			}
			m, _ := req["fields"].(map[string]any)
			if m == nil {
				m = map[string]any{}
			}
			m[name] = parseFieldValue(name, v)
			req["fields"] = m
			continue
		case "undo":
			if op != "tick" {
				fmt.Fprintf(stderr, "akmctl: --undo does not belong to %s\n", op)
				return 2
			}
			req["done"] = false
			continue
		case "warnings":
			if op != "check" {
				fmt.Fprintf(stderr, "akmctl: --warnings belongs to check\n")
				return 2
			}
			showWarnings = true
			continue
		case "out":
			v, _ := value()
			outFile = v
			continue
		case "yes", "no-input":
			if op != "init" && !((op == "config" || op == "skills") && name == "yes") {
				fmt.Fprintf(stderr, "akmctl: --%s does not belong to %s\n", name, op)
				return 2
			}
			if name == "yes" {
				yes = true
			} else {
				noInput = true
			}
			continue
		case "migration":
			v, ok := value()
			if !ok || op != "migrate" {
				fmt.Fprintln(stderr, "akmctl: --migration <file> belongs to migrate")
				return 2
			}
			ms, err := readMigrationFile(v)
			if err != nil {
				fmt.Fprintln(stderr, "akmctl:", err)
				return 2
			}
			prev, _ := req["migrations"].([]any)
			req["migrations"] = append(prev, ms...)
			continue
		case "writes":
			v, ok := value()
			if !ok || (op != "preview" && op != "apply") {
				fmt.Fprintln(stderr, "akmctl: --writes <file> belongs to preview and apply")
				return 2
			}
			ws, err := readWritesFile(v)
			if err != nil {
				fmt.Fprintln(stderr, "akmctl:", err)
				return 2
			}
			req["writes"] = ws
			continue
		case "format":
			v, ok := value()
			v = strings.ToLower(v)
			if !ok || (v != "json" && v != "table" && v != "ids") {
				fmt.Fprintln(stderr, "akmctl: --format needs json, table or ids")
				return 2
			}
			format = v
			continue
		case "repo":
			v, ok := value()
			if !ok {
				fmt.Fprintln(stderr, "akmctl: --repo needs a directory")
				return 2
			}
			repoDir = v
			continue
		case "api-version":
			if v, ok := value(); !ok || !strings.HasPrefix(api.Version, v) {
				fmt.Fprintf(stderr, "akmctl: API version %q not supported (this tool speaks %s)\n", v, api.Version)
				return 2
			}
			continue
		}
		neg := false
		pname := strings.ReplaceAll(name, "-", "_")
		kind, ok := known[pname]
		if !ok && strings.HasPrefix(name, "no-") {
			pname, neg = strings.ReplaceAll(name[3:], "-", "_"), true
			kind, ok = known[pname]
		}
		if !ok {
			// pass it on: the API rejects it as an unknown parameter, in the JSON form
			req[strings.ReplaceAll(name, "-", "_")] = true
			continue
		}
		switch kind {
		case "bool":
			b := !neg
			if hasVal {
				b = val == "true" || val == "1"
			}
			req[pname] = b
		case "int":
			v, ok := value()
			n, err := strconv.Atoi(v)
			if !ok || err != nil {
				req[pname] = v // the API reports the wrong type
			} else {
				req[pname] = n
			}
		case "object":
			v, _ := value()
			var obj map[string]any
			if err := json.Unmarshal([]byte(v), &obj); err != nil || obj == nil {
				fmt.Fprintf(stderr, "akmctl: --%s needs a JSON object such as '{\"priority\":2}' (or use key=value arguments, --field key=value)\n", name)
				return 2
			}
			m, _ := req[pname].(map[string]any)
			if m == nil {
				m = map[string]any{}
			}
			for k, x := range obj {
				m[k] = x
			}
			req[pname] = m
		case "strings":
			v, _ := value()
			prev, _ := req[pname].([]string)
			req[pname] = append(prev, splitList(v)...)
		default:
			v, _ := value()
			if pname == "mode" {
				v = strings.ReplaceAll(v, "-", "_") // apply-safe on the command line
			}
			if pname == "text" && v == "-" {
				b, _ := io.ReadAll(os.Stdin) // --text - reads standard input
				v = string(b)
			}
			req[pname] = v
		}
	}
	names := positional[op]
	switch {
	case op == "config", op == "skills":
		// positional words are read by runConfig and runSkills
	case op == "search":
		if len(pos) > 0 {
			req["text"] = strings.Join(pos, " ")
		}
	case op == "set":
		if len(pos) > 0 {
			req["id"] = pos[0]
			changes := map[string]any{}
			for _, kv := range pos[1:] {
				k, raw, ok := strings.Cut(kv, "=")
				if !ok || k == "" {
					fmt.Fprintf(stderr, "akmctl set: %q is not key=value; set takes fields as key=value arguments, not flags: akmctl set <id> status=ready priority=2\n%s", kv, usageHint(op))
					return 2
				}
				changes[k] = parseFieldValue(k, raw)
			}
			if m, _ := req["changes"].(map[string]any); m != nil {
				for k, x := range changes {
					m[k] = x
				}
			} else if len(changes) > 0 {
				req["changes"] = changes
			}
		}
	case op == "log":
		if len(pos) > 0 {
			req["id"] = pos[0]
		}
		if len(pos) > 1 {
			req["text"] = strings.Join(pos[1:], " ")
		}
		if len(pos) > 2 {
			// the shell split the message: an unquoted ; & | or > ends it early, and
			// the rest ran as another command. The line is still written, as before.
			fmt.Fprintf(stderr, "akmctl log: joined %d words into one Log line: %q; quote the whole message as one argument (an unquoted ; & | > cuts it short)\n", len(pos)-1, req["text"])
		}
	case op == "tick" || op == "remove":
		if len(pos) > 2 {
			fmt.Fprintf(stderr, "akmctl %s: unexpected argument %q\n%s", op, pos[2], usageHint(op))
			return 2
		}
		for i, v := range pos {
			req[names[i]] = v
		}
		if v, ok := req["item"].(string); ok {
			if n, err := strconv.Atoi(v); err == nil {
				req["item"] = n // else the API reports the wrong type
			}
		}
	default:
		if len(pos) > len(names) {
			fmt.Fprintf(stderr, "akmctl %s: unexpected argument %q\n%s", op, pos[len(names)], usageHint(op))
			return 2
		}
		for i, v := range pos {
			req[names[i]] = v
		}
	}
	foldEnums(op, req)
	if _, takesAs := known["as"]; takesAs {
		if _, given := req["as"]; !given {
			if v := strings.TrimSpace(os.Getenv(AgentEnv)); v != "" {
				req["as"] = v
			} else if spec, _ := api.Param(op, "as"); spec.Required {
				fmt.Fprintf(stderr, "akmctl %s: no claim name: pass --as <name> or set %s (a name unique to this session, for example claude-sonnet-5-5-fix-parser)\n%s", op, AgentEnv, usageHint(op))
				return 2
			}
		}
	}
	info := api.Info{Name: "akmctl", Version: Version}
	if op == "init" {
		// there is no repository yet: the base is the working directory (or
		// --repo), and a dir that is absolute or climbs out of it becomes the base
		base := repoDir
		if d, ok := req["dir"].(string); ok && !relativeDir(d) {
			base = d
			if !filepath.IsAbs(d) {
				base = filepath.Join(repoDir, d)
			}
			base, _ = filepath.Abs(base)
			delete(req, "dir")
		} else if ok {
			req["dir"] = filepath.ToSlash(filepath.Clean(d))
		}
		if !initQuestions(req, base, yes, noInput, stdout, stderr) {
			return 2
		}
		resp, aerr := api.Run(&record.Repo{Root: base}, info, op, req)
		print(stdout, stderr, format, op, resp, aerr == nil)
		if aerr != nil {
			return 2
		}
		return 0
	}
	root, err := record.FindRoot(repoDir)
	if err == nil {
		if flagGiven(args, "--repo") {
			root, err = repoDir, nil
			if e := insideRepository(op, repoDir); e != nil {
				err = e
			}
		}
	}
	var repo *record.Repo
	if err == nil {
		repo, err = record.Load(root)
	}
	if err != nil {
		if op == "version" {
			repo, err = &record.Repo{}, nil
		} else {
			resp := api.Failure(op, req, &api.Error{Code: "unreadable", Message: err.Error()})
			print(stdout, stderr, format, op, resp, false)
			return 2
		}
	}
	if op == "skills" {
		return runSkills(repo, info, pos, req, yes, format, stdout, stderr)
	}
	if op == "config" {
		return runConfig(repo, info, pos, req, yes, format, stdout, stderr)
	}
	resp, aerr := api.Run(repo, info, op, req)
	if h, ok := resp.Get("handoff"); ok && outFile != "" {
		if err := os.WriteFile(outFile, []byte(fmt.Sprint(h)), 0o644); err != nil {
			fmt.Fprintln(stderr, "akmctl:", err)
			return 2
		}
		fmt.Fprintln(stderr, "akmctl: handoff written to", outFile)
	}
	if op == "check" && format == "table" && aerr == nil {
		// --rules asks for named rules: show what they find, warnings too
		checkText(stdout, resp, showWarnings || req["rules"] != nil)
	} else {
		print(stdout, stderr, format, op, resp, aerr == nil)
	}
	if aerr != nil {
		if format != "json" {
			teach(stderr, op, req, aerr)
		}
		return 2
	}
	if clean, ok := resp.Get("clean"); ok && clean == false {
		return 1
	}
	return 0
}

// readMigrationFile reads a migration file: one migration object, or a list of
// them. The API checks the content.
func readMigrationFile(p string) ([]any, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("%s: not JSON: %v", p, err)
	}
	switch x := v.(type) {
	case map[string]any:
		return []any{x}, nil
	case []any:
		return x, nil
	}
	return nil, fmt.Errorf("%s: a migration file holds an object or a list of objects", p)
}

// readWritesFile reads the writes of a preview or an apply: a JSON list of objects, each
// {"op": ..., ...parameters of that operation}.
func readWritesFile(p string) ([]any, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("%s: not JSON: %v", p, err)
	}
	l, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s: a writes file holds a list of objects", p)
	}
	return l, nil
}

// relativeDir reports whether d stays inside the directory it is relative to.
func relativeDir(d string) bool {
	c := filepath.ToSlash(filepath.Clean(d))
	return !filepath.IsAbs(d) && c != ".." && !strings.HasPrefix(c, "../") && !strings.Contains(d, ":")
}

func flagGiven(args []string, name string) bool {
	for _, a := range args {
		if a == name || strings.HasPrefix(a, name+"=") {
			return true
		}
	}
	return false
}

func isOp(op string) bool {
	for _, o := range api.Operations() {
		if o == op {
			return true
		}
	}
	return false
}

func splitList(v string) []string {
	var out []string
	for _, x := range strings.Split(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func print(stdout, stderr io.Writer, format, op string, resp api.Obj, ok bool) {
	if format == "json" {
		b, err := api.Marshal(resp)
		if err != nil {
			fmt.Fprintln(stderr, "akmctl:", err)
			return
		}
		fmt.Fprintf(stdout, "%s\n", b)
		return
	}
	if !ok {
		e, _ := resp.Get("error")
		eo := e.(api.Obj)
		code, _ := eo.Get("code")
		msg, _ := eo.Get("message")
		fmt.Fprintf(stderr, "akmctl: %v: %v\n", code, msg)
		if d, ok := eo.Get("details"); ok {
			sequenceFailure(stderr, op, d)
		}
		return
	}
	if format == "ids" {
		for _, r := range recordsOf(resp) {
			id, _ := r.Get("id")
			fmt.Fprintln(stdout, id)
		}
		return
	}
	text(stdout, op, resp)
}

// sequenceFailure says which write of a preview or an apply failed and, for an
// apply, what became of the writes before it.
func sequenceFailure(stderr io.Writer, op string, details any) {
	d, ok := details.(api.Obj)
	if !ok {
		return
	}
	n, ok := d.Get("write")
	if !ok {
		return
	}
	i, _ := n.(int)
	if op != "apply" {
		fmt.Fprintf(stderr, "write %d failed\n", i+1)
		return
	}
	if rb, _ := d.Get("rolled_back"); rb == true {
		fmt.Fprintf(stderr, "write %d failed; the writes before it were undone and the repository is as it was\n", i+1)
		return
	}
	fmt.Fprintf(stderr, "write %d failed, and these files could not be put back (run git status, then restore them with git):\n", i+1)
	if fs, ok := d.Get("rollback_errors"); ok {
		for _, f := range fs.([]api.Obj) {
			p, _ := f.Get("path")
			e, _ := f.Get("error")
			fmt.Fprintf(stderr, "  %v: %v\n", p, e)
		}
	}
}

func recordsOf(resp api.Obj) []api.Obj {
	// A write returns the one record it created or changed as "record".
	if v, ok := resp.Get("record"); ok {
		if r, ok := v.(api.Obj); ok {
			return []api.Obj{r}
		}
	}
	if v, ok := resp.Get("records"); ok {
		if rs, ok := v.([]api.Obj); ok {
			return rs
		}
	}
	if v, ok := resp.Get("columns"); ok {
		var out []api.Obj
		for _, c := range v.([]api.Obj) {
			cv, _ := c.Get("records")
			out = append(out, cv.([]api.Obj)...)
		}
		return out
	}
	return nil
}

func field(r api.Obj, k string) string {
	f, _ := r.Get("fields")
	if fo, ok := f.(api.Obj); ok {
		if v, ok := fo.Get(k); ok && v != nil {
			return fmt.Sprint(v)
		}
	}
	return ""
}

func row(w io.Writer, r api.Obj) {
	id, _ := r.Get("id")
	date, _ := r.Get("id_date")
	status := field(r, "status")
	title := field(r, "title")
	if d, ok := r.Get("depth"); ok {
		title = strings.Repeat("  ", d.(int)) + title
	}
	if ro, ok := r.Get("progress"); ok {
		title += "  " + progressText(ro.(api.Obj))
	}
	fmt.Fprintf(w, "%v\t%v\t%s\t%s\n", id, date, status, title)
}

// progressText is the counts of a parent on one line: "2/4 done, 1 dropped".
func progressText(ro api.Obj) string {
	n := func(k string) int { v, _ := ro.Get(k); i, _ := v.(int); return i }
	out := fmt.Sprintf("(%d/%d done", n("children_done"), n("children_total"))
	if x := n("children_dropped"); x > 0 {
		out += fmt.Sprintf(", %d dropped", x)
	}
	if n("descendants_total") != n("children_total") {
		out += fmt.Sprintf("; all levels %d/%d", n("descendants_done"), n("descendants_total"))
		if x := n("descendants_dropped"); x > 0 {
			out += fmt.Sprintf(", %d dropped", x)
		}
	}
	return out + ")"
}

func text(w io.Writer, op string, resp api.Obj) {
	switch op {
	case "ls", "search":
		for _, r := range recordsOf(resp) {
			row(w, r)
		}
		total, _ := resp.Get("total")
		count, _ := resp.Get("count")
		if total != count {
			fmt.Fprintf(w, "(%v of %v)\n", count, total)
		}
	case "board":
		v, _ := resp.Get("columns")
		for _, c := range v.([]api.Obj) {
			st, _ := c.Get("status")
			n, _ := c.Get("count")
			fmt.Fprintf(w, "== %v (%v)\n", st, n)
			rs, _ := c.Get("records")
			for _, r := range rs.([]api.Obj) {
				row(w, r)
			}
		}
	case "show":
		v, _ := resp.Get("record")
		r := v.(api.Obj)
		f, _ := r.Get("fields")
		for _, kv := range f.(api.Obj) {
			if kv.V != nil {
				fmt.Fprintf(w, "%s: %v\n", kv.K, kv.V)
			}
		}
		if ro, ok := r.Get("progress"); ok {
			fmt.Fprintf(w, "children: %s\n", progressText(ro.(api.Obj)))
		}
		if b, ok := resp.Get("body"); ok {
			fmt.Fprintf(w, "\n%s", b)
		}
		if s, ok := resp.Get("section"); ok {
			t, _ := s.(api.Obj).Get("text")
			fmt.Fprintf(w, "\n%v\n", t)
		}
	case "apply":
		ws, _ := resp.Get("writes")
		for n, x := range ws.([]api.Obj) {
			inner, _ := x.Get("operation")
			fmt.Fprintf(w, "write %d: %v\n", n+1, inner)
			text(w, fmt.Sprint(inner), x)
		}
	case "preview":
		ws, _ := resp.Get("writes")
		for n, x := range ws.([]api.Obj) {
			op, _ := x.Get("operation")
			fmt.Fprintf(w, "write %d: %v\n", n+1, op)
			if note, ok := x.Get("note"); ok {
				fmt.Fprintln(w, note)
			}
			if d, ok := x.Get("diff"); ok {
				writeDiff(w, d.(api.Obj))
			}
		}
	case "migrate":
		st, _ := resp.Get("state")
		from, _ := resp.Get("from")
		to, _ := resp.Get("to")
		fmt.Fprintf(w, "layout %v -> %v: %v\n", from, to, st)
		ss, _ := resp.Get("steps")
		for _, x := range ss.([]api.Obj) {
			id, _ := x.Get("id")
			cl, _ := x.Get("class")
			status, _ := x.Get("status")
			files, _ := x.Get("files")
			fmt.Fprintf(w, "  %v [%v] %v %v\n", id, cl, status, files)
		}
		if h, ok := resp.Get("handoff"); ok {
			fmt.Fprintf(w, "\n%v", h)
		}
	case "history":
		if av, _ := resp.Get("available"); av == false {
			why, _ := resp.Get("reason")
			fmt.Fprintf(w, "no history: %v\n", map[string]string{"not_git": "the repository is not a git work tree", "git_commits_off": "git_commits is off in the manifest (akmctl config git-commits on)"}[fmt.Sprint(why)])
			break
		}
		ms, _ := resp.Get("moves")
		for _, m := range ms.([]api.Obj) {
			t, _ := m.Get("time")
			id, _ := m.Get("item")
			step, _ := m.Get("step")
			from, _ := m.Get("from")
			to, _ := m.Get("to")
			who, _ := m.Get("author")
			if tr, _ := m.Get("trailers"); tr != nil {
				for _, x := range tr.([]string) {
					if v, ok := strings.CutPrefix(x, "Assisted-by: "); ok {
						who = who.(string) + " + " + v
					}
				}
			}
			fmt.Fprintf(w, "%v\t%v\t%v\t%v to %v\t%v\n", t, id, step, from, to, who)
		}
		if tr, _ := resp.Get("truncated"); tr == true {
			fmt.Fprintln(w, "older moves were left out; raise --limit or narrow --range")
		}
	case "commits":
		cs, _ := resp.Get("commits")
		for _, c := range cs.([]api.Obj) {
			sha, _ := c.Get("sha")
			sub, _ := c.Get("subject")
			ok, _ := c.Get("ok")
			mark := "ok"
			if ok == false {
				mark = "FAIL"
			}
			fmt.Fprintf(w, "%.8v\t%s\t%v\n", sha, mark, sub)
			ps, _ := c.Get("problems")
			for _, p := range ps.([]api.Obj) {
				rule, _ := p.Get("rule")
				msg, _ := p.Get("message")
				fmt.Fprintf(w, "\t[%v] %v\n", rule, msg)
			}
		}
		ck, _ := resp.Get("checked")
		sk, _ := resp.Get("skipped")
		fmt.Fprintf(w, "%v AKM step commits checked, %v other commits skipped\n", ck, sk)
	case "check":
		checkText(w, resp, true)
	case "init":
		dir, _ := resp.Get("dir")
		wr, _ := resp.Get("written")
		sk, _ := resp.Get("skipped")
		docs, _ := resp.Get("docs_dir")
		fmt.Fprintf(w, "initialised %v (records in %v/)\n", dir, docs)
		for _, p := range wr.([]string) {
			fmt.Fprintln(w, "  wrote   ", p)
		}
		for _, p := range sk.([]string) {
			fmt.Fprintln(w, "  skipped ", p, "(exists)")
		}
		switch g, _ := resp.Get("git"); g {
		case "initialised":
			fmt.Fprintln(w, "  git init done")
		case "failed":
			ge, _ := resp.Get("git_error")
			fmt.Fprintln(w, "  git init failed:", ge)
		}
		if f, _ := resp.Get("git_commits_forced_off"); f == true {
			fmt.Fprintln(w, "not a git repository: git commits stay off (run git init, then: akmctl config git-commits on)")
		}
	case "config":
		configText(w, resp)
	case "skills":
		skillsText(w, resp)
	case "index":
		p, _ := resp.Get("path")
		ch, _ := resp.Get("changed")
		wr, _ := resp.Get("written")
		fmt.Fprintf(w, "%v: changed=%v written=%v\n", p, ch, wr)
	case "bases":
		if c, ok := resp.Get("content"); ok {
			fmt.Fprint(w, c)
			break
		}
		p, _ := resp.Get("path")
		wr, _ := resp.Get("written")
		fmt.Fprintf(w, "%v: written=%v\n", p, wr)
		if vf, _ := resp.Get("vault_found"); vf != true {
			fmt.Fprintln(w, "no .obsidian folder found above this repository: the folder filters are relative to the repository root")
		}
	case "new", "set", "section", "tick", "remove", "log", "close", "claim", "release":
		v, _ := resp.Get("record")
		r := v.(api.Obj)
		row(w, r)
		if d, ok := resp.Get("diff"); ok {
			writeDiff(w, d.(api.Obj))
		}
		if p, ok := resp.Get("path"); ok {
			fmt.Fprintln(w, p)
		}
		if sv, ok := resp.Get("similar"); ok {
			fmt.Fprintln(w, "similar open items (add to one instead of filing, if it fits):")
			for _, o := range sv.([]api.Obj) {
				id, _ := o.Get("id")
				st, _ := o.Get("status")
				ti, _ := o.Get("title")
				fmt.Fprintf(w, "  %v\t%v\t%v\n", id, st, ti)
			}
		}
		if p, ok := resp.Get("moved_to"); ok {
			fmt.Fprintln(w, "moved to", p)
		}
		if lv, ok := resp.Get("links_rewritten"); ok {
			fmt.Fprintln(w, "rewrote Markdown links the move would break:")
			for _, o := range lv.([]api.Obj) {
				p, _ := o.Get("path")
				n, _ := o.Get("count")
				fmt.Fprintf(w, "  %v\t%v\n", p, n)
			}
		}
		if ev, ok := resp.Get("link_errors"); ok {
			fmt.Fprintln(w, "could not rewrite the links in these files (fix by hand; check shows what is broken):")
			for _, o := range ev.([]api.Obj) {
				p, _ := o.Get("path")
				e, _ := o.Get("error")
				fmt.Fprintf(w, "  %v\t%v\n", p, e)
			}
		}
		if cm, ok := resp.Get("commit"); ok {
			msg, _ := cm.(api.Obj).Get("message")
			ps, _ := cm.(api.Obj).Get("paths")
			fmt.Fprintln(w, "commit message (use as given, whole, with git commit -F -; stage these paths and the code):")
			for _, l := range strings.Split(msg.(string), "\n") {
				fmt.Fprintln(w, "  "+l)
			}
			for _, p := range ps.([]any) {
				fmt.Fprintln(w, "  stage:", p)
			}
		}
		if pv, ok := resp.Get("parent"); ok {
			os, _ := resp.Get("open_siblings")
			left := os.([]string)
			if c, has := resp.Get("parent_closable"); has && c == true {
				fmt.Fprintf(w, "parent %v: no open children left; it can be closed now\n", pv)
			} else if len(left) > 0 {
				fmt.Fprintf(w, "parent %v: %d open: %s\n", pv, len(left), strings.Join(left, ", "))
			} else {
				fmt.Fprintf(w, "parent %v\n", pv)
			}
		}
		if dv, ok := resp.Get("dependents"); ok {
			fmt.Fprintln(w, "open items that were waiting on this one (unblock or re-point each):")
			for _, o := range dv.([]api.Obj) {
				id, _ := o.Get("id")
				st, _ := o.Get("status")
				ti, _ := o.Get("title")
				fmt.Fprintf(w, "  %v\t%v\t%v\n", id, st, ti)
			}
		}
		if c, ok := resp.Get("changed"); ok {
			fmt.Fprintln(w, "changed:", c)
		}
	case "find":
		p, _ := resp.Get("path")
		fmt.Fprintln(w, p)
	case "when":
		d, _ := resp.Get("date")
		wd, _ := resp.Get("weekday")
		age, _ := resp.Get("age_days")
		fmt.Fprintf(w, "%v %v, %v days ago\n", d, wd, age)
	case "version":
		t, _ := resp.Get("tool")
		n, _ := t.(api.Obj).Get("name")
		v, _ := t.(api.Obj).Get("version")
		fmt.Fprintf(w, "%v %v (API %v)\n", n, v, api.Version)
	}
}

// checkText prints the findings of check and the count line. With all false it
// prints the errors and only the number of warnings: a clean repository can hold
// many standing warnings, and an agent that checks before each commit needs the
// errors (work item 261215-zkc7). The count line always starts "N errors, M warnings".
func checkText(w io.Writer, resp api.Obj, all bool) {
	fs, _ := resp.Get("findings")
	hidden := 0
	for _, f := range fs.([]api.Obj) {
		file, _ := f.Get("file")
		line, _ := f.Get("line")
		rule, _ := f.Get("rule")
		sev, _ := f.Get("severity")
		msg, _ := f.Get("message")
		if sev != "E" && !all {
			hidden++
			continue
		}
		loc := ""
		if file != nil {
			loc = fmt.Sprint(file)
			if line != nil {
				loc += fmt.Sprintf(":%v", line)
			}
			loc += ": "
		}
		fmt.Fprintf(w, "%s[%v] %v %v\n", loc, sev, rule, msg)
	}
	e, _ := resp.Get("errors")
	wn, _ := resp.Get("warnings")
	if hidden > 0 {
		fmt.Fprintf(w, "%v errors, %v warnings (not shown; akmctl check --warnings prints them)\n", e, wn)
		return
	}
	fmt.Fprintf(w, "%v errors, %v warnings\n", e, wn)
}

// writeDiff prints the diff of a dry run in unified form.
func writeDiff(w io.Writer, d api.Obj) {
	p, _ := d.Get("path")
	np, _ := d.Get("new_path")
	fmt.Fprintf(w, "--- %v\n+++ %v\n", p, np)
	hs, _ := d.Get("hunks")
	for _, h := range hs.([]api.Obj) {
		hd, _ := h.Get("header")
		fmt.Fprintln(w, hd)
		ls, _ := h.Get("lines")
		for _, l := range ls.([]api.Obj) {
			op, _ := l.Get("op")
			t, _ := l.Get("text")
			mark := map[any]string{"ctx": " ", "add": "+", "rem": "-"}[op]
			fmt.Fprintf(w, "%s%v\n", mark, t)
		}
	}
}

func usage(w io.Writer) {
	ops := append(api.Operations(), "ui", "split", "path", "commit")
	sort.Strings(ops)
	fmt.Fprintf(w, "usage: akmctl <command> [flags]\n\ncommands: %s\n\nglobal flags: --repo <dir> (the root as given: it must hold the manifest; leave it out to find the root from the working directory)  --format json|table|ids\nmigrate flags: --mode report|plan|apply-safe|handoff  --target <version>  --acknowledge-backup  --migration <file>  --out <file>\ninit: akmctl init [dir] [--docs-dir <name>] [--wikilinks|--no-wikilinks] [--git-commits|--no-git-commits] [--git-init|--no-git-init] [--yes|--no-input]  (writes missing files, never overwrites; asks on a terminal)\nconfig: akmctl config  |  akmctl config git-commits on|off [--yes] [--dry-run]\nskills: akmctl skills [status|install|update] [--yes] [--dry-run]  (install adds missing skills, update refreshes them and retires renamed ones)\nsplit: akmctl split <id> <slug>... [--kind <kind>] [--priority <n>]  (files one raw child per slug under <id>, prints each commit message, then what the parent still needs; changes nothing else)\ncommit: akmctl commit <id> [path...] [-m <message>] [--trailer \"Key: value\"]... [--dry-run]  (git_commits on only: check, stage by path, commit with the step message; trailers also from AKM_COMMIT_TRAILERS)\npath: akmctl path <id> [--abs]  (prints the record's path, repository-relative or absolute, wherever it lives; for f=\"$(akmctl path <id>)\")\nagents: akmctl agents  (prints the AGENTS.md init would write for this repository; writes nothing)\nui flags: --port <n> (default: any free port)  --open\n", strings.Join(ops, ", "))
}

var _ = os.Stdout

// parseFieldValue reads the value of key=value on the command line: null for
// "null" or nothing, a list for the list fields, an integer for priority.
func parseFieldValue(key, raw string) any {
	if raw == "" || raw == "null" {
		return nil
	}
	switch key {
	case "blocked_by", "decisions", "scope":
		var out []any
		for _, x := range listEntries(raw) {
			out = append(out, x)
		}
		if out == nil {
			out = []any{}
		}
		return out
	case "priority":
		if n, err := strconv.Atoi(raw); err == nil {
			return n
		}
	case "keep":
		switch raw {
		case "true":
			return true
		case "false":
			return false
		}
	}
	return raw
}

// listEntries reads the value of a list field given on the command line. The plain form is
// `a,b`. A JSON array (`["a","b"]`) and a bare bracketed list (`[a,b]`) are read as lists too,
// so their brackets and quotes never become part of an entry. An entry that is itself a wikilink
// (`[[a]]`, `[[a]],[[b]]`) is left alone: two brackets are not a list (work item 261108-h7ds).
func listEntries(raw string) []string {
	t := strings.TrimSpace(raw)
	if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
		var arr []string
		if json.Unmarshal([]byte(t), &arr) == nil {
			return arr
		}
		if !strings.HasPrefix(t, "[[") && !strings.HasSuffix(t, "]]") {
			return splitList(t[1 : len(t)-1])
		}
	}
	return splitList(raw)
}

// insideRepository explains an explicit --repo that names a folder with no
// manifest while an ancestor has one: --repo is the root as given, so every
// command would see an empty repository. migrate and version work without a
// manifest and are left alone.
func insideRepository(op, dir string) error {
	if op == "migrate" || op == "version" {
		return nil
	}
	if _, found, err := record.Locate(dir); found || err != nil {
		return nil
	}
	if above, ok := record.ManifestAbove(dir); ok {
		return fmt.Errorf("%s has no manifest, but %s does: use --repo %s, or leave --repo out to find it from the working directory", dir, above, above)
	}
	return nil
}
