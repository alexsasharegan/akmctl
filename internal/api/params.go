package api

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/alexsasharegan/akmctl/internal/record"
)

// Version is the API version the tool implements.
const Version = "0.4"

// Error is a failed operation: a code from the closed set of the spec, a
// message, and optional details.
type Error struct {
	Code    string
	Message string
	Details Obj
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func invalid(param, format string, a ...any) *Error {
	return &Error{"invalid_request", fmt.Sprintf(format, a...), O("parameter", param)}
}

// Request holds the parameters of one call, as given.
type Request map[string]any

// Parameter kinds.
const (
	kString  = "string"
	kBool    = "bool"
	kInt     = "int"
	kStrings = "strings"
	kObject  = "object"
	kObjects = "objects" // a list of objects
)

type param struct {
	kind     string
	pattern  *regexp.Regexp
	form     string // what a value matching pattern looks like, for the error
	enum     []string
	min      int
	required bool
	empty    bool // an empty string is a value
}

var (
	reDate    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reDateTS  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2})?$`)
	reAt      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}([+-]\d{2}:\d{2})?$`)
	reID      = regexp.MustCompile(`^\d{6}-[0-9a-hjkmnp-tv-z]{4}$`)
	reVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	reCycle   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	reEtag    = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

var workStatus = []string{"raw", "ready", "active", "blocked", "done", "dropped"}
var anyStatus = append(append([]string(nil), workStatus...), "proposed", "accepted", "rejected", "deprecated", "superseded")

func s(extra ...func(*param)) param {
	p := param{kind: kString}
	for _, f := range extra {
		f(&p)
	}
	return p
}
func pat(re *regexp.Regexp, form string) func(*param) {
	return func(p *param) { p.pattern, p.form = re, form }
}
func req(p *param)   { p.required = true }
func empty(p *param) { p.empty = true }

// specs lists the parameters of each read operation.
var specs = map[string]map[string]param{
	"version": {},
	"ls": {
		"type": {kind: kString, enum: []string{"work", "adr"}}, "status": {kind: kStrings, enum: anyStatus},
		"parent": s(pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "blocked": {kind: kBool}, "scope": s(), "since": s(pat(reDate, "YYYY-MM-DD")), "cycle": s(pat(reCycle, "letters, digits, dot, dash or underscore, starting with a letter or digit, at most 64 characters")),
		"sort": {kind: kStrings}, "fields": {kind: kStrings}, "limit": {kind: kInt, min: 1}, "offset": {kind: kInt, min: 0},
		"count_only": {kind: kBool}, "next": {kind: kBool}, "tree": {kind: kBool},
	},
	"search": {
		"text": s(req), "body": {kind: kBool}, "type": {kind: kString, enum: []string{"work", "adr"}}, "status": {kind: kStrings, enum: anyStatus},
		"fields": {kind: kStrings}, "limit": {kind: kInt, min: 1}, "offset": {kind: kInt, min: 0},
	},
	"show":    {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "section": s()},
	"board":   {"statuses": {kind: kStrings, enum: workStatus}},
	"find":    {"id": s(pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "name": s()},
	"when":    {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "as_of": s(pat(reDate, "YYYY-MM-DD"))},
	"check":   {"target": s(pat(reVersion, "MAJOR.MINOR.PATCH, for example 0.4.0")), "rules": {kind: kStrings}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"skills":  {"mode": {kind: kString, enum: []string{"status", "install", "update"}}, "dry_run": {kind: kBool}, "confirm": {kind: kBool}, "confirm_edited": {kind: kBool}},
	"commits": {"range": s(), "limit": {kind: kInt, min: 1}},
	"history": {"range": s(), "limit": {kind: kInt, min: 1}, "item": s(pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)"))},
	"new":     {"kind": {kind: kString, enum: []string{"work", "adr"}, required: true}, "slug": s(req), "title": s(), "fields": {kind: kObject}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"set":     {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "changes": {kind: kObject, required: true}, "correction": s(), "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"section": {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "name": s(req), "text": s(req, empty), "correction": s(), "mode": {kind: kString, enum: []string{"replace", "append"}}, "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"tick":    {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "evidence": s(), "item": {kind: kInt, min: 1, required: true}, "section": s(), "done": {kind: kBool}, "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "section_etag": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"remove":  {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "item": {kind: kInt, min: 1, required: true}, "reason": s(req), "confirm": {kind: kBool}, "section": s(), "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "section_etag": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"log":     {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "text": s(req), "at": s(pat(reAt, "YYYY-MM-DD HH:MM (or YYYY-MM-DDTHH:MM), with an optional offset such as +02:00")), "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "section_etag": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"close":   {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "status": {kind: kString, enum: []string{"done", "dropped"}, required: true}, "outcome": s(), "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"claim":   {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "as": s(req), "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "takeover": {kind: kBool}, "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"release": {"id": s(req, pat(reID, "YYMMDD-xxxx, six digits, a dash and four characters from 0-9a-hjkmnp-tv-z (for example 261101-y3ch)")), "if_match": s(pat(reEtag, "16 lowercase hex digits, as returned in the record's etag")), "dry_run": {kind: kBool}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"migrate": {"mode": {kind: kString, enum: []string{"report", "plan", "apply_safe", "handoff"}}, "target": s(pat(reVersion, "MAJOR.MINOR.PATCH, for example 0.4.0")), "acknowledge_backup": {kind: kBool}, "migrations": {kind: kObjects}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"preview": {"writes": {kind: kObjects, required: true}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"apply":   {"writes": {kind: kObjects, required: true}, "as_of": s(pat(reDateTS, "YYYY-MM-DD or YYYY-MM-DDTHH:MM"))},
	"init":    {"docs_dir": s(), "wikilinks": {kind: kBool}, "dir": s(), "git_commits": {kind: kBool}, "git_init": {kind: kBool}},
	"config":  {"key": {kind: kString, enum: []string{"git_commits"}}, "value": {kind: kBool}, "dry_run": {kind: kBool}, "confirm": {kind: kBool}, "confirm_edited": {kind: kBool}},
	"index":   {"dry_run": {kind: kBool}, "include_content": {kind: kBool}},
	"bases":   {"path": s(), "dry_run": {kind: kBool}, "include_content": {kind: kBool}},
}

// Operations lists the implemented operation names.
func Operations() []string {
	var out []string
	for k := range specs {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Params returns the parameter names and kinds of an operation, for bindings.
func Params(op string) map[string]string {
	out := map[string]string{}
	for k, p := range specs[op] {
		out[k] = p.kind
	}
	return out
}

// ParamSpec describes one parameter of an operation for a binding's help and
// errors: its kind, whether it is required, and its allowed values (nil when any
// value of the kind is allowed).
type ParamSpec struct {
	Kind     string
	Required bool
	Enum     []string
}

// Param returns the description of one parameter of an operation.
func Param(op, name string) (ParamSpec, bool) {
	p, ok := specs[op][name]
	if !ok {
		return ParamSpec{}, false
	}
	return ParamSpec{Kind: p.kind, Required: p.required, Enum: append([]string(nil), p.enum...)}, true
}

// validate checks a request against the operation's parameters.
func validate(op string, r Request) *Error {
	sp, ok := specs[op]
	if !ok {
		return &Error{"invalid_request", "unknown operation " + op, O("parameter", "operation")}
	}
	for k := range r {
		if _, ok := sp[k]; !ok {
			return invalid(k, "unknown parameter %q", k)
		}
	}
	for name, p := range sp {
		v, given := r[name]
		if !given {
			if p.required {
				return invalid(name, "missing required parameter %q", name)
			}
			continue
		}
		switch p.kind {
		case kString:
			str, ok := v.(string)
			if !ok {
				return invalid(name, "%s must be a string", name)
			}
			if err := checkString(name, str, p); err != nil {
				return err
			}
		case kBool:
			if _, ok := v.(bool); !ok {
				return invalid(name, "%s must be true or false", name)
			}
		case kInt:
			n, ok := asInt(v)
			if !ok {
				return invalid(name, "%s must be an integer", name)
			}
			if n < p.min {
				return invalid(name, "%s must be at least %d", name, p.min)
			}
		case kObject:
			if _, ok := v.(map[string]any); !ok {
				return invalid(name, "%s must be an object", name)
			}
		case kObjects:
			l, ok := v.([]any)
			if !ok {
				if ms, isMaps := v.([]map[string]any); isMaps {
					for _, m := range ms {
						l = append(l, m)
					}
					ok = true
				}
			}
			if !ok {
				return invalid(name, "%s must be a list of objects", name)
			}
			for _, x := range l {
				if _, ok := x.(map[string]any); !ok {
					return invalid(name, "%s must be a list of objects", name)
				}
			}
		case kStrings:
			l, ok := asStrings(v)
			if !ok {
				return invalid(name, "%s must be a list of strings", name)
			}
			for _, x := range l {
				if err := checkString(name, x, p); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func checkString(name, v string, p param) *Error {
	if p.enum != nil {
		for _, e := range p.enum {
			if e == v {
				return nil
			}
		}
		return invalid(name, "%s: unknown value %q", name, v)
	}
	if p.pattern != nil && !p.pattern.MatchString(v) {
		return invalid(name, "%s: %q has the wrong form; expected %s", name, v, p.form)
	}
	if p.required && !p.empty && strings.TrimSpace(v) == "" {
		return invalid(name, "%s must not be empty", name)
	}
	return nil
}

func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if n == float64(int(n)) {
			return int(n), true
		}
	}
	return 0, false
}

func asStrings(v any) ([]string, bool) {
	switch l := v.(type) {
	case []string:
		return l, true
	case []any:
		out := make([]string, len(l))
		for i, x := range l {
			s, ok := x.(string)
			if !ok {
				return nil, false
			}
			out[i] = s
		}
		return out, true
	}
	return nil, false
}

func (r Request) str(k string) string   { s, _ := r[k].(string); return s }
func (r Request) boolean(k string) bool { b, _ := r[k].(bool); return b }
func (r Request) strs(k string) []string {
	l, _ := asStrings(r[k])
	return l
}
func (r Request) integer(k string, def int) int {
	if v, ok := r[k]; ok {
		n, _ := asInt(v)
		return n
	}
	return def
}

var _ = record.Work
