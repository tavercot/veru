# veru

A lightweight CLI for determining semantic versions from Git tags and conventional commits.

## Install

Install Go 1.27.3 or later and make sure Git is available on your PATH. Run the
following command from a checkout of this repository.

```sh
go install .
```

Add your Go binary directory to your PATH to run `veru` from other repositories.
Go uses `GOBIN` when set and otherwise installs to the `bin` directory under
`GOPATH`.

## Usage

Run `veru` from a Git working tree with at least one commit.

| Command | Result |
| --- | --- |
| `veru current` | Print the highest semantic version among tags reachable from `HEAD`. |
| `veru next` | Calculate the next version from commits after the selected tag. |
| `veru major` | Increment the major component and reset minor and patch to zero. |
| `veru minor` | Increment the minor component and reset patch to zero. |
| `veru patch` | Increment the patch component, or promote a prerelease to its corresponding stable version. |

veru accepts tags such as `v1.2.3` and `1.2.3`. If no reachable tag contains a
valid semantic version, it starts at `0.0.0` and `next` examines the history
reachable from `HEAD`.

`next` chooses the highest bump requested by any commit in the range. A breaking
change marked by `!` in the header or a `BREAKING CHANGE:` or
`BREAKING-CHANGE:` footer requests a major bump. A `feat:` commit requests a
minor bump, and a `fix:` commit requests a patch bump. Commit types are matched
case-insensitively. If no commit requests a bump, `next` prints the current version.

For example, with `v1.2.3` tagged and a subsequent `feat: add JSON output`
commit, `veru next` prints `v1.3.0`. Use `veru next --tag-prefix=` to print
`1.3.0`. The flag affects output only. All commands print versions without
creating tags.

## Development

```sh
go test ./...
golangci-lint run
```

Use a [golangci-lint v2 release with Go 1.27 support](https://golangci-lint.run/docs/welcome/install/local/).
The Git integration tests use temporary repositories.

### Build release archives locally

With [GoReleaser v2](https://goreleaser.com/getting-started/install/oss/)
installed, run the following from the repository root.

```sh
goreleaser check
goreleaser release --snapshot --clean
```

The snapshot writes binaries, archives, and SHA-256 checksums to `dist/`.
It builds for Linux, macOS, and Windows on amd64 and arm64. Windows archives
use ZIP, and Linux and macOS archives use `tar.gz`. The snapshot runs locally
and requires no release tag. The `--clean` flag replaces previous output in
`dist/`.
