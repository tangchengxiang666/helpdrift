package helptext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const maxHelpBytes = 2 << 20

// Invoke runs binary with args and returns the help text.
// Help is accepted from stdout or, when stdout is empty, from stderr.
// A non-zero exit is still success when the output looks like help.
func Invoke(ctx context.Context, binary string, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = append(os.Environ(), "LANG=C", "LC_ALL=C")
	// A shell script's children keep the pipes open after the shell itself is
	// killed. Put the process in its own group and cancel the whole group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		return nil
	}
	cmd.WaitDelay = 200 * time.Millisecond
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedWriter{buf: &stdout, limit: maxHelpBytes}
	cmd.Stderr = &limitedWriter{buf: &stderr, limit: maxHelpBytes}
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", fmt.Errorf("help command timed out: %w", ctx.Err())
	}
	if stdout.Len() >= maxHelpBytes || stderr.Len() >= maxHelpBytes {
		return "", fmt.Errorf("help output exceeds %d bytes", maxHelpBytes)
	}
	out := chooseHelp(stdout.String(), stderr.String())
	if strings.TrimSpace(out) == "" {
		if err != nil {
			return "", fmt.Errorf("run help: %w", err)
		}
		return "", fmt.Errorf("command produced no help output")
	}
	if err != nil && !looksLikeHelp(out) {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return "", fmt.Errorf("run help: %w: %s", err, msg)
	}
	return out, nil
}

func chooseHelp(stdout, stderr string) string {
	outOK := looksLikeHelp(stdout)
	errOK := looksLikeHelp(stderr)
	switch {
	case outOK:
		return stdout
	case errOK:
		return stderr
	case strings.TrimSpace(stdout) != "":
		return stdout
	default:
		return stderr
	}
}

func looksLikeHelp(s string) bool {
	low := strings.ToLower(s)
	return strings.Contains(low, "usage") || strings.Contains(low, "flags") || strings.Contains(low, "options")
}

type limitedWriter struct {
	buf   *bytes.Buffer
	limit int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	remain := w.limit - w.buf.Len()
	if remain <= 0 {
		return len(p), nil
	}
	if len(p) > remain {
		p = p[:remain]
	}
	_, err := w.buf.Write(p)
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

// Ensure limitedWriter stays an io.Writer even if the method set changes.
var _ io.Writer = (*limitedWriter)(nil)
