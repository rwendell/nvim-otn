# nvim-otn

`otn` opens Neovim on an SSH host. With no path it starts Neovim in the remote
home directory, so your normal dashboard appears; with a path it jumps straight
to that file or directory. It removes the `ssh host`, `cd`, `nvim` sequence
without a daemon, a multiplexer, or a persistent session.

The command is `otn`; the repository is `nvim-otn`.

## Why

The manual workflow is:

```sh
ssh rwendell@piccolo
cd ~/Projects/nvim-otn
nvim
```

`otn` makes that:

```sh
otn rwendell@piccolo:~/Projects/nvim-otn
```

or, with no path, just:

```sh
otn rwendell@piccolo
```

which lands in the remote home and shows the Snacks dashboard.

## Install

```sh
go install github.com/rwendell/nvim-otn/cmd/otn@latest
```

The repository is private, so set `GOPRIVATE=github.com/rwendell/*` or build
from a clone:

```sh
git clone git@github.com:rwendell/nvim-otn.git
cd nvim-otn
go build -o ~/.local/bin/otn ./cmd/otn
```

Requirements:

- Go 1.22+ to build.
- SSH hosts in `~/.ssh/config`.
- Neovim on the remote host.
- `fzf` locally for the host/project pickers.

## Usage

```sh
otn                                    # pick a host, then open Neovim (dashboard)
otn rwendell@piccolo                   # open Neovim in the remote home
otn rwendell@piccolo:/projects/xyz     # open a remote path
otn piccolo nvim-otn                   # host + project under ~/Projects
otn --host piccolo /path/to/file       # explicit host flag
otn --pick piccolo                     # pick a project under ~/Projects
otn --list piccolo                     # list projects
otn --shell piccolo                    # shell in the remote home
otn --line 42 piccolo:/path/to/file    # open a file at a line
```

Hosts and paths:

- `host` is any SSH target: an alias from `~/.ssh/config` or `user@host`.
- `host:path` uses scp-like syntax. The path can be absolute, `~/...`, or
  relative to the remote home.
- With no path, `otn` runs `nvim` with no arguments in the SSH login directory.
  It does not `cd` anywhere, so your dashboard starts normally.
- A second positional after a plain host is treated as a project under
  `remote_root` (default `~/Projects`).
- Shell globs like `**` are expanded by your local shell and are not remote
  paths; quote them or use a concrete path.

Defaults live in flags instead of a config file:

| Flag | Default |
| --- | --- |
| `--remote-root` | `~/Projects` |
| `--local-root` | `~/Projects` |
| `--nvim` | `nvim` |
| `--picker` | `fzf` |

`--local-root` is used to map an existing local path to the remote project
tree. The remote Neovim config owns the file browser, plugins, LSP, and
formatting; `otn` only chooses the directory or file.

## Why not a Neovim plugin?

`otn` is a launcher, not an editor component. It needs to work from a shell, a
browser-only device, code-server, and cron/scripts. A Neovim plugin would only
wrap this CLI and would require a local Neovim before it could launch a remote
one. A small `:Otn` command could call the binary later, but the CLI is the
source of truth.

## Non-goals

- Session persistence or reconnects.
- File syncing or a mounted filesystem.
- A browser UI. Use code-server, ttyd, or a Neovim web frontend for that.
- Reimplementing SSH. Hosts, keys, `ControlMaster`, `ProxyJump`, and Tailscale
  stay in your SSH config.

See [docs/design.md](docs/design.md) for the design and open questions.

## Status

Early `0.2.0`. Host/path parsing, SSH host discovery, the dashboard default,
project picking, shell mode, and path mapping are covered by unit tests.
