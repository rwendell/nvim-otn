package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellQuote(t *testing.T) {
	got := shellQuote("a'b c")
	want := `'a'\''b c'`
	if got != want {
		t.Fatalf("shellQuote = %q, want %q", got, want)
	}
}

func TestRemotePathExpr(t *testing.T) {
	cases := map[string]string{
		"~/Projects/foo":     `"$HOME"/'Projects/foo'`,
		"~/Projects/foo bar": `"$HOME"/'Projects/foo bar'`,
		"/tmp/project":       `'/tmp/project'`,
		"~":                  `"$HOME"`,
	}
	for input, want := range cases {
		if got := remotePathExpr(input); got != want {
			t.Errorf("remotePathExpr(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSplitSSHTarget(t *testing.T) {
	cases := []struct {
		input string
		host  string
		path  string
	}{
		{"rwendell@piccolo:/projects/xyz", "rwendell@piccolo", "/projects/xyz"},
		{"piccolo:~/Projects/foo", "piccolo", "~/Projects/foo"},
		{"piccolo", "piccolo", ""},
		{"piccolo:", "piccolo", ""},
		{"/local/path", "/local/path", ""},
	}
	for _, c := range cases {
		host, path := splitSSHTarget(c.input)
		if host != c.host || path != c.path {
			t.Errorf("splitSSHTarget(%q) = (%q, %q), want (%q, %q)", c.input, host, path, c.host, c.path)
		}
	}
}

func TestSSHHostsFrom(t *testing.T) {
	dir := t.TempDir()
	config := "Include config.local\n\nHost alpha beta\n    HostName alpha.example\n\nHost *.wild\n    HostName wild\n"
	if err := os.WriteFile(filepath.Join(dir, "config"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.local"), []byte("Host gamma\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	hosts, err := sshHostsFrom(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"gamma", "alpha", "beta"}
	if strings.Join(hosts, ",") != strings.Join(want, ",") {
		t.Fatalf("hosts = %v, want %v", hosts, want)
	}
}

func TestResolveTarget(t *testing.T) {
	localRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(localRoot, "proj"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := resolveTarget("~/Projects", localRoot, filepath.Join(localRoot, "proj"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "~/Projects/proj"; got != want {
		t.Fatalf("local path mapped to %q, want %q", got, want)
	}

	got, err = resolveTarget("~/Projects", localRoot, "/var/tmp")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/var/tmp" {
		t.Fatalf("absolute remote path = %q", got)
	}

	got, err = resolveTarget("~/Projects", localRoot, "not-a-local-project")
	if err != nil {
		t.Fatal(err)
	}
	if want := "~/Projects/not-a-local-project"; got != want {
		t.Fatalf("project name = %q, want %q", got, want)
	}
}

func TestBuildRemoteCommand(t *testing.T) {
	if got := buildRemoteCommand("nvim", "", 0, false); got != `exec 'nvim'` {
		t.Fatalf("dashboard command = %q", got)
	}
	if got := buildRemoteCommand("nvim", "", 0, true); got != `exec "$SHELL"` {
		t.Fatalf("shell command = %q", got)
	}

	cmd := buildRemoteCommand("nvim", "~/Projects/foo", 12, false)
	if !strings.Contains(cmd, `cd "$HOME"/'Projects/foo'`) {
		t.Fatalf("command does not cd to target: %s", cmd)
	}
	if !strings.Contains(cmd, `exec 'nvim' +12 "$(basename "$HOME"/'Projects/foo')"`) {
		t.Fatalf("command does not open the line: %s", cmd)
	}
	if !strings.Contains(cmd, `[ -d`) {
		t.Fatalf("command does not distinguish directories: %s", cmd)
	}
}
