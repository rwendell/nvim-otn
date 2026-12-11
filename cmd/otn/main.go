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
)

const version = "0.2.0"

const (
	defaultRemoteRoot = "~/Projects"
	defaultLocalRoot  = "~/Projects"
	defaultNvim       = "nvim"
	defaultPicker     = "fzf"
)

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

// splitSSHTarget accepts the scp-like host:path form and the plain host form.
// The colon in a Windows drive path is not treated as a host separator.
func splitSSHTarget(value string) (string, string) {
	i := strings.IndexByte(value, ':')
	if i <= 0 || strings.Contains(value[:i], "/") {
		return value, ""
	}
	return value[:i], value[i+1:]
}

func resolveTarget(remoteRoot, localRoot, arg string) (string, error) {
	// Check the local tree first: an existing local path under localRoot wins
	// over the same-looking remote path.
	abs, err := filepath.Abs(expandLocalPath(arg))
	if err == nil {
		if _, statErr := os.Stat(abs); statErr == nil {
			root, err := filepath.Abs(expandLocalPath(localRoot))
			if err == nil {
				rel, err := filepath.Rel(root, abs)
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

func expandSSHPath(value, sshDir string) string {
	if value == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
	}
	if strings.HasPrefix(value, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, value[2:])
		}
	}
	if filepath.IsAbs(value) {
		return value
	}
	return filepath.Join(sshDir, value)
}

// sshHostsFrom reads ~/.ssh-like config files, follows Include directives,
// and returns concrete Host aliases (wildcard patterns are skipped).
func sshHostsFrom(sshDir string) ([]string, error) {
	seenFiles := make(map[string]bool)
	seenHosts := make(map[string]bool)
	var hosts []string

	var read func(string) error
	read = func(file string) error {
		abs, err := filepath.Abs(file)
		if err != nil {
			return err
		}
		if seenFiles[abs] {
			return nil
		}
		seenFiles[abs] = true

		data, err := os.ReadFile(abs)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}

		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			switch strings.ToLower(fields[0]) {
			case "include":
				for _, pattern := range fields[1:] {
					expanded := expandSSHPath(pattern, sshDir)
					matches, _ := filepath.Glob(expanded)
					if len(matches) == 0 {
						matches = []string{expanded}
					}
					for _, match := range matches {
						if err := read(match); err != nil {
							return err
						}
					}
				}
			case "host":
				for _, host := range fields[1:] {
					if strings.ContainsAny(host, "*?!") {
						continue
					}
					if !seenHosts[host] {
						seenHosts[host] = true
						hosts = append(hosts, host)
					}
				}
			}
		}
		return nil
	}

	if err := read(filepath.Join(sshDir, "config")); err != nil {
		return nil, err
	}
	return hosts, nil
}

func sshHosts() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return sshHostsFrom(filepath.Join(home, ".ssh"))
}

func pick(picker string, options []string, prompt string) (string, error) {
	if picker == "" {
		picker = defaultPicker
	}
	cmd := exec.Command(picker, "--prompt", prompt)
	cmd.Stdin = strings.NewReader(strings.Join(options, "\n") + "\n")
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

func sshCommand(host, remoteCommand string) *exec.Cmd {
	return exec.Command("ssh", "-t", host, remoteCommand)
}

func listProjects(host, root string) ([]string, error) {
	cmd := sshCommand(host, "command find "+remotePathExpr(root)+" -mindepth 1 -maxdepth 1 -type d -printf '%f\\n' | sort")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("list projects on %s: %s", host, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("list projects on %s: %w", host, err)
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

func buildRemoteCommand(nvim, target string, line int, shellMode bool) string {
	if target == "" {
		if shellMode {
			return `exec "$SHELL"`
		}
		return fmt.Sprintf("exec %s", shellQuote(nvim))
	}

	p := remotePathExpr(target)
	if shellMode {
		return fmt.Sprintf(`if [ -d %s ]; then cd %s && exec "$SHELL"; elif [ -e %s ]; then cd "$(dirname %s)" && exec "$SHELL"; else echo "otn: not found: %s" >&2; exit 1; fi`,
			p, p, p, p, p)
	}
	lineArg := ""
	if line > 0 {
		lineArg = fmt.Sprintf("+%d ", line)
	}
	nvimCmd := shellQuote(nvim)
	return fmt.Sprintf(`if [ -d %s ]; then cd %s && exec %s .; elif [ -e %s ]; then cd "$(dirname %s)" && exec %s %s"$(basename %s)"; else echo "otn: not found: %s" >&2; exit 1; fi`,
		p, p, nvimCmd, p, p, nvimCmd, lineArg, p, p)
}

func execute(host, remoteCommand string) error {
	cmd := sshCommand(host, remoteCommand)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("ssh %s exited with status %d", host, exit.ExitCode())
		}
		return err
	}
	return nil
}

func run(args []string) error {
	fs := flag.NewFlagSet("otn", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		host        = fs.String("host", "", "SSH host, optionally host:path (otherwise first argument or picker)")
		remoteRoot  = fs.String("remote-root", defaultRemoteRoot, "remote project root")
		localRoot   = fs.String("local-root", defaultLocalRoot, "local root used for path mapping")
		nvim        = fs.String("nvim", defaultNvim, "Neovim command on the remote")
		picker      = fs.String("picker", defaultPicker, "picker command")
		pickProject = fs.Bool("pick", false, "pick a project under remote-root")
		list        = fs.Bool("list", false, "list remote projects and exit")
		shellMode   = fs.Bool("shell", false, "open a shell instead of Neovim")
		line        = fs.Int("line", 0, "line to open in a file")
		showVersion = fs.Bool("version", false, "print version")
	)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: otn [flags] [ssh-host][:path] [project|path]")
		fmt.Fprintln(fs.Output(), "")
		fmt.Fprintln(fs.Output(), "Open Neovim on an SSH host. With no path, Neovim starts in the remote home")
		fmt.Fprintln(fs.Output(), "and shows the dashboard; host:path opens a specific remote file or directory.")
		fmt.Fprintln(fs.Output(), "Hosts come from ~/.ssh/config.")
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
	if *line < 0 {
		return fmt.Errorf("--line must be positive")
	}

	rest := fs.Args()
	var selectedHost, target string
	if *host != "" {
		selectedHost, target = splitSSHTarget(*host)
		if target != "" && len(rest) > 0 {
			return fmt.Errorf("target specified twice")
		}
		if target == "" {
			if len(rest) > 1 {
				return fmt.Errorf("expected at most one project or path")
			}
			if len(rest) == 1 {
				target = rest[0]
			}
		} else if len(rest) > 0 {
			return fmt.Errorf("target specified twice")
		}
	} else if len(rest) > 0 {
		selectedHost, target = splitSSHTarget(rest[0])
		if target == "" {
			if len(rest) > 2 {
				return fmt.Errorf("expected at most one project or path")
			}
			if len(rest) == 2 {
				target = rest[1]
			}
		} else if len(rest) > 1 {
			return fmt.Errorf("target specified twice")
		}
	}

	if selectedHost == "" {
		hosts, err := sshHosts()
		if err != nil {
			return err
		}
		if len(hosts) == 0 {
			return fmt.Errorf("no SSH hosts found in ~/.ssh/config; pass one, e.g. otn rwendell@piccolo")
		}
		selectedHost, err = pick(*picker, hosts, "host> ")
		if err != nil {
			return err
		}
		if selectedHost == "" {
			return nil
		}
	}

	if *list {
		projects, err := listProjects(selectedHost, *remoteRoot)
		if err != nil {
			return err
		}
		for _, project := range projects {
			fmt.Println(project)
		}
		return nil
	}

	if target != "" && *pickProject {
		return fmt.Errorf("--pick cannot be combined with a target")
	}

	if target == "" && *pickProject {
		projects, err := listProjects(selectedHost, *remoteRoot)
		if err != nil {
			return err
		}
		if len(projects) == 0 {
			return fmt.Errorf("no projects under %s on %s", *remoteRoot, selectedHost)
		}
		picked, err := pick(*picker, projects, "project> ")
		if err != nil {
			return err
		}
		if picked == "" {
			return nil
		}
		target = path.Join(*remoteRoot, picked)
	}

	if target != "" {
		var err error
		target, err = resolveTarget(*remoteRoot, *localRoot, target)
		if err != nil {
			return err
		}
	}

	return execute(selectedHost, buildRemoteCommand(*nvim, target, *line, *shellMode))
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "otn:", err)
		os.Exit(1)
	}
}
