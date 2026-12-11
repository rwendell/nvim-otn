# nvim-otn

[![Go Reference](https://pkg.go.dev/badge/github.com/rwendell/nvim-otn.svg)](https://pkg.go.dev/github.com/rwendell/nvim-otn)

`otn` opens Neovim on an SSH host. With no path it opens the dashboard in the
remote home; `host:path` opens a specific file or directory. No config file,
daemon, or session manager.

```sh
otn                                      # pick a host, open the dashboard
otn rwendell@piccolo                     # dashboard in the remote home
otn rwendell@piccolo:~/Projects/site     # open a remote project
```

## Install

```sh
go install github.com/rwendell/nvim-otn/cmd/otn@latest
```

Or build from a clone:

```sh
git clone https://github.com/rwendell/nvim-otn.git
cd nvim-otn
make build
install -m 755 otn ~/.local/bin/otn
```

Requires Go 1.22+, SSH, Neovim on the remote host, and `fzf` for the host
picker.

Without Go, download a release archive and install the binary:

```sh
gh release download --repo rwendell/nvim-otn --pattern 'otn-*-linux-amd64.tar.gz' --dir /tmp/otn
tar -xzf /tmp/otn/otn-*.tar.gz -C /tmp/otn
install -m 755 /tmp/otn/otn ~/.local/bin/otn
```

Windows releases are `.zip`; macOS/Linux are `.tar.gz`.

## Usage

| Command | Result |
| --- | --- |
| `otn` | Pick an SSH host, then open the dashboard. |
| `otn host` | Open the dashboard in the remote home. |
| `otn host:path` | Open a remote file or directory. |
| `otn --version` | Print the version. |

The host is an alias from `~/.ssh/config` or `user@host`.

## Paths

`host:path` uses scp-like syntax. The path is passed through as written:

| Argument | Opens |
| --- | --- |
| `host` | Remote home; dashboard. |
| `host:Projects/site` | `~/Projects/site` |
| `host:~/Projects/site` | `~/Projects/site` |
| `host:/srv/site` | `/srv/site` |

Relative paths start in the remote home, `~/` is the home, and `/` is absolute.
There is no hidden project root.

## Hosts

`otn` reads `~/.ssh/config` and follows `Include` files. Wildcard `Host`
patterns are skipped. With no arguments it shows concrete aliases in `fzf`;
with an explicit host it goes straight to SSH.

## Build

```sh
make build   # ./otn
make test
make install
```

## License

MIT

