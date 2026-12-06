package helptext

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestInvokeReadsStdoutHelp(t *testing.T) {
	bin := copyFakeCLI(t)
	out, err := Invoke(context.Background(), bin, "--help")
	if err != nil {
		t.Fatal(err)
	}
	parsed := Parse(out, "fakecli")
	if _, ok := parsed.Local["--config"]; !ok {
		t.Fatalf("stdout help not parsed: %s", out)
	}
	if !hasSub(parsed.Subs, "sync") {
		t.Fatalf("subs = %v", parsed.Subs)
	}
}

func TestInvokeReadsStderrHelp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "stderrcli")
	script := "#!/bin/sh\ncat >&2 <<'EOF'\nUsage:\n  stderrcli [options]\n\nOptions:\n  --debug\nEOF\nexit 1\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := Invoke(context.Background(), path, "--help")
	if err != nil {
		t.Fatal(err)
	}
	parsed := Parse(out, "stderrcli")
	if _, ok := parsed.Local["--debug"]; !ok {
		t.Fatalf("stderr help not parsed: %s", out)
	}
}

func TestInvokeTimeout(t *testing.T) {
	bin := copyFakeCLI(t)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := Invoke(ctx, bin, "__sleep")
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestInvokeRejectsEmptyFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "badcli")
	script := "#!/bin/sh\necho nope >&2\nexit 2\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Invoke(context.Background(), path, "--help"); err == nil {
		t.Fatal("expected error")
	}
}

func copyFakeCLI(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	src := filepath.Join(filepath.Dir(file), "..", "..", "testdata", "fakecli", "fakecli")
	body, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "fakecli")
	if err := os.WriteFile(dest, body, 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

func hasSub(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
