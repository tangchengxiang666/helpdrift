// Package helptext reads subcommands and flags from a CLI's --help text.
// It recognizes common section headings (Usage, Commands, Flags, Options)
// and does not try to understand every help dialect.
package helptext

import (
	"regexp"
	"strings"
)

// Parsed is the interface surface of one help document.
// Subs is filled for the root command. Local flags are the command's own
// flags. Global flags are those printed under a global/inherited heading.
type Parsed struct {
	Local  map[string]struct{}
	Global map[string]struct{}
	Subs   []string
}

var (
	longFlagRe  = regexp.MustCompile(`(?:^|[^A-Za-z0-9-])(--[A-Za-z0-9][A-Za-z0-9-]*)`)
	shortFlagRe = regexp.MustCompile(`(?:^|[\s,|/[(])(-[A-Za-z])(?:$|[\s,|)\]])`)
	twoSpaceRe  = regexp.MustCompile(`\s{2,}`)
	nameRe      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	headerRe    = regexp.MustCompile(`^[a-z][a-z0-9 /_-]*$`)
)

// Lines in a command list that start with these words are prose, not commands.
var commandStop = map[string]struct{}{
	"the": {}, "a": {}, "an": {}, "for": {}, "to": {}, "use": {},
	"and": {}, "or": {}, "with": {}, "this": {}, "that": {}, "see": {},
	"more": {}, "about": {}, "if": {}, "when": {}, "from": {}, "your": {},
	"you": {}, "of": {}, "in": {}, "on": {}, "is": {}, "are": {}, "it": {},
}

var usagePlaceholders = map[string]struct{}{
	"command": {}, "commands": {}, "cmd": {}, "cmds": {},
	"flag": {}, "flags": {}, "option": {}, "options": {},
	"arg": {}, "args": {}, "argument": {}, "arguments": {},
	"file": {}, "path": {}, "string": {},
}

type section int

const (
	secNone section = iota
	secUsage
	secCommands
	secFlags
	secGlobal
)

// Parse extracts commands and flags from help text.
// commandName is the root binary name used to read usage lines.
func Parse(help, commandName string) Parsed {
	help = strings.ReplaceAll(help, "\r\n", "\n")
	help = strings.ReplaceAll(help, "\r", "\n")
	parsed := Parsed{
		Local:  map[string]struct{}{},
		Global: map[string]struct{}{},
	}
	sec := secNone
	sawCommands := false
	var usageSubs []string
	for _, line := range strings.Split(help, "\n") {
		if next, ok := heading(line); ok {
			sec = next
			if next == secCommands {
				sawCommands = true
			}
			continue
		}
		switch sec {
		case secUsage:
			parseUsageLine(line, commandName, &parsed, &usageSubs)
		case secCommands:
			if name, ok := commandFromLine(line); ok {
				parsed.Subs = appendUnique(parsed.Subs, name)
			}
		case secFlags:
			for _, flag := range flagsFromLine(line) {
				parsed.Local[flag] = struct{}{}
			}
		case secGlobal:
			for _, flag := range flagsFromLine(line) {
				parsed.Global[flag] = struct{}{}
			}
		}
	}
	if !sawCommands {
		for _, name := range usageSubs {
			parsed.Subs = appendUnique(parsed.Subs, name)
		}
	}
	return parsed
}

func heading(line string) (section, bool) {
	trim := strings.TrimSpace(line)
	if !strings.HasSuffix(trim, ":") || strings.HasPrefix(trim, "-") {
		return secNone, false
	}
	name := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(trim, ":")))
	if !headerRe.MatchString(name) {
		return secNone, false
	}
	switch name {
	case "usage":
		return secUsage, true
	case "commands", "available commands", "additional commands", "management commands":
		return secCommands, true
	case "flags", "options", "optional arguments":
		return secFlags, true
	case "global flags", "global options":
		return secGlobal, true
	default:
		return secNone, true
	}
}

func parseUsageLine(line, commandName string, parsed *Parsed, usageSubs *[]string) {
	trim := strings.TrimSpace(line)
	if trim == "" || strings.HasPrefix(trim, "#") {
		return
	}
	for _, flag := range extractFlags(trim) {
		parsed.Local[flag] = struct{}{}
	}
	fields := strings.Fields(trim)
	if len(fields) < 2 || commandName == "" || !sameCommand(cleanToken(fields[0]), commandName) {
		return
	}
	sub := cleanToken(fields[1])
	if isUsageSub(sub) && !strings.EqualFold(sub, commandName) {
		*usageSubs = append(*usageSubs, sub)
	}
}

func commandFromLine(line string) (string, bool) {
	if line == "" || (!strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t")) {
		return "", false
	}
	trim := strings.TrimSpace(line)
	if trim == "" || strings.HasPrefix(trim, "-") {
		return "", false
	}
	name, _, _ := strings.Cut(trim, " ")
	name, _, _ = strings.Cut(name, "\t")
	if !nameRe.MatchString(name) {
		return "", false
	}
	if _, skip := commandStop[strings.ToLower(name)]; skip {
		return "", false
	}
	return name, true
}

func flagsFromLine(line string) []string {
	trim := strings.TrimSpace(line)
	if !strings.HasPrefix(trim, "-") {
		return nil
	}
	col := trim
	if loc := twoSpaceRe.FindStringIndex(trim); loc != nil {
		col = trim[:loc[0]]
	}
	return extractFlags(col)
}

func extractFlags(s string) []string {
	var out []string
	seen := map[string]struct{}{}
	add := func(flag string) {
		if _, ok := seen[flag]; ok {
			return
		}
		seen[flag] = struct{}{}
		out = append(out, flag)
	}
	for _, m := range longFlagRe.FindAllStringSubmatch(s, -1) {
		add(m[1])
	}
	for _, m := range shortFlagRe.FindAllStringSubmatch(s, -1) {
		add(m[1])
	}
	return out
}

func isUsageSub(tok string) bool {
	if !nameRe.MatchString(tok) {
		return false
	}
	_, skip := usagePlaceholders[strings.ToLower(tok)]
	return !skip
}

func sameCommand(tok, command string) bool {
	if tok == command || tok == "./"+command {
		return true
	}
	if strings.HasPrefix(tok, "/") || strings.HasPrefix(tok, "./") || strings.HasPrefix(tok, "../") {
		base := tok
		if i := strings.LastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		return base == command
	}
	return false
}

func cleanToken(tok string) string {
	tok = strings.Trim(tok, `"'`)
	tok = strings.TrimRight(tok, ",;:)")
	tok = strings.TrimLeft(tok, "(")
	if len(tok) >= 2 {
		switch tok[0] {
		case '[', '<', '{':
			closer := map[byte]byte{'[': ']', '<': '>', '{': '}'}[tok[0]]
			if tok[len(tok)-1] == closer {
				tok = tok[1 : len(tok)-1]
			}
		}
	}
	if i := strings.IndexByte(tok, '='); i >= 0 && strings.HasPrefix(tok, "-") {
		tok = tok[:i]
	}
	return tok
}

func appendUnique(list []string, name string) []string {
	for _, existing := range list {
		if existing == name {
			return list
		}
	}
	return append(list, name)
}
