package ignorelist

import "testing"

func TestParseIgnoreFile(t *testing.T) {
	text := "# comment\n\n--help\n-h\nroot:--config\nsync:--dry-run\ncompletion\nversion # built in\n"
	// "version # built in" has no space before #? The rule strips " #".
	// Rewrite the fixture so the comment form is explicit.
	text = "# comment\n\n--help\n-h\nroot:--config\nsync:--dry-run\ncompletion\nversion # built in\n"
	list, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if !list.SkipsFlag("tool", "sync", "--help") || !list.SkipsFlag("tool", "", "-h") {
		t.Fatal("global flags were not ignored")
	}
	if !list.SkipsFlag("tool", "", "--config") {
		t.Fatal("root flag was not ignored")
	}
	if list.SkipsFlag("tool", "sync", "--config") {
		t.Fatal("root flag should not be ignored on sync")
	}
	if !list.SkipsFlag("tool", "sync", "--dry-run") {
		t.Fatal("scoped flag was not ignored")
	}
	if !list.SkipsSub("completion") || !list.SkipsSub("version") {
		t.Fatal("subcommands were not ignored")
	}
}

func TestParseRejectsMalformedLine(t *testing.T) {
	if _, err := Parse("sync:not-a-flag\n"); err == nil {
		t.Fatal("expected error")
	}
}
