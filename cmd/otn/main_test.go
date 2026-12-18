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

func TestDropLocalHost(t *testing.T) {
	hosts := []string{"macchiato", "affogato", "piccolo"}
	cases := []struct {
		local string
		want  string
	}{
		{"macchiato", "affogato,piccolo"},
		{"Macchiato.lan", "affogato,piccolo"},
		{"piccolo", "macchiato,affogato"},
		{"", "macchiato,affogato,piccolo"},
	}
	for _, c := range cases {
		got := strings.Join(dropLocalHost(hosts, c.local), ",")
		if got != c.want {
			t.Errorf("dropLocalHost(%v, %q) = %q, want %q", hosts, c.local, got, c.want)
		}
	}
}

func TestBuildRemoteCommand(t *testing.T) {
	if got := buildRemoteCommand(""); got != "exec nvim" {
		t.Fatalf("dashboard command = %q", got)
	}

	cmd := buildRemoteCommand("~/Projects/foo")
	if !strings.Contains(cmd, `cd "$HOME"/'Projects/foo'`) {
		t.Fatalf("command does not cd to target: %s", cmd)
	}
	if !strings.Contains(cmd, `exec nvim "$(basename "$HOME"/'Projects/foo')"`) {
		t.Fatalf("command does not open the file: %s", cmd)
	}
	if !strings.Contains(cmd, `[ -d`) {
		t.Fatalf("command does not distinguish directories: %s", cmd)
	}
}
