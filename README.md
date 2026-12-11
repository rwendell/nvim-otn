# nvim-otn

`otn` opens Neovim on an SSH host. With no path it starts Neovim in the remote
home, so your normal dashboard appears; with a path it jumps straight to that
file or directory. It does not need a daemon, a multiplexer, a config file, or a
persistent session.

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

which lands in the remote home and shows the Snacks dashboard. The dashboard is
also how you browse projects; there is no separate project picker or list.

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
- `fzf` locally for the host picker.

## Usage

```sh
otn                                      # pick a host, then open Neovim (dashboard)
otn rwendell@piccolo                     # dashboard in the remote home
otn rwendell@piccolo:~/Projects/nvim-otn # open a remote path
otn rwendell@piccolo:/projects/xyz       # absolute remote path
otn rwendell@piccolo:Projects/nvim-otn   # path relative to the remote home
otn --line 42 rwendell@piccolo:~/Projects/foo/src/main.go
```

Hosts and paths:

- The host is any SSH target: an alias from `~/.ssh/config` or `user@host`.
- `host:path` is scp-like. The path is passed to the remote shell as written:
  relative paths start in the remote home, `~/...` is the home, and `/...` is
  absolute. There is no hidden `~/Projects` root or local/remote mapping.
- With no path, `otn` runs `nvim` with no arguments and no `cd`, so your
  dashboard starts normally.
- Shell globs like `**` are expanded by your local shell, not the remote one.
  Use a concrete remote path.

## Why not a Neovim plugin?

`otn` is a launcher, not an editor component. It needs to work from a shell, a
browser-only device, code-server, and scripts. A Neovim plugin would only wrap
this CLI and would require a local Neovim before it could launch a remote one.
A small `:Otn` command could call the binary later, but the CLI is the source of
truth.

## Non-goals

- Session persistence or reconnects.
- Project pickers, lists, shell mode, or a hidden project root. The dashboard
  and `ssh` already cover those.
- File syncing or a mounted filesystem.
- A browser UI. Use code-server or a Neovim web frontend for that.
- Reimplementing SSH. Hosts, keys, `ControlMaster`, `ProxyJump`, and Tailscale
  stay in your SSH config.

See [docs/design.md](docs/design.md) for the design and open questions.

## Status

`0.3.0`. Host discovery, `host:path` parsing, the dashboard default, and the
remote command are covered by unit tests.
