package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tangchengxiang666/helpdrift/internal/drift"
)

func TestRenderTextGroupsBothKinds(t *testing.T) {
	rep := drift.Report{
		Drift: true,
		Counts: drift.Counts{
			DocsOnly: 2,
			HelpOnly: 2,
		},
		Issues: []drift.Issue{
			{Command: "root", Kind: drift.KindDocsOnlySub, Name: "explode"},
			{Command: "root", Kind: drift.KindDocsOnlyFlag, Name: "--nope"},
			{Command: "root", Kind: drift.KindHelpOnlySub, Name: "version"},
			{Command: "sync", Kind: drift.KindHelpOnlyFlag, Name: "--dry-run"},
		},
	}
	got := renderText(rep)
	want := `helpdrift: drift detected

root
  documented but missing from help:
    subcommand explode
    --nope
  in help but missing from docs:
    subcommand version

sync
  in help but missing from docs:
    --dry-run

documented-only: 2
help-only: 2
`
	if got != want {
		t.Fatalf("text report\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderJSON(t *testing.T) {
	rep := drift.Report{
		Binary:  "./fakecli",
		Docs:    "README.md",
		Command: "fakecli",
		Drift:   false,
		Issues:  []drift.Issue{},
	}
	got, err := Render(rep, "json")
	if err != nil {
		t.Fatal(err)
	}
	var decoded drift.Report
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Drift || decoded.Command != "fakecli" {
		t.Fatalf("decoded = %#v", decoded)
	}
	if !strings.Contains(got, `"issues": []`) {
		t.Fatalf("empty issues were omitted: %s", got)
	}
}

func TestRenderNoDriftText(t *testing.T) {
	got, err := Render(drift.Report{}, "text")
	if err != nil {
		t.Fatal(err)
	}
	if got != "helpdrift: no drift detected\n" {
		t.Fatalf("got %q", got)
	}
}
