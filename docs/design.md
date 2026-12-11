# Design

## Problem

Using Neovim on the homelab from another device currently means:

```sh
ssh piccolo
cd ~/Projects/some-project
nvim
```

Your file browser handles navigation once Neovim is running, but the connection, project selection, and path mapping are manual. The alternative — running Neovim locally and editing remote files — loses the server-side toolchain and requires a file-sharing layer.

`nvim-otn` is a small launcher for the first workflow. It deliberately does not keep sessions alive; when Neovim exits, the SSH session exits.

## Goals

- Open a remote directory or file in Neovim with one command.
- Reuse the existing `~/.ssh/config` host aliases and Tailscale/SSH setup.
- Let the remote Neovim config own the editor; the launcher only chooses the directory.
- Map local project paths to the equivalent remote path.
- List and pick remote projects with `fzf`.
- Stay a single Go binary with no daemon.

## Non-goals

- tmux, abduco, dtach, or any session persistence.
- File sync, SSHFS, or a remote language-server protocol.
- A GUI or browser UI.
- Managing SSH keys, hosts, or authentication.
- Replacing your file browser. The remote Neovim config owns that.

## UX

```
otn                      pick a project under remote_root
otn PROJECT              open remote_root/PROJECT
otn .                    map the current local directory to the remote
otn ~/path               remote path
otn --list               print projects
otn --shell PROJECT      shell in the project directory
otn --line N PATH        open a file at a line
otn --host NAME          override the SSH host
otn --no-pick            open remote_root without a picker
```

The default flow is the picker. It lists immediate child directories of `remote_root` over SSH, feeds them to local `fzf`, and launches Neovim in the chosen directory. If the remote directory has no projects, it opens the root.

## Architecture

1. Load `~/.config/otn/config.toml`.
2. Resolve the target:
   - remote path if it starts with `/` or `~/`;
   - local path under `local_root` mapped to `remote_root`;
   - otherwise a project name under `remote_root`.
3. If no target and the picker is enabled, list remote directories and pick one.
4. Build one remote shell command:
   - directory: `cd <target> && exec nvim .`
   - file: `cd <dirname> && exec nvim [+line] <basename>`
   - `--shell`: same `cd`, then `exec "$SHELL"`
5. Run `ssh -t <host> <remote command>` with the user's terminal attached.

No state is written except the binary and config. The remote Neovim uses its normal config and plugins, so the file browser, LSP, and formatting are unchanged.

## Path mapping

`local_root` and `remote_root` default to `~/Projects`. A local path is mapped only when it is at or below `local_root`; otherwise the argument is treated as a remote path or project name. This avoids guessing where an arbitrary local file lives on the server.

Examples with both roots set to `~/Projects`:

| Argument | Remote target |
| --- | --- |
| `~/Projects/foo` | `~/Projects/foo` |
| `~/Projects/foo/src/main.go` | `~/Projects/foo/src/main.go` |
| `/tmp/x` | `/tmp/x` (absolute paths are remote) |
| `foo` (no local match) | `~/Projects/foo` |

## Open questions

- Should `--list`/the picker use `zoxide` on the remote instead of `find`? `find` is dependency-free; zoxide would rank projects by use.
- Should there be per-host config (`[hosts.piccolo]`) for different roots? Currently one host/root pair.
- Should the launcher set a terminal title or forward clipboard through OSC52? The remote Neovim config can own this.
- Should `--mosh` or `--hc` be an option for roaming? That would trade the “no persistence” rule for better network behavior; keep them as explicit future options.
- Windows: the binary is pure Go, but `fzf`, SSH, and path mapping need testing from PowerShell/WSL.
- Should a missing remote path fall back to `remote_root` or fail? Current behavior fails with a clear message.

## Name

Repository: `nvim-otn`. Binary: `otn` (over the network).

The name is unique in the Neovim ecosystem: `hop` is the Hop motion plugin,
`outpost.nvim` is remote machine development, `roam` is associated with
org-roam.nvim, and `trek` is already a binary in Fedora's bsd-games package.

No `otn` command exists on piccolo, macchiato, or redeye, Fedora has no
`/usr/bin/otn`, and there is no `otn` npm package or `otn nvim` project. The
`nvim-` prefix matches tools like `nvim-remote` and `nvim-qt`; the `.nvim`
suffix would imply a Lua plugin loaded inside Neovim.
