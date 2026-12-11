# Design

## Goal

A one-command, zero-state way to open the remote Neovim dashboard or a remote
file/directory from any shell.

```
local terminal ──ssh──▶ sshd ──▶ nvim (remote config, dashboard, plugins)
```

## Non-goals

- Session persistence or reconnects.
- Project pickers, lists, shell mode, or local/remote path mapping.
- File sync, SSHFS, or a remote language-server protocol.
- A browser UI.
- A Neovim plugin. This is a launcher; a plugin would only wrap it.

## UX

```
otn                             pick a host, then open the dashboard
otn rwendell@piccolo            open the dashboard in the remote home
otn rwendell@piccolo:/path      open a remote file or directory
otn --line N host:path          open a file at a line
```

No path means the dashboard, not a project picker: SSH to the host and run
`nvim` with no arguments. The remote config shows Snacks (or whatever its
dashboard is).

## How it works

1. Find the host: the first positional (`host` or `host:path`), or pick a
   concrete alias from `~/.ssh/config`.
2. Split `host:path`. No path means the dashboard.
3. Build one remote shell command:
   - no path: `exec nvim`
   - directory: `cd <path> && exec nvim .`
   - file: `cd <dirname> && exec nvim [+line] <basename>`
4. Run `ssh -t <host> <command>` with the terminal attached.

No state is written, no process is left behind, and the remote Neovim config is
the only source of editor behavior.

## Paths

`host:path` is scp-like. The path is passed through as written:

| Argument | Opens |
| --- | --- |
| `host` | Remote home; dashboard. |
| `host:Projects/site` | `~/Projects/site` |
| `host:~/Projects/site` | `~/Projects/site` |
| `host:/srv/site` | `/srv/site` |

Relative paths start in the remote home; `~/` is the home; `/` is absolute.
There is no hidden `~/Projects` root, so `/projects` and `~/Projects` are
different paths, not two syntaxes for the same thing.

## Hosts

`otn` parses `~/.ssh/config` and follows `Include` files. It keeps concrete
`Host` aliases and skips wildcard patterns. SSH itself resolves users, ports,
keys, `ProxyJump`, `ControlMaster`, and Tailscale. An explicit `user@host` also
works.

## Decisions

- **Dashboard default.** The dashboard already browses projects; a separate
  picker/list is redundant.
- **No config file.** Hosts come from SSH config; the two knobs that remain are
  `--line` and `--version`.
- **No daemon.** The SSH session is the only lifetime; when Neovim exits, the
  process exits.
- **Not a plugin.** The tool must work outside Neovim.

## Open questions

- Should a missing remote path fail or fall back to the dashboard? Current
  behavior is a clear failure.
- Should the launcher set a terminal title or forward clipboard through OSC52?
  The remote Neovim config can own this.
- Should `--mosh` or `--hc` be an option for roaming? Mosh adds scrollback and
  Neovim rendering caveats; keep it out unless latency/roaming becomes a real
  problem.
- Windows: the binary is pure Go, but `fzf`, SSH, and path parsing need testing
  from PowerShell/WSL.
- Should there be a `:Otn` Neovim command that shells out to the binary? That is
  a wrapper, not the core tool.

## Name

Repository: `nvim-otn`. Binary: `otn` (over the network).

`hop` is the Hop motion plugin, `outpost.nvim` is remote machine development,
`roam` is associated with org-roam.nvim, and `trek` is a Fedora bsd-games
binary. `otn` has no Neovim project, no Fedora binary, and no binary on
piccolo/macchiato/redeye. The `nvim-` prefix matches tools like `nvim-remote`
and `nvim-qt`; `.nvim` would imply a Lua plugin.
