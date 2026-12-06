package helptext

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseCobraLikeHelp(t *testing.T) {
	text := mustRead(t, filepath.Join("..", "..", "testdata", "help", "cobra_like.txt"))
	got := Parse(text, "fakecli")
	assertFlag(t, got.Local, "--config")
	assertFlag(t, got.Local, "--verbose")
	assertFlag(t, got.Local, "-v")
	assertFlag(t, got.Local, "--help")
	assertFlag(t, got.Local, "-h")
	if !contains(got.Subs, "sync") || !contains(got.Subs, "version") {
		t.Fatalf("subs = %v", got.Subs)
	}
	if _, ok := got.Local["--example"]; ok {
		t.Fatal("description example was treated as a flag")
	}
}

func TestParseSeparatesGlobalFlags(t *testing.T) {
	text := mustRead(t, filepath.Join("..", "..", "testdata", "help", "subcommand.txt"))
	got := Parse(text, "fakecli")
	assertFlag(t, got.Local, "--port")
	assertFlag(t, got.Local, "-p")
	assertFlag(t, got.Local, "--dry-run")
	assertFlag(t, got.Global, "--config")
	assertFlag(t, got.Global, "-v")
	if _, ok := got.Local["--config"]; ok {
		t.Fatal("global flag stored as local")
	}
	if contains(got.Subs, "flags") {
		t.Fatalf("placeholder recorded as a nested command: %v", got.Subs)
	}
}

func TestParseOptionsAndUsageOnlySubcommands(t *testing.T) {
	text := mustRead(t, filepath.Join("..", "..", "testdata", "help", "usage_only.txt"))
	got := Parse(text, "tool")
	assertFlag(t, got.Local, "--debug")
	assertFlag(t, got.Local, "-q")
	assertFlag(t, got.Local, "--quiet")
	if !contains(got.Subs, "serve") {
		t.Fatalf("subs = %v", got.Subs)
	}
	if contains(got.Subs, "options") || contains(got.Subs, "command") {
		t.Fatalf("placeholder recorded as subcommand: %v", got.Subs)
	}
}

func assertFlag(t *testing.T, set map[string]struct{}, flag string) {
	t.Helper()
	if _, ok := set[flag]; !ok {
		t.Fatalf("missing %s in %v", flag, set)
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
