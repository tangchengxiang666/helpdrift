// Package cli is the cobra front end for helpdrift.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/tangchengxiang666/helpdrift/internal/drift"
)

// Version is the helpdrift release printed by --version.
const Version = "0.1.0"

// Run executes the CLI with arguments and the process standard streams.
// It returns the process exit code: 0 no drift, 1 drift, 2 usage or runtime error.
func Run(args []string) int {
	return RunWith(args, os.Stdout, os.Stderr)
}

// RunWith is Run with explicit writers, used by tests.
func RunWith(args []string, stdout, stderr io.Writer) int {
	root := newRoot(stdout, stderr)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return 0
	}
	if isDrift(err) {
		return 1
	}
	fmt.Fprintf(stderr, "helpdrift: %s\n", err)
	return 2
}

func isDrift(err error) bool {
	return errors.Is(err, drift.ErrDrift)
}

func newRoot(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:   "helpdrift",
		Short: "Detect drift between Markdown docs and a CLI's --help output",
		Long: `helpdrift compares subcommands and flags in Markdown docs with the help text a CLI binary prints.

It runs the binary with --help, then runs each direct subcommand with --help, and reports two kinds of drift: documented but missing from help, and present in help but missing from docs.

helpdrift is a CI gate. It does not rewrite docs, generate man pages, or lint links.`,
		Version:           Version,
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{
			// Keep the default completion command. Projects that do not
			// document it can name it in the ignore file.
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(newCheck(stdout, stderr))
	return root
}
