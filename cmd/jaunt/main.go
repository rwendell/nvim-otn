package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const version = "0.1.0"

type Config struct {
	Host       string   `toml:"host"`
	RemoteRoot string   `toml:"remote_root"`
	LocalRoot  string   `toml:"local_root"`
	Nvim       string   `toml:"nvim"`
	Picker     string   `toml:"picker"`
	SSHArgs    []string `toml:"ssh_args"`
}

func defaultConfig() Config {
	return Config{
		RemoteRoot: "~/Projects",
		LocalRoot:  "~/Projects",
		Nvim:       "nvim",
		Picker:     "fzf",
	}
}

func configPath(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jaunt", "config.toml"), nil
}

func loadConfig(explicit string) (Config, error) {
	cfg := defaultConfig()
	file, err := configPath(explicit)
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", file, err)
	}
	return cfg, nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// remotePathExpr expands a leading ~ on the remote side without breaking
// spaces in the rest of the path.
func remotePathExpr(value string) string {
	if value == "~" {
		return `"$HOME"`
	}
	if strings.HasPrefix(value, "~/") {
		return `"$HOME"/` + shellQuote(strings.TrimPrefix(value, "~/"))
	}
	return shellQuote(value)
}

func expandLocalPath(value string) string {
	if value == "~" {
		home, err := os.UserHomeDir()
		if err == nil {
			return home
		}
	}
	if strings.HasPrefix(value, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, value[2:])
		}
	}
	return value
}

func resolveTarget(cfg Config, remoteRoot, arg string) (string, error) {
	// Check the local tree first: an existing local path under local_root wins
	// over the same-looking remote path.
	abs, err := filepath.Abs(expandLocalPath(arg))
	if err == nil {
		if _, statErr := os.Stat(abs); statErr == nil {
			localRoot, err := filepath.Abs(expandLocalPath(cfg.LocalRoot))
			if err == nil {
				rel, err := filepath.Rel(localRoot, abs)
				if err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))) {
					return path.Join(remoteRoot, filepath.ToSlash(rel)), nil
				}
			}
		}
	}

	if strings.HasPrefix(arg, "/") || strings.HasPrefix(arg, "~/") || arg == "~" {
		return arg, nil
	}
	return path.Join(remoteRoot, filepath.ToSlash(arg)), nil
}

func sshCommand(cfg Config, remoteCommand string) *exec.Cmd {
	args := append([]string{}, cfg.SSHArgs...)
	args = append(args, "-t", cfg.Host, remoteCommand)
	return exec.Command("ssh", args...)
}

func listProjects(cfg Config, root string) ([]string, error) {
	cmd := sshCommand(cfg, "command find "+remotePathExpr(root)+" -mindepth 1 -maxdepth 1 -type d -printf '%f\\n' | sort")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("list projects: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("list projects: %w", err)
	}
	projects := make([]string, 0)
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		if name := strings.TrimSpace(scanner.Text()); name != "" {
			projects = append(projects, name)
		}
	}
	return projects, nil
}

func pickProject(picker string, projects []string) (string, error) {
	if picker == "" {
		picker = "fzf"
	}
	cmd := exec.Command(picker, "--prompt", "jaunt> ")
	cmd.Stdin = strings.NewReader(strings.Join(projects, "\n") + "\n")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 130 {
			return "", nil
		}
		return "", fmt.Errorf("picker %s: %w", picker, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func buildRemoteCommand(cfg Config, target string, line int, shellMode bool) string {
	p := remotePathExpr(target)
	if shellMode {
		return fmt.Sprintf(`if [ -d %s ]; then cd %s && exec "$SHELL"; elif [ -e %s ]; then cd "$(dirname %s)" && exec "$SHELL"; else echo "jaunt: not found: %s" >&2; exit 1; fi`,
			p, p, p, p, p)
	}
	lineArg := ""
	if line > 0 {
		lineArg = fmt.Sprintf("+%d ", line)
	}
	nvim := shellQuote(cfg.Nvim)
	return fmt.Sprintf(`if [ -d %s ]; then cd %s && exec %s .; elif [ -e %s ]; then cd "$(dirname %s)" && exec %s %s"$(basename %s)"; else echo "jaunt: not found: %s" >&2; exit 1; fi`,
		p, p, nvim, p, p, nvim, lineArg, p, p)
}

func execute(cfg Config, remoteCommand string) error {
	cmd := sshCommand(cfg, remoteCommand)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("ssh exited with status %d", exit.ExitCode())
		}
		return err
	}
	return nil
}

func run(args []string) error {
	fs := flag.NewFlagSet("jaunt", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		host        = fs.String("host", "", "SSH host (default: host from config)")
		configFile  = fs.String("config", "", "config file (default: ~/.config/jaunt/config.toml)")
		list        = fs.Bool("list", false, "list remote projects and exit")
		noPick      = fs.Bool("no-pick", false, "open the remote root instead of picking a project")
		shellMode   = fs.Bool("shell", false, "open a shell instead of Neovim")
		line        = fs.Int("line", 0, "line to open in a file")
		showVersion = fs.Bool("version", false, "print version")
	)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: jaunt [flags] [project|path]")
		fmt.Fprintln(fs.Output(), "")
		fmt.Fprintln(fs.Output(), "Open a remote project in Neovim + oil.nvim over SSH.")
		fmt.Fprintln(fs.Output(), "")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println(version)
		return nil
	}

	cfg, err := loadConfig(*configFile)
	if err != nil {
		return err
	}
	if *host != "" {
		cfg.Host = *host
	}
	if cfg.Host == "" {
		return fmt.Errorf("set host in %s or pass --host", mustConfigPath(*configFile))
	}
	if *line < 0 {
		return fmt.Errorf("--line must be positive")
	}

	rest := fs.Args()
	if len(rest) > 1 {
		return fmt.Errorf("expected at most one project or path")
	}

	if *list {
		projects, err := listProjects(cfg, cfg.RemoteRoot)
		if err != nil {
			return err
		}
		for _, project := range projects {
			fmt.Println(project)
		}
		return nil
	}

	var target string
	if len(rest) == 1 {
		target, err = resolveTarget(cfg, cfg.RemoteRoot, rest[0])
		if err != nil {
			return err
		}
	} else if *noPick {
		target = cfg.RemoteRoot
	} else {
		projects, err := listProjects(cfg, cfg.RemoteRoot)
		if err != nil {
			return err
		}
		if len(projects) == 0 {
			target = cfg.RemoteRoot
		} else {
			picked, err := pickProject(cfg.Picker, projects)
			if err != nil {
				return err
			}
			if picked == "" {
				return nil
			}
			target = path.Join(cfg.RemoteRoot, picked)
		}
	}

	return execute(cfg, buildRemoteCommand(cfg, target, *line, *shellMode))
}

func mustConfigPath(explicit string) string {
	file, err := configPath(explicit)
	if err != nil {
		return "~/.config/jaunt/config.toml"
	}
	return file
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "jaunt:", err)
		os.Exit(1)
	}
}
