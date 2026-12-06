package docs

import "testing"

func TestExtractScopedFlagsAndSubcommands(t *testing.T) {
	md := "# tool\n\n```bash\ntool --config path --verbose\ntool -v\ntool sync --port 8080 --dry-run\ntool sync -p 8080\ntool version\n```\n"
	got := Extract(md, "tool")
	if _, ok := got.Subcommands["sync"]; !ok {
		t.Fatalf("sync not documented: %#v", got.Subcommands)
	}
	if _, ok := got.Subcommands["version"]; !ok {
		t.Fatalf("version not documented: %#v", got.Subcommands)
	}
	assertScoped(t, got, "", "--config")
	assertScoped(t, got, "", "--verbose")
	assertScoped(t, got, "", "-v")
	assertScoped(t, got, "sync", "--port")
	assertScoped(t, got, "sync", "--dry-run")
	assertScoped(t, got, "sync", "-p")
}

func TestExtractBareFlagsAfterBlankLine(t *testing.T) {
	md := "```bash\ntool sync --port 1\n\n--help\n-h\n```\n"
	got := Extract(md, "tool")
	if _, ok := got.Bare["--help"]; !ok {
		t.Fatalf("bare --help missing: %#v", got.Bare)
	}
	if _, ok := got.Bare["-h"]; !ok {
		t.Fatalf("bare -h missing: %#v", got.Bare)
	}
	assertScoped(t, got, "sync", "--port")
	if _, ok := got.Scoped["sync"]["--help"]; ok {
		t.Fatal("--help should not be scoped to sync")
	}
}

func TestExtractContinuationInheritsScope(t *testing.T) {
	md := "```bash\ntool sync \\\n  --port 8080 \\\n  --dry-run\n```\n"
	got := Extract(md, "tool")
	assertScoped(t, got, "sync", "--port")
	assertScoped(t, got, "sync", "--dry-run")
}

func TestExtractIgnoresBuildLineAndForeignFence(t *testing.T) {
	md := "```bash\ngo build -o tool .\n```\n\n```json\n{\"name\": \"--nope\"}\n```\n\n```output\ntool explode --missing\n```\n"
	got := Extract(md, "tool")
	if len(got.Subcommands) != 0 || len(got.Bare) != 0 || len(got.Scoped) != 0 {
		t.Fatalf("expected no claims, got %#v", got)
	}
}

func TestExtractInlineAndProse(t *testing.T) {
	md := "Pass `--port` or run tool sync --dry-run in prose.\n"
	got := Extract(md, "tool")
	if _, ok := got.Bare["--port"]; !ok {
		t.Fatalf("bare inline flag missing: %#v", got.Bare)
	}
	if _, ok := got.Subcommands["sync"]; !ok {
		t.Fatalf("prose subcommand missing: %#v", got.Subcommands)
	}
	assertScoped(t, got, "sync", "--dry-run")
}

func TestExtractProseWithoutFlagsIsNotACommand(t *testing.T) {
	md := "helpdrift compares docs with help.\nNo drift prints `helpdrift: no drift detected`.\n"
	got := Extract(md, "helpdrift")
	if len(got.Subcommands) != 0 || len(got.Scoped) != 0 || len(got.Bare) != 0 {
		t.Fatalf("prose became claims: %#v", got)
	}
}

func TestExtractPlaceholdersAreNotSubcommands(t *testing.T) {
	md := "```text\ntool [command]\ntool [flags]\n./tool --version\n```\n"
	got := Extract(md, "tool")
	if len(got.Subcommands) != 0 {
		t.Fatalf("placeholders became subcommands: %#v", got.Subcommands)
	}
	assertScoped(t, got, "", "--version")
}

func TestExtractPathFormOfCommand(t *testing.T) {
	md := "```shell\n./tool check --binary ./tool --docs README.md\n```\n"
	got := Extract(md, "tool")
	if _, ok := got.Subcommands["check"]; !ok {
		t.Fatalf("check missing: %#v", got.Subcommands)
	}
	assertScoped(t, got, "check", "--binary")
	assertScoped(t, got, "check", "--docs")
	if _, ok := got.Subcommands["tool"]; ok {
		t.Fatal("module-like token recorded a subcommand")
	}
}

func assertScoped(t *testing.T, got Claims, cmd, flag string) {
	t.Helper()
	set := got.Scoped[cmd]
	if _, ok := set[flag]; !ok {
		t.Fatalf("flag %s not scoped to %q: %#v", flag, cmd, got.Scoped)
	}
}
