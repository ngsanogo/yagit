# yagit

A graphical Git client in your browser. A local daemon serves the UI on
loopback, drives the `git` binary already on your machine, and puts the
commit graph at the center of the screen.

[![CI](https://github.com/ngsanogo/yagit/actions/workflows/ci.yml/badge.svg)](https://github.com/ngsanogo/yagit/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![OSI](https://img.shields.io/badge/OSI-approved-green.svg)](https://opensource.org/licenses/MIT)

**Pre-1.0.** Everything listed below is built and tested; how far the tests
reach depends on the platform. On Linux, CI runs the Go tests, the frontend's
unit tests and the interface end to end in Chromium, then starts the
linux/amd64 binary it built and loads its page. On macOS and Windows it runs
the Go tests only: the interface is not driven in a browser there. Six binaries
are published, amd64 and arm64 for each system. A weekly job installs the
latest release on a Linux, a macOS and a Windows runner and runs its `--help`,
no more than that; the other three (linux/arm64, darwin/amd64 and
windows/arm64, on the runners GitHub hosts today) are cross-compiled without
any of their code being run.

## What you get

- The commit graph as the main object — searchable history, branches, remotes,
  tags, a choice of which refs the picture draws, and how far the tip you are
  on has drifted from any of them
- Stage by file, hunk, or line, with as much context around a hunk as you ask
  for; find in any diff; images drawn side by side; commit and amend; discard
  that names what it destroys
- Merge (squash included), rebase (including interactive), stash, cherry-pick,
  revert, reset, undo, the HEAD reflog, and bisect through to the first bad
  commit
- Conflict resolution in the interface or in your own merge tool, worktrees,
  submodules, LFS pointers named in diffs, and your committer identity set
  from the app
- A confirmation that shows the exact `git` command first, before anything that
  discards work or rewrites commits: discard, reset, amend, rebase, force push,
  deleting a branch, a tag, a stash, a remote or a worktree, aborting an
  operation. "Pull and rebase" is the exception — it runs on the press, like
  every pull — and a log panel shows the commands that actually ran, the last
  five hundred of them

yagit authenticates nothing and never asks for a password: network access and
credentials stay with git and your environment.

## Requirements

- **git** on your PATH — **2.31** or newer (**2.38+** for rebase)
- Linux, macOS, or Windows

## Run from source

Prerequisite: [mise](https://mise.jdx.dev) (`curl https://mise.run | sh`, or
`winget install jdx.mise` on Windows).

```sh
git clone https://github.com/ngsanogo/yagit
cd yagit
./do up
```

`./do` installs the pinned toolchain with mise, starts the stack in the
background, and prints the URL and token (on Windows, `do.cmd dev` runs it in
the foreground). Open that URL and paste the session token on first visit. Treat the
token like a shell on this machine — see [SECURITY.md](SECURITY.md).

By default the daemon may open repositories under your home directory. Set
`YAGIT_ROOT` to narrow that boundary.

Every task and the gates: [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md). How
to contribute: [CONTRIBUTING.md](CONTRIBUTING.md).

## Install from a release

The installers download the binary for this machine, check it against
`SHA256SUMS`, and put a `yagit` launcher on your PATH (usually `~/.local/bin`
on Unix, `%USERPROFILE%\.local\bin` on Windows).

macOS / Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/ngsanogo/yagit/main/scripts/install.sh | sh
```

Windows (PowerShell):

```powershell
powershell -ExecutionPolicy Bypass -c "irm https://raw.githubusercontent.com/ngsanogo/yagit/main/scripts/install.ps1 | iex"
```

Pin a tag with `YAGIT_VERSION=<tag>` before the install command. Then:

```sh
yagit
```

It prints the address to open and the file holding the session token the page
asks for: `~/.local/state/yagit/token` on macOS and Linux (under
`$XDG_STATE_HOME` when that is set), `%LOCALAPPDATA%\yagit\token` on Windows,
or wherever `YAGIT_TOKEN_FILE` says.

A checksum says the bytes arrived intact. It says nothing about where they came
from, and it is published by whoever published the binaries. Every release
binary also carries a Sigstore attestation of the workflow run that built it,
which anyone can check without trusting this repository:

```sh
gh attestation verify yagit-linux-amd64 --repo ngsanogo/yagit
```

## Uninstall

macOS / Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/ngsanogo/yagit/main/scripts/uninstall.sh | sh
```

Windows (PowerShell):

```powershell
powershell -ExecutionPolicy Bypass -c "irm https://raw.githubusercontent.com/ngsanogo/yagit/main/scripts/uninstall.ps1 | iex"
```

Removes the launcher and the binary under `YAGIT_HOME`. The session token is
left where it is; the script prints the path so you can delete it yourself.

## Documentation

| Document | For |
| --- | --- |
| [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) | Install from source, `./do`, toolchain |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | How the pieces fit |
| [docs/API.md](docs/API.md) | HTTP routes |
| [docs/ROADMAP.md](docs/ROADMAP.md) | What each phase landed |
| [SECURITY.md](SECURITY.md) | Threat model and the session token |
| [ACCESSIBILITY.md](ACCESSIBILITY.md) | Accessibility |
| [OPEN_SOURCE_POLICY.md](OPEN_SOURCE_POLICY.md) | OSI-only dependency rules |
| [NOTICE.md](NOTICE.md) | What the binary bundles, under which licences, and trademarks |

## License

[MIT](LICENSE). Copyright (c) 2026 Issa Sanogo and yagit contributors.
Dependencies and the default stack must stay
[OSI-approved](OPEN_SOURCE_POLICY.md).

A release is the binary alone, so the notices travel inside it: yagit's own
licence, then the licence text and copyright notice of every package bundled
into the page (the Inter and JetBrains Mono fonts included) and of the Go code
linked into the daemon. In the interface, **Preferences… → Open-source
notices** opens them; the same document is `/licenses.md` on the address the
daemon serves, behind the session like everything else. [NOTICE.md](NOTICE.md)
says what is bundled.

## Trademarks

Git and the Git logo are either registered trademarks or trademarks of Software
Freedom Conservancy, Inc., corporate home of the Git Project, in the United
States and/or other countries. yagit is an independent project: it is not
affiliated with, sponsored by or endorsed by the Git Project or Software
Freedom Conservancy. It runs the `git` program already installed on your
machine, includes none of Git's source code, and does not use the Git logo.

GitHub, Linux, macOS, Windows and the other product names in this repository
belong to their respective owners and are used only to say what yagit works
with.
