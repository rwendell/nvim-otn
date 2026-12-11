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

func TestResolveTarget(t *testing.T) {
	localRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(localRoot, "proj"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	cfg.LocalRoot = localRoot
	cfg.RemoteRoot = "~/Projects"

	got, err := resolveTarget(cfg, cfg.RemoteRoot, filepath.Join(localRoot, "proj"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "~/Projects/proj"; got != want {
		t.Fatalf("local path mapped to %q, want %q", got, want)
	}

	got, err = resolveTarget(cfg, cfg.RemoteRoot, "/var/tmp")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/var/tmp" {
		t.Fatalf("absolute remote path = %q", got)
	}

	got, err = resolveTarget(cfg, cfg.RemoteRoot, "not-a-local-project")
	if err != nil {
		t.Fatal(err)
	}
	if want := "~/Projects/not-a-local-project"; got != want {
		t.Fatalf("project name = %q, want %q", got, want)
	}
}

func TestBuildRemoteCommand(t *testing.T) {
	cfg := defaultConfig()
	cfg.Nvim = "nvim"
	cmd := buildRemoteCommand(cfg, "~/Projects/foo", 12, false)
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

func TestLoadConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	content := `host = "test-host"
remote_root = "/srv/projects"
local_root = "/home/me/projects"
nvim = "nvim"
`
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(file)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "test-host" || cfg.RemoteRoot != "/srv/projects" || cfg.LocalRoot != "/home/me/projects" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
