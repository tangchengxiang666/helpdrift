// Package docs extracts CLI interface claims from Markdown.
//
// Claims come from command mentions (a command name followed by a subcommand
// or flags) and from flags written in usage-oriented code. This is a lexical
// scan, not a Markdown AST.
package docs

import (
	"path"
	"regexp"
	"strings"
)

// Usage fence languages whose bodies are treated as CLI examples.
// An empty info string is included. Other languages are ignored so that
// JSON samples and command output can appear in docs without becoming claims.
var usageLangs = map[string]struct{}{
	"":        {},
	"bash":    {},
	"sh":      {},
	"shell":   {},
	"console": {},
	"zsh":     {},
	"usage":   {},
	"text":    {},
}

var (
	longFlagRe  = regexp.MustCompile(`^--[A-Za-z0-9][A-Za-z0-9-]*$`)
	shortFlagRe = regexp.MustCompile(`^-[A-Za-z]$`)
	subTokenRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
)

// placeholders are usage metasyntax, not subcommands.
var placeholders = map[string]struct{}{
	"command": {}, "commands": {}, "cmd": {}, "cmds": {},
	"flag": {}, "flags": {}, "option": {}, "options": {},
	"arg": {}, "args": {}, "argument": {}, "arguments": {},
	"file": {}, "path": {}, "string": {},
}

// Claims is the set of interface names found in one or more Markdown documents.
// The empty string key in Scoped is the root command.
type Claims struct {
	Subcommands map[string]struct{}
	Scoped      map[string]map[string]struct{}
	Bare        map[string]struct{}
}

// Extract scans markdown for claims about command.
// command is the binary name as written in the docs (usually the file base name).
func Extract(markdown, command string) Claims {
	claims := NewClaims()
	if command == "" {
		return claims
	}
	markdown = strings.ReplaceAll(markdown, "\r\n", "\n")
	markdown = strings.ReplaceAll(markdown, "\r", "\n")

	lines := strings.Split(markdown, "\n")
	inFence := false
	var marker byte
	usage := false
	var fenceScope scopeState
	for _, line := range lines {
		info, mark, isFence := fenceInfo(line)
		if inFence {
			if isFence && mark == marker && info == "" {
				inFence = false
				fenceScope = scopeState{}
				continue
			}
			if usage {
				processLine(line, command, &fenceScope, &claims, true, false)
			}
			continue
		}
		if isFence {
			inFence = true
			marker = mark
			fenceScope = scopeState{}
			_, usage = usageLangs[fenceLang(info)]
			continue
		}
		spans, stripped := inlineSpans(line)
		for _, span := range spans {
			processLine(span, command, nil, &claims, true, false)
		}
		// Prose counts only as a cmd --flag mention. A sentence that merely
		// starts with the command name is not a subcommand claim.
		processLine(stripped, command, nil, &claims, false, true)
	}
	return claims
}

// NewClaims returns an empty claim set with non-nil maps.
func NewClaims() Claims {
	return Claims{
		Subcommands: map[string]struct{}{},
		Scoped:      map[string]map[string]struct{}{},
		Bare:        map[string]struct{}{},
	}
}

// AddSub records a documented subcommand.
func (c *Claims) AddSub(name string) {
	if c.Subcommands == nil {
		c.Subcommands = map[string]struct{}{}
	}
	c.Subcommands[name] = struct{}{}
}

// AddScoped attaches flag to a command. An empty command means the root command.
func (c *Claims) AddScoped(command, flag string) {
	if c.Scoped == nil {
		c.Scoped = map[string]map[string]struct{}{}
	}
	set, ok := c.Scoped[command]
	if !ok {
		set = map[string]struct{}{}
		c.Scoped[command] = set
	}
	set[flag] = struct{}{}
}

// AddBare records a flag mentioned with no command beside it.
func (c *Claims) AddBare(flag string) {
	if c.Bare == nil {
		c.Bare = map[string]struct{}{}
	}
	c.Bare[flag] = struct{}{}
}

// Merge copies other into c.
func (c *Claims) Merge(other Claims) {
	for name := range other.Subcommands {
		c.AddSub(name)
	}
	for flag := range other.Bare {
		c.AddBare(flag)
	}
	for cmd, flags := range other.Scoped {
		for flag := range flags {
			c.AddScoped(cmd, flag)
		}
	}
}

type scopeState struct {
	set bool
	cmd string
}

func processLine(line, command string, scope *scopeState, claims *Claims, flagOnly, requireFlag bool) {
	line = strings.TrimRight(line, " \t")
	if strings.HasSuffix(line, "\\") {
		line = strings.TrimRight(strings.TrimSuffix(line, "\\"), " \t")
	}
	if strings.TrimSpace(line) == "" {
		if scope != nil {
			*scope = scopeState{}
		}
		return
	}
	trim := strings.TrimSpace(line)
	if strings.HasPrefix(trim, "#") {
		return
	}
	toks := tokenize(trim)
	if idx := commandTokenIndex(toks, command); idx >= 0 {
		assignInvocation(toks[idx:], scope, claims, requireFlag)
		return
	}
	if flagOnly && len(toks) > 0 && isFlag(toks[0]) {
		flags := collectFlags(toks)
		if scope != nil && scope.set {
			for _, flag := range flags {
				claims.AddScoped(scope.cmd, flag)
			}
			return
		}
		for _, flag := range flags {
			claims.AddBare(flag)
		}
	}
}

func assignInvocation(toks []string, scope *scopeState, claims *Claims, requireFlag bool) {
	rest := toks[1:]
	cmd := ""
	flagToks := rest
	if len(rest) > 0 && isSubToken(rest[0]) {
		cmd = rest[0]
		flagToks = rest[1:]
	}
	flags := collectFlags(flagToks)
	if requireFlag && len(flags) == 0 {
		return
	}
	if cmd != "" {
		claims.AddSub(cmd)
	}
	if scope != nil {
		scope.set = true
		scope.cmd = cmd
	}
	for _, flag := range flags {
		claims.AddScoped(cmd, flag)
	}
}

func collectFlags(toks []string) []string {
	var out []string
	seen := map[string]struct{}{}
	for _, tok := range toks {
		flag, ok := normalizeFlag(tok)
		if !ok {
			continue
		}
		if _, dup := seen[flag]; dup {
			continue
		}
		seen[flag] = struct{}{}
		out = append(out, flag)
	}
	return out
}

func normalizeFlag(tok string) (string, bool) {
	if i := strings.IndexByte(tok, '='); i >= 0 {
		tok = tok[:i]
	}
	if longFlagRe.MatchString(tok) || shortFlagRe.MatchString(tok) {
		return tok, true
	}
	return "", false
}

func isFlag(tok string) bool {
	_, ok := normalizeFlag(tok)
	return ok
}

func isSubToken(tok string) bool {
	if !subTokenRe.MatchString(tok) {
		return false
	}
	if _, skip := placeholders[strings.ToLower(tok)]; skip {
		return false
	}
	return true
}

func commandTokenIndex(toks []string, command string) int {
	for i, tok := range toks {
		if !isCommandToken(tok, command) {
			continue
		}
		if i > 0 && strings.HasPrefix(toks[i-1], "-") {
			continue
		}
		return i
	}
	return -1
}

func isCommandToken(tok, command string) bool {
	if tok == command || tok == "./"+command {
		return true
	}
	if strings.Contains(tok, "://") {
		return false
	}
	if strings.HasPrefix(tok, "/") || strings.HasPrefix(tok, "./") || strings.HasPrefix(tok, "../") {
		return path.Base(tok) == command
	}
	return false
}

func tokenize(line string) []string {
	fields := strings.Fields(line)
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.Trim(field, `"'`)
		field = strings.TrimRight(field, ",;)")
		field = strings.TrimLeft(field, "(")
		field = unwrap(field)
		if field == "" || field == "\\" {
			continue
		}
		out = append(out, field)
	}
	return out
}

func unwrap(tok string) string {
	if len(tok) >= 2 {
		switch tok[0] {
		case '[', '<', '{':
			closer := map[byte]byte{'[': ']', '<': '>', '{': '}'}[tok[0]]
			if tok[len(tok)-1] == closer {
				return tok[1 : len(tok)-1]
			}
		}
	}
	return tok
}

func fenceInfo(line string) (info string, marker byte, ok bool) {
	spaces := 0
	for spaces < len(line) && spaces < 3 && line[spaces] == ' ' {
		spaces++
	}
	rest := strings.TrimRight(line[spaces:], " \t")
	if rest == "" {
		return "", 0, false
	}
	marker = rest[0]
	if marker != '`' && marker != '~' {
		return "", 0, false
	}
	n := 0
	for n < len(rest) && rest[n] == marker {
		n++
	}
	if n < 3 {
		return "", 0, false
	}
	return strings.TrimSpace(rest[n:]), marker, true
}

func fenceLang(info string) string {
	if info == "" {
		return ""
	}
	field := strings.Fields(info)[0]
	field = strings.Trim(field, "{}")
	return strings.ToLower(field)
}

func inlineSpans(line string) (spans []string, stripped string) {
	var b strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		j := strings.IndexByte(line[i+1:], '`')
		if j < 0 {
			b.WriteString(line[i:])
			break
		}
		span := line[i+1 : i+1+j]
		if strings.TrimSpace(span) != "" {
			spans = append(spans, span)
		}
		b.WriteByte(' ')
		i = i + 1 + j + 1
	}
	return spans, b.String()
}
