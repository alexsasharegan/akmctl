package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/alexsasharegan/akmctl/internal/api"
)

// This file holds what the command line adds to an error so that the next try
// works: the allowed values of an enum, the command's usage line, and the command
// that fixes a refusal. It goes to stderr in the text view only; the API's error
// and the JSON view are unchanged (work item 261215-zkc7).

// usageLine is the first line of a command's help: "usage: akmctl close [id] <done|dropped> [flags]".
func usageLine(op string) string {
	var b strings.Builder
	commandUsage(&b, op)
	first, _, _ := strings.Cut(b.String(), "\n")
	return first
}

// usageHint is the usage line and where the rest of the help is, ending in a newline.
func usageHint(op string) string {
	if _, ok := examples[op]; !ok {
		return ""
	}
	return fmt.Sprintf("%s  (akmctl %s --help prints the flags and an example)\n", usageLine(op), op)
}

// enumText lists allowed values for help and errors: "done|dropped".
func enumText(values []string, sep string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strings.ReplaceAll(v, "_", "-") // apply_safe is apply-safe on the command line
	}
	return strings.Join(out, sep)
}

// foldEnums lowercases the value of every parameter that takes one of a fixed
// set of lowercase values, so --mode Append and close <id> Done work. The values
// themselves are all lowercase; any other text is left as given.
func foldEnums(op string, req api.Request) {
	for k, v := range req {
		spec, ok := api.Param(op, k)
		if !ok || spec.Enum == nil {
			continue
		}
		switch x := v.(type) {
		case string:
			req[k] = strings.ToLower(x)
		case []string:
			l := make([]string, len(x))
			for i, y := range x {
				l[i] = strings.ToLower(y)
			}
			req[k] = l
		}
	}
}

// teach prints, after the error line, what would make the next try work.
func teach(w io.Writer, op string, req api.Request, e *api.Error) {
	id, _ := req["id"].(string)
	if id == "" {
		id = "<id>"
	}
	detail := func(k string) string {
		if e.Details == nil {
			return ""
		}
		v, _ := e.Details.Get(k)
		s, _ := v.(string)
		return s
	}
	switch e.Code {
	case "invalid_request":
		p := detail("parameter")
		if spec, ok := api.Param(op, p); ok && spec.Enum != nil {
			name := "--" + strings.ReplaceAll(p, "_", "-")
			if isPositional(op, p) {
				name = p
			}
			fmt.Fprintf(w, "allowed values for %s: %s\n", name, enumText(spec.Enum, ", "))
			if op == "new" && p == "kind" {
				fmt.Fprintln(w, "(a work item's own kind is a flag: akmctl new work <slug> --kind feature|bug|chore|spike)")
			}
		}
		if op == "set" && strings.HasPrefix(e.Message, "unknown parameter") {
			fmt.Fprintf(w, "set takes fields as key=value arguments, not flags: akmctl set %s %s=<value>\n", id, p)
		}
		fmt.Fprint(w, usageHint(op))
	case "refused":
		if op != "claim" {
			return
		}
		switch {
		case detail("rule") == "WK6":
			fmt.Fprintf(w, "write the next step first, then claim again:\n  akmctl section %s Next --text \"<the next step>\"\n", id)
		case detail("reason") == "status" && strings.Contains(e.Message, " is raw"):
			fmt.Fprintf(w, "a raw item is not ready to work: give it a Goal, make it ready, write Next, then claim:\n  akmctl section %s Goal --text \"<what done looks like>\"\n  akmctl set %s status=ready\n  akmctl section %s Next --text \"<the next step>\"\n", id, id, id)
		}
	}
}

func isPositional(op, p string) bool {
	for _, n := range positional[op] {
		if n == p {
			return true
		}
	}
	return false
}
