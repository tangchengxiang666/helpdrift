// Package ignorelist parses the line-oriented ignore file.
//
// A line is one of:
//
//	--flag          ignore this flag on every command
//	-f              ignore this short flag on every command
//	root:--flag     ignore this flag on the root command
//	sync:--flag     ignore this flag on subcommand sync
//	completion      ignore this subcommand
//
// Blank lines and lines starting with # are comments. A trailing " #" comment is stripped.
package ignorelist

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	longFlagRe  = regexp.MustCompile(`^--[A-Za-z0-9][A-Za-z0-9-]*$`)
	shortFlagRe = regexp.MustCompile(`^-[A-Za-z]$`)
	nameRe      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
)

// List is a set of ignored flags and subcommands.
// Flag keys are "*" (every command), "root", or a subcommand name.
type List struct {
	Flags       map[string]map[string]struct{}
	Subcommands map[string]struct{}
}

// Parse reads an ignore file body.
func Parse(text string) (List, error) {
	list := List{
		Flags:       map[string]map[string]struct{}{},
		Subcommands: map[string]struct{}{},
	}
	text = strings.TrimPrefix(text, "\uFEFF")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	for i, line := range strings.Split(text, "\n") {
		raw := line
		if idx := strings.Index(line, " #"); idx >= 0 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := list.add(line); err != nil {
			return List{}, fmt.Errorf("line %d: %w (%q)", i+1, err, strings.TrimSpace(raw))
		}
	}
	return list, nil
}

func (l *List) add(line string) error {
	scope := "*"
	item := line
	if left, right, ok := strings.Cut(line, ":"); ok {
		scope = strings.TrimSpace(left)
		item = strings.TrimSpace(right)
		if scope == "" || item == "" {
			return fmt.Errorf("expected scope:flag")
		}
		if scope != "*" && scope != "root" && !nameRe.MatchString(scope) {
			return fmt.Errorf("invalid command %q", scope)
		}
		if !isFlag(item) {
			return fmt.Errorf("expected a flag after ':'")
		}
		l.addFlag(scope, item)
		return nil
	}
	if isFlag(item) {
		l.addFlag("*", item)
		return nil
	}
	if nameRe.MatchString(item) {
		l.Subcommands[item] = struct{}{}
		return nil
	}
	return fmt.Errorf("expected a flag or subcommand")
}

func (l *List) addFlag(scope, flag string) {
	set, ok := l.Flags[scope]
	if !ok {
		set = map[string]struct{}{}
		l.Flags[scope] = set
	}
	set[flag] = struct{}{}
}

func isFlag(s string) bool {
	return longFlagRe.MatchString(s) || shortFlagRe.MatchString(s)
}

// SkipsFlag reports whether flag is ignored for command.
// command is empty or "root" for the root command.
// commandName is the binary name, also accepted as a root scope.
func (l List) SkipsFlag(commandName, command, flag string) bool {
	if has(l.Flags["*"], flag) {
		return true
	}
	if command == "" || command == "root" {
		if has(l.Flags["root"], flag) {
			return true
		}
		if commandName != "" && has(l.Flags[commandName], flag) {
			return true
		}
		return false
	}
	return has(l.Flags[command], flag)
}

// SkipsSub reports whether the subcommand is ignored.
func (l List) SkipsSub(name string) bool {
	_, ok := l.Subcommands[name]
	return ok
}

func has(set map[string]struct{}, flag string) bool {
	if set == nil {
		return false
	}
	_, ok := set[flag]
	return ok
}
