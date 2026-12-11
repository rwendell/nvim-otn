# nvim-otn

`otn` is a tiny SSH launcher for Neovim. It opens the remote dashboard, or a
specific remote file or directory, using the Neovim config already on that host.
No daemon, no config file, no session manager.

```sh
otn                                      # pick a host, open the dashboard
otn rwendell@piccolo                     # dashboard in the remote home
otn rwendell@piccolo:~/Projects/site     # open a remote project
otn --line 42 rwendell@piccolo:~/src/x.go
```

## Install

```sh
go install github.com/rwendell/nvim-otn/cmd/otn@latest
```

The repository is private, so set `GOPRIVATE=github.com/rwendell/*` or build
from a clone:

```sh
git clone git@github.com:rwendell/nvim-otn.git
cd nvim-otn
make build
install -m 755 otn ~/.local/bin/otn
```

Requirements: Go 1.22+ to build, SSH, Neovim on the remote host, and `fzf` for
the host picker.

## Usage

| Command | Result |
| --- | --- |
| `otn` | Pick an SSH host, then open the dashboard. |
| `otn host` | Open the dashboard in the remote home. |
| `otn host:path` | Open a remote file or directory. |
| `otn --line N host:path` | Open a file at a line. |
| `otn --version` | Print the version. |

The host is any SSH target: an alias from `~/.ssh/config`, or `user@host`.

## Paths

`host:path` uses scp-like syntax. The path is passed to the remote shell as
written, so normal Unix rules apply:

| Argument | Opens |
| --- | --- |
| `host` | Remote home; dashboard. |
| `host:Projects/site` | `~/Projects/site` |
| `host:~/Projects/site` | `~/Projects/site` |
| `host:/srv/site` | `/srv/site` |

There is no hidden project root. `/projects` and `~/Projects` are different
paths because they start at different places; use the one you mean.

## Hosts

`otn` reads `~/.ssh/config` and follows `Include` files. Wildcard `Host` patterns
are skipped, so only concrete aliases appear in the picker. With no arguments,
`otn` shows the aliases in `fzf`; with an explicit host, it goes straight to
SSH.

SSH keeps ownership of users, ports, keys, `ProxyJump`, `ControlMaster`, and
Tailscale.

## Why not a Neovim plugin?

`otn` is a launcher, not an editor component. It needs to work from a shell, a
browser-only device, code-server, and scripts. A plugin would only wrap this CLI
and would require a local Neovim before it could launch a remote one.

## Non-goals

- Session persistence or reconnects.
- Project pickers, lists, shell mode, or a hidden project root.
- File sync, SSHFS, or a browser UI.
- Reimplementing SSH.

The remote Neovim config owns the dashboard, file browser, plugins, LSP, and
formatting. See [docs/design.md](docs/design.md) for the design notes.

## Development

```sh
make build   # ./otn
make test
make install
```

## Status

`0.3.0`. Host discovery, `host:path` parsing, the dashboard default, and the
remote command are covered by unit tests.
