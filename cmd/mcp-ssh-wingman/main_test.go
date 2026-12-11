package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_Version(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("run(--version) = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"mcp-ssh-wingman", "commit:", "built:"} {
		if !strings.Contains(out, want) {
			t.Errorf("--version output = %q, want it to contain %q", out, want)
		}
	}
}

func TestRun_Help(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("run(--help) = %d, want 0", code)
	}
	out := stderr.String()
	if !strings.Contains(out, "session") || !strings.Contains(out, "mcp-wingman") {
		t.Errorf("--help output = %q, want it to document -session and its default", out)
	}
}

func TestRun_BadFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--no-such-flag"}, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Errorf("run(--no-such-flag) = %d, want 2", code)
	}
}

func TestRun_ServerStartFailure(t *testing.T) {
	// An empty PATH means tmux cannot be found, so the server fails to start.
	t.Setenv("PATH", t.TempDir())

	var stdout, stderr bytes.Buffer
	if code := run(nil, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Errorf("run() = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "Server error") {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), "Server error")
	}
	if !strings.Contains(stdout.String(), "Failed to setup tmux session") {
		t.Errorf("stdout = %q, want a JSON-RPC error response", stdout.String())
	}
}

func TestRun_ServeUntilEOF(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed, skipping test")
	}
	session := "mcp-wingman-main-test"
	defer exec.Command("tmux", "kill-session", "-t", session).Run()

	req := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n"
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--session", session}, strings.NewReader(req), &stdout, &stderr); code != 0 {
		t.Fatalf("run() = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "read_terminal") {
		t.Errorf("stdout = %q, want tools/list response", stdout.String())
	}
}

// TestBinaryVersionFlag builds the real binary and checks --version end to end.
func TestBinaryVersionFlag(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "mcp-ssh-wingman-test")
	if out, err := exec.Command("go", "build", "-o", binPath, ".").CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %v\n%s", err, out)
	}
	out, err := exec.Command(binPath, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("running --version failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "mcp-ssh-wingman") {
		t.Errorf("--version output = %q", out)
	}
}
