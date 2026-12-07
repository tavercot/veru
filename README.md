# veru

[![Release](https://img.shields.io/github/v/release/tavercot/veru?display_name=tag&style=for-the-badge&logo=github)](https://github.com/tavercot/veru/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/tavercot/veru/ci.yml?branch=main&style=for-the-badge&logo=githubactions&label=CI)](https://github.com/tavercot/veru/actions/workflows/ci.yml)
[![Container image](https://img.shields.io/badge/Docker-GHCR-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://github.com/tavercot/veru/pkgs/container/veru)
[![MIT license](https://img.shields.io/badge/License-MIT-brightgreen?style=for-the-badge)](LICENSE)

A lightweight CLI that calculates semantic versions from Git tags and conventional commits.

## Usage

Run `veru` in a Git checkout. See `veru --help` for all commands and flags.

```sh
veru current                    # Show the current version
veru next                       # Calculate the next stable version
veru prerelease --prerelease rc # Start an RC series
veru prerelease                 # Advance an existing series
```

`veru next` scans commits since the highest semantic version tag reachable from
`HEAD` and applies the highest bump it finds. Without a tag, it starts at `v0.0.0`.

| Commit example | Bump |
| --- | --- |
| `chore: update dependencies` | None |
| `fix: handle empty input` | Patch |
| `feat: add JSON output` | Minor |
| `feat!: change the output format` or a `BREAKING CHANGE:` footer | Major |

Put breaking-change footers in the final block, separated from the body by a
blank line. Keep entries together and indent any continuation lines.

With `v1.3.0-rc.1` tagged and no qualifying commits, `veru next` prints
`v1.3.0` and `veru prerelease` prints `v1.3.0-rc.2`.

In GitHub Actions, set `fetch-depth: 0` when checking out the repository so
`veru` can see the full history and tags.

## Install

Download a binary from [GitHub Releases](https://github.com/tavercot/veru/releases).
Native binaries require Git on your PATH.

To build from a checkout with Go 1.27.3 or later, run `go install .`.

### Docker

```sh
docker run --rm -v "${PWD}:/repo:ro" ghcr.io/tavercot/veru:latest next
```

The image includes Git. To pin a release, drop the leading `v` and replace
`+` with `_` in the image tag. For example, `v1.2.3+build.7` becomes
`1.2.3_build.7`.

## Release

From the commit you want to release, create and push a version tag such as
`v0.1.0`.

```sh
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

The [release workflow](.github/workflows/release.yml) runs the tests, publishes
the archives and checksums to GitHub Releases, and pushes the versioned and
`latest` Docker tags to GHCR.
