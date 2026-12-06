// Package drift compares documented CLI claims with parsed --help output.
package drift

import (
	"sort"
	"strings"

	"github.com/tangchengxiang666/helpdrift/internal/docs"
	"github.com/tangchengxiang666/helpdrift/internal/helptext"
	"github.com/tangchengxiang666/helpdrift/internal/ignorelist"
)

const (
	KindDocsOnlyFlag = "docs_only_flag"
	KindHelpOnlyFlag = "help_only_flag"
	KindDocsOnlySub  = "docs_only_subcommand"
	KindHelpOnlySub  = "help_only_subcommand"
)

// ErrDrift is returned when a check finds at least one issue.
// The report is still complete.
var ErrDrift = errDrift{}

type errDrift struct{}

func (errDrift) Error() string { return "drift detected" }

// Issue is one mismatch between docs and help.
type Issue struct {
	Command string `json:"command"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
}

// Counts summarizes the two drift directions.
type Counts struct {
	DocsOnly int `json:"docsOnly"`
	HelpOnly int `json:"helpOnly"`
}

// Report is the machine-readable result of a check.
type Report struct {
	Binary  string  `json:"binary"`
	Docs    string  `json:"docs"`
	Command string  `json:"command"`
	Drift   bool    `json:"drift"`
	Counts  Counts  `json:"counts"`
	Issues  []Issue `json:"issues"`
}

// Input is the material Compare needs. CommandName is the binary name.
// Subs is keyed by subcommand name. Root.Subs lists the direct subcommands.
type Input struct {
	CommandName string
	Root        helptext.Parsed
	Subs        map[string]helptext.Parsed
	Claims      docs.Claims
	Ignore      ignorelist.List
}

// Compare reports docs-only and help-only flags and subcommands.
// Nested commands below the first subcommand level are not compared.
// A global flag on a subcommand is treated as documented when the root
// command documents it. A bare flag (no command beside it) documents that
// flag for every command, and is docs-only only when no command's help has it.
func Compare(in Input) Report {
	issues := make([]Issue, 0)
	seen := map[string]struct{}{}
	add := func(command, kind, name string) {
		key := command + "\x00" + kind + "\x00" + name
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		issues = append(issues, Issue{Command: command, Kind: kind, Name: name})
	}

	helpSubs := map[string]struct{}{}
	for _, name := range in.Root.Subs {
		if in.Ignore.SkipsSub(name) {
			continue
		}
		helpSubs[name] = struct{}{}
	}
	docSubs := map[string]struct{}{}
	for name := range in.Claims.Subcommands {
		if in.Ignore.SkipsSub(name) {
			continue
		}
		docSubs[name] = struct{}{}
	}
	for name := range docSubs {
		if _, ok := helpSubs[name]; !ok {
			add("root", KindDocsOnlySub, name)
		}
	}
	for name := range helpSubs {
		if _, ok := docSubs[name]; !ok {
			add("root", KindHelpOnlySub, name)
		}
	}

	help := map[string]helptext.Parsed{"": in.Root}
	for name, parsed := range in.Subs {
		if in.Ignore.SkipsSub(name) {
			continue
		}
		help[name] = parsed
	}

	for cmd, flags := range in.Claims.Scoped {
		if cmd != "" && in.Ignore.SkipsSub(cmd) {
			continue
		}
		known := map[string]struct{}{}
		if parsed, ok := help[cmd]; ok {
			known = union(parsed.Local, parsed.Global)
		}
		for flag := range flags {
			if in.Ignore.SkipsFlag(in.CommandName, cmd, flag) {
				continue
			}
			if _, ok := known[flag]; !ok {
				add(display(cmd), KindDocsOnlyFlag, flag)
			}
		}
	}

	all := map[string]struct{}{}
	for _, parsed := range help {
		all = union(all, parsed.Local)
		all = union(all, parsed.Global)
	}
	for flag := range in.Claims.Bare {
		if in.Ignore.SkipsFlag(in.CommandName, "", flag) {
			continue
		}
		if _, ok := all[flag]; !ok {
			add("root", KindDocsOnlyFlag, flag)
		}
	}

	addHelpOnly := func(cmd string, parsed helptext.Parsed) {
		for flag := range parsed.Local {
			if in.Ignore.SkipsFlag(in.CommandName, cmd, flag) {
				continue
			}
			if !documented(in.Claims, cmd, flag, false) {
				add(display(cmd), KindHelpOnlyFlag, flag)
			}
		}
		for flag := range parsed.Global {
			if in.Ignore.SkipsFlag(in.CommandName, cmd, flag) {
				continue
			}
			if !documented(in.Claims, cmd, flag, true) {
				add(display(cmd), KindHelpOnlyFlag, flag)
			}
		}
	}
	addHelpOnly("", in.Root)
	for name, parsed := range in.Subs {
		if in.Ignore.SkipsSub(name) {
			continue
		}
		addHelpOnly(name, parsed)
	}

	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Command != issues[j].Command {
			if issues[i].Command == "root" {
				return true
			}
			if issues[j].Command == "root" {
				return false
			}
			return issues[i].Command < issues[j].Command
		}
		if rank(issues[i].Kind) != rank(issues[j].Kind) {
			return rank(issues[i].Kind) < rank(issues[j].Kind)
		}
		return issues[i].Name < issues[j].Name
	})

	rep := Report{Issues: issues, Drift: len(issues) > 0}
	for _, issue := range issues {
		if strings.HasPrefix(issue.Kind, "docs_only") {
			rep.Counts.DocsOnly++
		} else {
			rep.Counts.HelpOnly++
		}
	}
	return rep
}

func documented(claims docs.Claims, cmd, flag string, global bool) bool {
	if _, ok := claims.Bare[flag]; ok {
		return true
	}
	if set := claims.Scoped[cmd]; set != nil {
		if _, ok := set[flag]; ok {
			return true
		}
	}
	if global && cmd != "" {
		if set := claims.Scoped[""]; set != nil {
			if _, ok := set[flag]; ok {
				return true
			}
		}
	}
	return false
}

func display(cmd string) string {
	if cmd == "" {
		return "root"
	}
	return cmd
}

func rank(kind string) int {
	switch kind {
	case KindDocsOnlySub:
		return 0
	case KindDocsOnlyFlag:
		return 1
	case KindHelpOnlySub:
		return 2
	case KindHelpOnlyFlag:
		return 3
	default:
		return 9
	}
}

func union(a, b map[string]struct{}) map[string]struct{} {
	out := map[string]struct{}{}
	for k := range a {
		out[k] = struct{}{}
	}
	for k := range b {
		out[k] = struct{}{}
	}
	return out
}
