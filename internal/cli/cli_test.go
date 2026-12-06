package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tangchengxiang666/helpdrift/internal/docs"
	"github.com/tangchengxiang666/helpdrift/internal/drift"
	"github.com/tangchengxiang666/helpdrift/internal/helptext"
	"github.com/tangchengxiang666/helpdrift/internal/ignorelist"
	"github.com/tangchengxiang666/helpdrift/internal/report"
)

func TestNoDrift(t *testing.T) {
	code, stdout, stderr := runFixture(t, filepath.Join("nodrift", "README.md"), "")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "no drift detected") {
		t.Fatalf("stdout %s", stdout)
	}
}

func TestDocsOnlyFlag(t *testing.T) {
	code, stdout, stderr := runFixture(t, filepath.Join("docsonly", "README.md"), "")
	if code != 1 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "documented but missing from help:") || !strings.Contains(stdout, "--missing") {
		t.Fatalf("stdout %s", stdout)
	}
}

func TestHelpOnlyFlag(t *testing.T) {
	code, stdout, stderr := runFixture(t, filepath.Join("helponly", "README.md"), "")
	if code != 1 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "in help but missing from docs:") || !strings.Contains(stdout, "--dry-run") {
		t.Fatalf("stdout %s", stdout)
	}
}

func TestSubcommandDrift(t *testing.T) {
	code, stdout, stderr := runFixture(t, filepath.Join("subcommands", "README.md"), "")
	if code != 1 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "subcommand version") {
		t.Fatalf("stdout %s", stdout)
	}
}

func TestIgnoreList(t *testing.T) {
	code, stdout, stderr := runFixture(t, filepath.Join("ignore", "README.md"), filepath.Join(repoRoot(t), "testdata", "ignore", "ignore.txt"))
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "no drift detected") {
		t.Fatalf("stdout %s", stdout)
	}
}

func TestJSONReport(t *testing.T) {
	code, stdout, stderr := runFixture(t, filepath.Join("docsonly", "README.md"), "", "--format", "json")
	if code != 1 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
	var rep drift.Report
	if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.Drift || rep.Command != "fakecli" {
		t.Fatalf("report %#v", rep)
	}
	found := false
	for _, issue := range rep.Issues {
		if issue.Kind == drift.KindDocsOnlyFlag && issue.Name == "--missing" && issue.Command == "sync" {
			found = true
		}
	}
	if !found {
		t.Fatalf("issues %#v", rep.Issues)
	}
}

func TestDocsDirectory(t *testing.T) {
	code, stdout, stderr := runFixture(t, "docsdir", "")
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q stdout %s", code, stderr, stdout)
	}
}

func TestUsageErrors(t *testing.T) {
	bin := copyFake(t)
	var stdout, stderr bytes.Buffer
	if code := RunWith([]string{"check", "--docs", "README.md"}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing binary exit %d %s %s", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := RunWith([]string{"check", "--binary", bin, "--docs", filepath.Join(t.TempDir(), "missing.md")}, &stdout, &stderr); code != 2 {
		t.Fatalf("missing docs exit %d %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	docs := filepath.Join(repoRoot(t), "testdata", "nodrift", "README.md")
	if code := RunWith([]string{"check", "--binary", bin, "--docs", docs, "--format", "yaml"}, &stdout, &stderr); code != 2 {
		t.Fatalf("bad format exit %d %s", code, stderr.String())
	}
}

func TestProjectREADMEsMatchHelp(t *testing.T) {
	rootText := commandHelp(t, "--help")
	checkText := commandHelp(t, "check", "--help")
	root := helptext.Parse(rootText, "helpdrift")
	check := helptext.Parse(checkText, "helpdrift")
	if _, ok := root.Local["--version"]; !ok || !hasName(root.Subs, "check") {
		t.Fatalf("unexpected root help\n%s\nparsed local=%v subs=%v global=%v", rootText, root.Local, root.Subs, root.Global)
	}
	for _, flag := range []string{"--binary", "-b", "--docs", "-d", "--ignore", "-i", "--format", "--command-name", "--timeout", "--help", "-h"} {
		if _, ok := check.Local[flag]; !ok {
			t.Fatalf("check help missing %s\n%s\nlocal=%v global=%v", flag, checkText, check.Local, check.Global)
		}
	}
	body, err := os.ReadFile(filepath.Join(repoRoot(t), ".helpdriftignore"))
	if err != nil {
		t.Fatal(err)
	}
	ign, err := ignorelist.Parse(string(body))
	if err != nil {
		t.Fatal(err)
	}
	subs := map[string]helptext.Parsed{}
	for _, name := range root.Subs {
		if ign.SkipsSub(name) {
			continue
		}
		if name == "check" {
			subs[name] = check
			continue
		}
		subs[name] = helptext.Parse(commandHelp(t, name, "--help"), "helpdrift")
	}
	for _, name := range []string{"README.md", "README.zh-CN.md"} {
		text, err := os.ReadFile(filepath.Join(repoRoot(t), name))
		if err != nil {
			t.Fatal(err)
		}
		rep := drift.Compare(drift.Input{
			CommandName: "helpdrift",
			Root:        root,
			Subs:        subs,
			Claims:      docs.Extract(string(text), "helpdrift"),
			Ignore:      ign,
		})
		if rep.Drift {
			rendered, _ := report.Render(rep, "text")
			t.Fatalf("%s\n%s", name, rendered)
		}
	}
}

func runFixture(t *testing.T, docs string, ignore string, extra ...string) (int, string, string) {
	t.Helper()
	bin := copyFake(t)
	args := []string{"check", "--binary", bin, "--docs", filepath.Join(repoRoot(t), "testdata", docs)}
	if ignore != "" {
		args = append(args, "--ignore", ignore)
	}
	args = append(args, extra...)
	var stdout, stderr bytes.Buffer
	code := RunWith(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func commandHelp(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := RunWith(args, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d args %v\nstdout:\n%s\nstderr:\n%s", code, args, stdout.String(), stderr.String())
	}
	if strings.TrimSpace(stdout.String()) == "" {
		t.Fatalf("empty help stderr=%s", stderr.String())
	}
	return stdout.String()
}

func copyFake(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "fakecli", "fakecli"))
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "fakecli")
	if err := os.WriteFile(dest, body, 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func hasName(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
