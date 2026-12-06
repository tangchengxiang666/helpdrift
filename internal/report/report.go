// Package report renders a drift report as text or JSON.
package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tangchengxiang666/helpdrift/internal/drift"
)

// Render returns the report in format ("text" or "json"), including a trailing newline.
func Render(rep drift.Report, format string) (string, error) {
	if rep.Issues == nil {
		rep.Issues = []drift.Issue{}
	}
	switch strings.ToLower(format) {
	case "json":
		buf, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return "", err
		}
		return string(buf) + "\n", nil
	case "text", "":
		return renderText(rep), nil
	default:
		return "", fmt.Errorf("format must be text or json")
	}
}

func renderText(rep drift.Report) string {
	if !rep.Drift {
		return "helpdrift: no drift detected\n"
	}
	var b strings.Builder
	b.WriteString("helpdrift: drift detected\n")
	current := ""
	side := ""
	started := false
	for _, issue := range rep.Issues {
		if !started || issue.Command != current {
			b.WriteByte('\n')
			fmt.Fprintf(&b, "%s\n", issue.Command)
			current = issue.Command
			side = ""
			started = true
		}
		next := "docs"
		if strings.HasPrefix(issue.Kind, "help_only") {
			next = "help"
		}
		if next != side {
			if next == "docs" {
				b.WriteString("  documented but missing from help:\n")
			} else {
				b.WriteString("  in help but missing from docs:\n")
			}
			side = next
		}
		fmt.Fprintf(&b, "    %s\n", itemName(issue))
	}
	fmt.Fprintf(&b, "\ndocumented-only: %d\nhelp-only: %d\n", rep.Counts.DocsOnly, rep.Counts.HelpOnly)
	return b.String()
}

func itemName(issue drift.Issue) string {
	if strings.HasSuffix(issue.Kind, "subcommand") {
		return "subcommand " + issue.Name
	}
	return issue.Name
}
