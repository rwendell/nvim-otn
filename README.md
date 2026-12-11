# nvim-jaunt

`jaunt` opens a remote project in Neovim + [oil.nvim](https://github.com/stevearc/oil.nvim) over SSH. It removes the usual `ssh host`, `cd`, `nvim` sequence without adding a daemon, a multiplexer, or a persistent session.

The command is `jaunt`; the repository is `nvim-jaunt`.

## Why

The manual workflow is:

```sh
ssh piccolo
cd ~/Projects/nvim-jaunt
nvim
```

`jaunt` makes that:

```sh
jaunt nvim-jaunt
```

or, with no arguments, opens a local picker over the projects under the remote `~/Projects`.

## Install

```sh
go install github.com/rwendell/nvim-jaunt/cmd/jaunt@latest
```

The repository is private, so set `GOPRIVATE=github.com/rwendell/*` or build from a clone:

```sh
git clone git@github.com:rwendell/nvim-jaunt.git
cd nvim-jaunt
go build -o ~/.local/bin/jaunt ./cmd/jaunt
```

Requirements:

- Go 1.22+ to build.
- An SSH host in `~/.ssh/config` (the examples use `piccolo`).
- Neovim and oil.nvim on the remote host.
- `fzf` locally for the project picker.

## Configure

`~/.config/jaunt/config.toml`:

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
jaunt                     # pick a project under remote_root
jaunt nvim-jaunt            # open ~/Projects/nvim-jaunt
jaunt .                   # map the current local directory under local_root
jaunt ~/Projects/foo      # remote path
jaunt --list              # print projects under remote_root
jaunt --shell nvim-jaunt    # open a shell in the project instead of Neovim
jaunt --line 42 ~/Projects/nvim-jaunt/cmd/jaunt/main.go  # open a file at a line
jaunt --no-pick           # open remote_root without the picker
jaunt --host redeye       # override the configured host
```

Path rules:

- An existing local path under `local_root` is mapped to `remote_root` with the same relative path.
- `/absolute` and `~/path` are remote paths.
- Anything else is treated as a project name under `remote_root`.

The remote command checks that the target exists, then runs Neovim in the directory or opens the file. The exit code and terminal belong to Neovim; when it exits, `jaunt` exits.

## Non-goals

- Session persistence or reconnects. Use `abduco`, `dtach`, or a Neovim server if you need that.
- File syncing or a mounted filesystem.
- A browser UI. That is [code-server](https://github.com/coder/code-server) or a Neovim web frontend, not this tool.
- Reimplementing SSH. Hosts, keys, `ControlMaster`, and Tailscale stay in your SSH config.

See [docs/design.md](docs/design.md) for the design and open questions.

## Status

Early `0.1.0`. The path mapping, project picker, shell mode, and SSH launch are implemented and covered by unit tests.
