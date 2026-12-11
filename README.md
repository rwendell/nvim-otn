# nvim-otn

`otn` opens a remote project in Neovim over SSH. It removes the usual `ssh host`, `cd`, `nvim` sequence without adding a daemon, a multiplexer, or a persistent session. The file browser is whatever your Neovim config uses; oil.nvim and mini.files are both fine.

The command is `otn`; the repository is `nvim-otn`.

## Why

The manual workflow is:

```sh
ssh piccolo
cd ~/Projects/nvim-otn
nvim
```

`otn` makes that:

```sh
otn nvim-otn
```

or, with no arguments, opens a local picker over the projects under the remote `~/Projects`.

## Install

```sh
go install github.com/rwendell/nvim-otn/cmd/otn@latest
```

The repository is private, so set `GOPRIVATE=github.com/rwendell/*` or build from a clone:

```sh
git clone git@github.com:rwendell/nvim-otn.git
cd nvim-otn
go build -o ~/.local/bin/otn ./cmd/otn
```

Requirements:

- Go 1.22+ to build.
- An SSH host in `~/.ssh/config` (the examples use `piccolo`).
- Neovim on the remote host, with the config and plugins you normally use.
- `fzf` locally for the project picker.

## Configure

`~/.config/otn/config.toml`:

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
otn                     # pick a project under remote_root
otn nvim-otn            # open ~/Projects/nvim-otn
otn .                   # map the current local directory under local_root
otn ~/Projects/foo      # remote path
otn --list              # print projects under remote_root
otn --shell nvim-otn    # open a shell in the project instead of Neovim
otn --line 42 ~/Projects/nvim-otn/cmd/otn/main.go  # open a file at a line
otn --no-pick           # open remote_root without the picker
otn --host redeye       # override the configured host
```

Path rules:

- An existing local path under `local_root` is mapped to `remote_root` with the same relative path.
- `/absolute` and `~/path` are remote paths.
- Anything else is treated as a project name under `remote_root`.

The remote command checks that the target exists, then runs Neovim in the directory or opens the file. The exit code and terminal belong to Neovim; when it exits, `otn` exits.

## Non-goals

- Session persistence or reconnects. Use `abduco`, `dtach`, or a Neovim server if you need that.
- File syncing or a mounted filesystem.
- A browser UI. That is [code-server](https://github.com/coder/code-server) or a Neovim web frontend, not this tool.
- Reimplementing SSH. Hosts, keys, `ControlMaster`, and Tailscale stay in your SSH config.

See [docs/design.md](docs/design.md) for the design and open questions.

## Status

Early `0.1.0`. The path mapping, project picker, shell mode, and SSH launch are implemented and covered by unit tests.
