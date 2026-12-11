# Design

## Problem

Using Neovim on the homelab from another device currently means:

```sh
ssh rwendell@piccolo
cd ~/Projects/some-project
nvim
```

For a plain `ssh rwendell@piccolo`, Neovim starts in the remote home and shows
the dashboard. The friction is selecting a project or file, not editing once
Neovim is running. The alternative — running Neovim locally and editing remote
files — loses the server-side toolchain and requires a file-sharing layer.

`nvim-otn` is a small launcher for the remote workflow. It deliberately does
not keep sessions alive; when Neovim exits, the SSH session exits.

## Goals

- Open a remote file, directory, or the normal Neovim dashboard with one command.
- Use `~/.ssh/config` as the source of hosts; no separate host config.
- Use the SSH target syntax: `host` or `host:path`, including `user@host`.
- Let the remote Neovim config own the editor, file browser, plugins, and LSP.
- Map local project paths to the equivalent remote path when useful.
- Keep the project picker opt-in, not the default.
- Stay a single Go binary with no daemon and no config file.

## Non-goals

- tmux, abduco, dtach, or any session persistence.
- File sync, SSHFS, or a remote language-server protocol.
- A GUI or browser UI.
- Managing SSH keys, hosts, or authentication.
- Replacing your file browser. The remote Neovim config owns that.
- A Neovim plugin. This is a launcher; a plugin would only wrap it.

## UX

```
otn                             pick a host, then open Neovim (dashboard)
otn rwendell@piccolo            open Neovim in the remote home
otn rwendell@piccolo:/path      open a remote file or directory
otn piccolo nvim-otn            project under remote_root
otn --host piccolo:/path        explicit host flag
otn --pick piccolo              pick a project under remote_root
otn --list piccolo              print projects
otn --shell piccolo             shell in the remote home
otn --line N piccolo:/path      open a file at a line
```

The default flow with no path is the dashboard: SSH to the host, run `nvim`
with no arguments, and let the remote config show Snacks (or whatever the
config's dashboard is). There is no `cd` in that case.

`host:path` is scp-like. The path can be absolute, `~/...`, or relative to the
remote home. A second positional after a plain host is treated as a project
under `remote_root` (default `~/Projects`).

The project picker lists immediate child directories of `remote_root` over SSH,
feeds them to local `fzf`, and opens the chosen directory with `nvim .`.

## Architecture

1. Find the host:
   - `--host`, or the first positional (which may be `host:path`);
   - otherwise parse `~/.ssh/config` (including `Include`), show concrete Host
     aliases in `fzf`, and pick one.
2. Split `host:path` if present. No path means the dashboard.
3. If `--pick`, list and choose a project under `remote_root`.
4. Resolve a path:
   - remote path if it starts with `/` or `~/`;
   - local path under `local_root` mapped to `remote_root`;
   - otherwise a project name under `remote_root`.
5. Build one remote shell command:
   - no path: `exec nvim`
   - directory: `cd <target> && exec nvim .`
   - file: `cd <dirname> && exec nvim [+line] <basename>`
   - `--shell`: `exec "$SHELL"` or the same `cd`, then `exec "$SHELL"`
6. Run `ssh -t <host> <remote command>` with the user's terminal attached.

No state is written. The remote Neovim uses its normal config and plugins, so
the file browser, LSP, and formatting are unchanged.

## Configuration

There is no `otn` config file. Defaults are flags:

| Flag | Default |
| --- | --- |
| `--remote-root` | `~/Projects` |
| `--local-root` | `~/Projects` |
| `--nvim` | `nvim` |
| `--picker` | `fzf` |

Hosts, users, ports, keys, `ProxyJump`, `ControlMaster`, and Tailscale stay in
`~/.ssh/config`. `otn` only discovers the `Host` aliases and lets SSH resolve
the rest.

## Path mapping

`local_root` and `remote_root` default to `~/Projects`. A local path is mapped
only when it is at or below `local_root`; otherwise the argument is treated as
a remote path or project name. This avoids guessing where an arbitrary local
file lives on the server.

Examples with both roots set to `~/Projects`:

| Argument | Remote target |
| --- | --- |
| `~/Projects/foo` | `~/Projects/foo` |
| `~/Projects/foo/src/main.go` | `~/Projects/foo/src/main.go` |
| `/tmp/x` | `/tmp/x` (absolute paths are remote) |
| `foo` (no local match) | `~/Projects/foo` |

## Open questions

- Should the host picker also show hosts from `~/.ssh/known_hosts`? SSH config
  is the explicit list; known_hosts is usually noise.
- Should per-host roots exist? Currently the roots are global flags.
- Should the launcher set a terminal title or forward clipboard through OSC52?
  The remote Neovim config can own this.
- Should `--mosh` or `--hc` be an option for roaming? Mosh adds scrollback and
  Neovim rendering caveats; keep it out unless real latency/roaming pain shows up.
- Windows: the binary is pure Go, but `fzf`, SSH, and path mapping need testing
  from PowerShell/WSL.
- Should a missing remote path fall back to `remote_root` or fail? Current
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
