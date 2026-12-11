# Design

## Problem

Using Neovim on the homelab from another device currently means:

```sh
ssh rwendell@piccolo
cd ~/Projects/some-project
nvim
```

For a plain `ssh rwendell@piccolo`, Neovim starts in the remote home and shows
the dashboard. The friction is jumping to a specific project or file, not
editing once Neovim is running.

`nvim-otn` is a small launcher for the remote workflow. It deliberately does
not keep sessions alive; when Neovim exits, the SSH session exits.

## Goals

- Open a remote file, directory, or the normal Neovim dashboard with one command.
- Use `~/.ssh/config` as the source of hosts; no separate config file.
- Use the SSH target syntax: `host` or `host:path`, including `user@host`.
- Let the remote Neovim config own the editor, dashboard, file browser, plugins,
  and LSP.
- Pass remote paths through as written; no hidden project root.
- Stay a single Go binary with no daemon and no config file.

## Non-goals

- tmux, abduco, dtach, or any session persistence.
- Project pickers, project lists, shell mode, or local/remote path mapping.
- File sync, SSHFS, or a remote language-server protocol.
- A GUI or browser UI.
- Managing SSH keys, hosts, or authentication.
- A Neovim plugin. This is a launcher; a plugin would only wrap it.

## UX

```
otn                             pick a host, then open Neovim (dashboard)
otn rwendell@piccolo            open Neovim in the remote home
otn rwendell@piccolo:/path      open a remote file or directory
otn rwendell@piccolo:~/path     open a home-relative remote path
otn rwendell@piccolo:path       path relative to the remote home
otn --line N host:path          open a file at a line
```

The default flow with no path is the dashboard: SSH to the host, run `nvim`
with no arguments, and let the remote config show Snacks (or whatever the
config's dashboard is). There is no `cd` in that case.

`host:path` is scp-like. The path is a normal remote path: relative paths start
in the remote home, `~/...` is the home, and `/...` is absolute. `/projects`
and `~/Projects` are different paths because they have different anchors; use
the one you mean. There is no implicit `~/Projects` prefix.

## Architecture

1. Find the host:
   - the first positional (which may be `host:path`);
   - otherwise parse `~/.ssh/config` (including `Include`), show concrete Host
     aliases in `fzf`, and pick one.
2. Split `host:path` if present. No path means the dashboard.
3. Build one remote shell command:
   - no path: `exec nvim`
   - directory: `cd <target> && exec nvim .`
   - file: `cd <dirname> && exec nvim [+line] <basename>`
4. Run `ssh -t <host> <remote command>` with the user's terminal attached.

No state is written. The remote Neovim uses its normal config and plugins, so
the dashboard, file browser, LSP, and formatting are unchanged.

## Configuration

There is no `otn` config file. Hosts, users, ports, keys, `ProxyJump`,
`ControlMaster`, and Tailscale stay in `~/.ssh/config`. The picker is `fzf`; the
remote command is `nvim`.

## Paths

Paths are passed through as written:

| Argument | Remote target |
| --- | --- |
| `host` | remote home, dashboard |
| `host:Projects/foo` | `~/Projects/foo` |
| `host:~/Projects/foo` | `~/Projects/foo` |
| `host:/projects/foo` | `/projects/foo` |

Relative, `~/`, and `/` paths are all valid because they are normal Unix paths,
not different `otn` syntaxes. There is no local path mapping.

## Open questions

- Should the host picker also show hosts from `~/.ssh/known_hosts`? SSH config
  is the explicit list; known_hosts is usually noise.
- Should the launcher set a terminal title or forward clipboard through OSC52?
  The remote Neovim config can own this.
- Should `--mosh` or `--hc` be an option for roaming? Mosh adds scrollback and
  Neovim rendering caveats; keep it out unless real latency/roaming pain shows up.
- Windows: the binary is pure Go, but `fzf`, SSH, and path parsing need testing
  from PowerShell/WSL.
- Should a missing remote path fall back to the home dashboard or fail? Current
  behavior fails with a clear message.
- Should there be a `:Otn` Neovim command that shells out to the binary? That is
  a wrapper, not the core tool.

## Name

Repository: `nvim-otn`. Binary: `otn` (over the network).

The name is unique in the Neovim ecosystem: `hop` is the Hop motion plugin,
`outpost.nvim` is remote machine development, `roam` is associated with
org-roam.nvim, and `trek` is already a binary in Fedora's bsd-games package.

No `otn` command exists on piccolo, macchiato, or redeye, Fedora has no
`/usr/bin/otn`, and there is no `otn` npm package or `otn nvim` project. The
`nvim-` prefix matches tools like `nvim-remote` and `nvim-qt`; the `.nvim`
suffix would imply a Lua plugin loaded inside Neovim.
