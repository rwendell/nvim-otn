package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var version = "0.4.0"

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

// splitSSHTarget accepts host and host:path. A colon only separates the host
// when the part before it looks like a host (not a path).
func splitSSHTarget(value string) (string, string) {
	i := strings.IndexByte(value, ':')
	if i <= 0 || strings.Contains(value[:i], "/") {
		return value, ""
	}
	return value[:i], value[i+1:]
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

// dropLocalHost removes the current machine from the picker so otn never
// offers to ssh into itself.
func dropLocalHost(hosts []string, local string) []string {
	local = strings.ToLower(strings.TrimSpace(local))
	if i := strings.IndexByte(local, '.'); i >= 0 {
		local = local[:i]
	}
	if local == "" {
		return hosts
	}
	kept := make([]string, 0, len(hosts))
	for _, host := range hosts {
		if strings.ToLower(host) == local {
			continue
		}
		kept = append(kept, host)
	}
	return kept
}

func sshHosts() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	hosts, err := sshHostsFrom(filepath.Join(home, ".ssh"))
	if err != nil {
		return nil, err
	}
	local, _ := os.Hostname()
	return dropLocalHost(hosts, local), nil
}

func pick(picker string, options []string, prompt string) (string, error) {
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

func buildRemoteCommand(target string) string {
	if target == "" {
		return "exec nvim"
	}

	p := remotePathExpr(target)
	return fmt.Sprintf(`if [ -d %s ]; then cd %s && exec nvim .; elif [ -e %s ]; then cd "$(dirname %s)" && exec nvim "$(basename %s)"; else echo "otn: not found: %s" >&2; exit 1; fi`,
		p, p, p, p, p, p)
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
		showVersion = fs.Bool("version", false, "print version")
	)
	fs.Usage = func() {
		out := fs.Output()
		fmt.Fprintln(out, "Usage: otn [flags] [host[:path]]")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Open Neovim on an SSH host. No path opens the dashboard in the")
		fmt.Fprintln(out, "remote home; host:path opens a file or directory.")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Examples:")
		example := func(invocation, desc string) {
			fmt.Fprintf(out, "  %-30s %s\n", invocation, desc)
		}
		example("otn", "pick a host, then open the dashboard")
		example("otn host", "dashboard in the remote home")
		example("otn host:~/Projects/site", "open a remote project")
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Flags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *showVersion {
		fmt.Println(version)
		return nil
	}
	rest := fs.Args()
	if len(rest) > 1 {
		return fmt.Errorf("expected at most one ssh-host[:path]")
	}

	var host, target string
	if len(rest) == 1 {
		host, target = splitSSHTarget(rest[0])
	}
	if host == "" {
		hosts, err := sshHosts()
		if err != nil {
			return err
		}
		if len(hosts) == 0 {
			return fmt.Errorf("no SSH hosts found in ~/.ssh/config; pass one, e.g. otn rwendell@piccolo")
		}
		host, err = pick("fzf", hosts, "host> ")
		if err != nil {
			return err
		}
		if host == "" {
			return nil
		}
	}
	return execute(host, buildRemoteCommand(target))
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "otn:", err)
		os.Exit(1)
	}
}
