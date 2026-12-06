package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/tangchengxiang666/helpdrift/internal/docs"
	"github.com/tangchengxiang666/helpdrift/internal/drift"
	"github.com/tangchengxiang666/helpdrift/internal/helptext"
	"github.com/tangchengxiang666/helpdrift/internal/ignorelist"
	"github.com/tangchengxiang666/helpdrift/internal/report"
)

var subNameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

type options struct {
	binary      string
	docs        string
	ignore      string
	format      string
	commandName string
	timeout     time.Duration
}

func newCheck(stdout, stderr io.Writer) *cobra.Command {
	opt := options{format: "text", timeout: 5 * time.Second}
	cmd := &cobra.Command{
		Use:           "check",
		Short:         "Compare Markdown docs with a binary's --help output",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validate(&opt); err != nil {
				return err
			}
			rep, err := Check(context.Background(), opt)
			if err != nil && !errors.Is(err, drift.ErrDrift) {
				return err
			}
			text, rerr := report.Render(rep, opt.format)
			if rerr != nil {
				return rerr
			}
			fmt.Fprint(cmd.OutOrStdout(), text)
			return err
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&opt.binary, "binary", "b", "", "path to the CLI binary to inspect")
	flags.StringVarP(&opt.docs, "docs", "d", "", "Markdown file or directory to read")
	flags.StringVarP(&opt.ignore, "ignore", "i", "", "ignore file")
	flags.StringVar(&opt.format, "format", "text", "output format: text or json")
	flags.StringVar(&opt.commandName, "command-name", "", "command name expected in the docs")
	flags.DurationVar(&opt.timeout, "timeout", 5*time.Second, "timeout for each help invocation")
	_ = cmd.MarkFlagRequired("binary")
	_ = cmd.MarkFlagRequired("docs")
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	return cmd
}

func validate(opt *options) error {
	opt.format = strings.ToLower(strings.TrimSpace(opt.format))
	if opt.format != "text" && opt.format != "json" {
		return fmt.Errorf("format must be text or json")
	}
	if opt.timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	return nil
}

// Check loads docs and help text and compares them.
func Check(ctx context.Context, opt options) (drift.Report, error) {
	binary, err := resolveBinary(opt.binary)
	if err != nil {
		return drift.Report{}, err
	}
	command := strings.TrimSpace(opt.commandName)
	if command == "" {
		command = defaultCommandName(binary)
	}
	if command == "" || strings.ContainsAny(command, " \t/") {
		return drift.Report{}, fmt.Errorf("invalid command name %q", command)
	}

	claims, err := loadDocs(opt.docs, command)
	if err != nil {
		return drift.Report{}, err
	}
	ign, err := loadIgnore(opt.ignore)
	if err != nil {
		return drift.Report{}, err
	}

	rootOut, err := runHelp(ctx, opt.timeout, binary)
	if err != nil {
		return drift.Report{}, fmt.Errorf("root help: %w", err)
	}
	root := helptext.Parse(rootOut, command)

	subs := map[string]helptext.Parsed{}
	for _, name := range root.Subs {
		if ign.SkipsSub(name) || !subNameRe.MatchString(name) {
			continue
		}
		out, err := runHelp(ctx, opt.timeout, binary, name)
		if err != nil {
			return drift.Report{}, fmt.Errorf("%s help: %w", name, err)
		}
		subs[name] = helptext.Parse(out, command)
	}

	rep := drift.Compare(drift.Input{
		CommandName: command,
		Root:        root,
		Subs:        subs,
		Claims:      claims,
		Ignore:      ign,
	})
	rep.Binary = opt.binary
	rep.Docs = opt.docs
	rep.Command = command
	if rep.Drift {
		return rep, drift.ErrDrift
	}
	return rep, nil
}

func runHelp(ctx context.Context, timeout time.Duration, binary string, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	argv := append(append([]string{}, args...), "--help")
	return helptext.Invoke(cctx, binary, argv...)
}

func resolveBinary(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("binary path is required")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("binary %q: %w", path, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("binary %q is a directory", path)
	}
	return path, nil
}

func defaultCommandName(binary string) string {
	base := filepath.Base(binary)
	return strings.TrimSuffix(base, ".exe")
}

func loadIgnore(path string) (ignorelist.List, error) {
	if path == "" {
		return ignorelist.List{}, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return ignorelist.List{}, fmt.Errorf("ignore file: %w", err)
	}
	list, err := ignorelist.Parse(string(body))
	if err != nil {
		return ignorelist.List{}, fmt.Errorf("ignore file: %w", err)
	}
	return list, nil
}

func loadDocs(path, command string) (docs.Claims, error) {
	files, err := markdownFiles(path)
	if err != nil {
		return docs.Claims{}, err
	}
	claims := docs.NewClaims()
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			return docs.Claims{}, fmt.Errorf("read %s: %w", file, err)
		}
		claims.Merge(docs.Extract(string(body), command))
	}
	return claims, nil
}

func markdownFiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("docs %q: %w", path, err)
	}
	if !info.IsDir() {
		return []string{path}, nil
	}
	var files []string
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != path && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") {
			return nil
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".md", ".markdown":
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("docs %q: %w", path, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Markdown files under %s", path)
	}
	sort.Strings(files)
	return files, nil
}
