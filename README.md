# nvim-hop

`hop` opens a remote project in Neovim + [oil.nvim](https://github.com/stevearc/oil.nvim) over SSH. It removes the usual `ssh host`, `cd`, `nvim` sequence without adding a daemon, a multiplexer, or a persistent session.

The command is `hop`; the repository is `nvim-hop`.

## Why

The manual workflow is:

```sh
ssh piccolo
cd ~/Projects/nvim-hop
nvim
```

`hop` makes that:

```sh
hop nvim-hop
```

or, with no arguments, opens a local picker over the projects under the remote `~/Projects`.

## Install

```sh
go install github.com/rwendell/nvim-hop/cmd/hop@latest
```

The repository is private, so set `GOPRIVATE=github.com/rwendell/*` or build from a clone:

```sh
git clone git@github.com:rwendell/nvim-hop.git
cd nvim-hop
go build -o ~/.local/bin/hop ./cmd/hop
```

Requirements:

- Go 1.22+ to build.
- An SSH host in `~/.ssh/config` (the examples use `piccolo`).
- Neovim and oil.nvim on the remote host.
- `fzf` locally for the project picker.

## Configure

`~/.config/hop/config.toml`:

```toml
host = "piccolo"
remote_root = "~/Projects"
local_root = "~/Projects"
nvim = "nvim"
picker = "fzf"
```

All keys are optional. `remote_root` is the directory listed by the picker. `local_root` is used to map local paths to remote paths.

## Usage

```sh
hop                     # pick a project under remote_root
hop nvim-hop            # open ~/Projects/nvim-hop
hop .                   # map the current local directory under local_root
hop ~/Projects/foo      # remote path
hop --list              # print projects under remote_root
hop --shell nvim-hop    # open a shell in the project instead of Neovim
hop --line 42 ~/Projects/nvim-hop/cmd/hop/main.go  # open a file at a line
hop --no-pick           # open remote_root without the picker
hop --host redeye       # override the configured host
```

Path rules:

- An existing local path under `local_root` is mapped to `remote_root` with the same relative path.
- `/absolute` and `~/path` are remote paths.
- Anything else is treated as a project name under `remote_root`.

The remote command checks that the target exists, then runs Neovim in the directory or opens the file. The exit code and terminal belong to Neovim; when it exits, `hop` exits.

## Non-goals

- Session persistence or reconnects. Use `abduco`, `dtach`, or a Neovim server if you need that.
- File syncing or a mounted filesystem.
- A browser UI. That is [code-server](https://github.com/coder/code-server) or a Neovim web frontend, not this tool.
- Reimplementing SSH. Hosts, keys, `ControlMaster`, and Tailscale stay in your SSH config.

See [docs/design.md](docs/design.md) for the design and open questions.

## Status

Early `0.1.0`. The path mapping, project picker, shell mode, and SSH launch are implemented and covered by unit tests.
