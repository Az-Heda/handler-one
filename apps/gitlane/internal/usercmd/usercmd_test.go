package usercmd

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

func varRef(name string) string {
	if runtime.GOOS == "windows" {
		return "%" + name + "%"
	}
	return "$" + name
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		command string
		env     []string
		want    string
		exit    int
	}{
		{"output", "echo hello world", nil, "hello world", 0},
		{"quotes", `echo "a b"`, nil, "a b", 0},
		{"environment", "echo " + varRef("GITLANE_HASH"), []string{"GITLANE_HASH=abc123"}, "abc123", 0},
		{"exit code", "echo bad && exit 3", nil, "bad", 3},
		{"standard error", "echo oops 1>&2", nil, "oops", 0},
	}
	for _, tc := range tests {
		out, err := Run(context.Background(), dir, tc.command, tc.env)
		if !strings.Contains(out, tc.want) {
			t.Errorf("%s: output %q, want %q", tc.name, out, tc.want)
		}
		var ee *exec.ExitError
		code := 0
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if code != tc.exit {
			t.Errorf("%s: exit code %d, want %d", tc.name, code, tc.exit)
		}
	}
}

func TestRunUsesTheFolder(t *testing.T) {
	dir := t.TempDir()
	cmd := "cd"
	if runtime.GOOS != "windows" {
		cmd = "pwd"
	}
	out, err := Run(context.Background(), dir, cmd, nil)
	if err != nil {
		t.Fatal(err)
	}
	base := dir[strings.LastIndexAny(dir, `/\`)+1:]
	if !strings.Contains(out, base) {
		t.Fatalf("output %q does not name %q", out, base)
	}
}

func TestRunCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	wait := "sleep 5"
	if runtime.GOOS == "windows" {
		wait = "ping -n 6 127.0.0.1"
	}
	start := time.Now()
	_, err := Run(ctx, os.TempDir(), wait, nil) // a child can outlive the cancel and hold its folder
	if err == nil || time.Since(start) > 4*time.Second {
		t.Fatalf("the command must stop at the timeout: %v after %v", err, time.Since(start))
	}
}
