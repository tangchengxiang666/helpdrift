package drift

import (
	"testing"

	"github.com/tangchengxiang666/helpdrift/internal/docs"
	"github.com/tangchengxiang666/helpdrift/internal/helptext"
	"github.com/tangchengxiang666/helpdrift/internal/ignorelist"
)

func TestCompareNoDrift(t *testing.T) {
	rep := Compare(sampleInput(fullClaims()))
	if rep.Drift {
		t.Fatalf("unexpected drift: %#v", rep.Issues)
	}
}

func TestCompareDocsOnlyFlag(t *testing.T) {
	claims := fullClaims()
	claims.AddScoped("sync", "--missing")
	rep := Compare(sampleInput(claims))
	assertIssue(t, rep, "sync", KindDocsOnlyFlag, "--missing")
	if rep.Counts.DocsOnly != 1 || rep.Counts.HelpOnly != 0 {
		t.Fatalf("counts = %#v", rep.Counts)
	}
}

func TestCompareHelpOnlyFlag(t *testing.T) {
	claims := fullClaims()
	delete(claims.Scoped["sync"], "--dry-run")
	rep := Compare(sampleInput(claims))
	assertIssue(t, rep, "sync", KindHelpOnlyFlag, "--dry-run")
}

func TestCompareSubcommands(t *testing.T) {
	claims := fullClaims()
	delete(claims.Subcommands, "version")
	claims.AddSub("explode")
	claims.AddScoped("explode", "--now")
	rep := Compare(sampleInput(claims))
	assertIssue(t, rep, "root", KindHelpOnlySub, "version")
	assertIssue(t, rep, "root", KindDocsOnlySub, "explode")
	assertIssue(t, rep, "explode", KindDocsOnlyFlag, "--now")
}

func TestCompareIgnoreSuppressesDrift(t *testing.T) {
	claims := fullClaims()
	delete(claims.Subcommands, "version")
	delete(claims.Scoped["sync"], "--dry-run")
	in := sampleInput(claims)
	in.Ignore = ignorelist.List{
		Flags:       map[string]map[string]struct{}{"*": {"--dry-run": {}}},
		Subcommands: map[string]struct{}{"version": {}},
	}
	rep := Compare(in)
	if rep.Drift {
		t.Fatalf("ignore left drift: %#v", rep.Issues)
	}
}

func TestCompareGlobalFlagDocumentedOnRoot(t *testing.T) {
	claims := fullClaims()
	// --config is not repeated on the subcommand. It is global in help.
	rep := Compare(sampleInput(claims))
	for _, issue := range rep.Issues {
		if issue.Name == "--config" || issue.Name == "--verbose" || issue.Name == "-v" {
			t.Fatalf("global flag reported: %#v", issue)
		}
	}
}

func TestCompareBareFlagCoversEveryCommand(t *testing.T) {
	claims := docs.NewClaims()
	claims.AddSub("sync")
	claims.AddSub("version")
	claims.AddBare("--config")
	claims.AddBare("--verbose")
	claims.AddBare("-v")
	claims.AddBare("--help")
	claims.AddBare("-h")
	claims.AddScoped("sync", "--port")
	claims.AddScoped("sync", "-p")
	claims.AddScoped("sync", "--dry-run")
	rep := Compare(sampleInput(claims))
	if rep.Drift {
		t.Fatalf("bare flags should satisfy help: %#v", rep.Issues)
	}
}

func TestCompareBareFlagMissingFromHelp(t *testing.T) {
	claims := fullClaims()
	claims.AddBare("--nope")
	rep := Compare(sampleInput(claims))
	assertIssue(t, rep, "root", KindDocsOnlyFlag, "--nope")
}

func sampleInput(claims docs.Claims) Input {
	return Input{
		CommandName: "fakecli",
		Claims:      claims,
		Root: helptext.Parsed{
			Local: map[string]struct{}{
				"--config": {}, "--verbose": {}, "-v": {}, "-h": {}, "--help": {},
			},
			Global: map[string]struct{}{},
			Subs:   []string{"sync", "version"},
		},
		Subs: map[string]helptext.Parsed{
			"sync": {
				Local: map[string]struct{}{
					"--port": {}, "-p": {}, "--dry-run": {}, "-h": {}, "--help": {},
				},
				Global: map[string]struct{}{
					"--config": {}, "--verbose": {}, "-v": {},
				},
			},
			"version": {
				Local:  map[string]struct{}{"-h": {}, "--help": {}},
				Global: map[string]struct{}{"--config": {}, "--verbose": {}, "-v": {}},
			},
		},
	}
}

func fullClaims() docs.Claims {
	c := docs.NewClaims()
	c.AddSub("sync")
	c.AddSub("version")
	for _, flag := range []string{"--config", "--verbose", "-v"} {
		c.AddScoped("", flag)
	}
	for _, flag := range []string{"--help", "-h"} {
		c.AddBare(flag)
	}
	for _, flag := range []string{"--port", "-p", "--dry-run"} {
		c.AddScoped("sync", flag)
	}
	return c
}

func assertIssue(t *testing.T, rep Report, command, kind, name string) {
	t.Helper()
	for _, issue := range rep.Issues {
		if issue.Command == command && issue.Kind == kind && issue.Name == name {
			return
		}
	}
	t.Fatalf("missing %s %s %s in %#v", command, kind, name, rep.Issues)
}
