# yagit — NOTICE

yagit is free software licensed under the **MIT License**, an
[OSI-approved](https://opensource.org/licenses) license.

Copyright (c) 2026 Issa Sanogo and yagit contributors. The full text is in
[`LICENSE`](LICENSE).

## Policy

- The yagit product line does **not** use paid feature locks.
- Features are either available in the open source tree or tracked publicly in
  `docs/ROADMAP.md` as work to implement — not as commercial entitlements.
- Contributions are accepted only under MIT (same terms as the project).
- Do not import code that is not under an OSI-approved license compatible with
  this project’s MIT distribution.
- Dependencies and the official stack are OSI-licensed open source. Licenses
  that are “source available” without being OSI-approved, and proprietary
  components, are not accepted. Full rules:
  [`OPEN_SOURCE_POLICY.md`](OPEN_SOURCE_POLICY.md).

## What a release bundles

A release is one binary per platform and nothing beside it. The binary holds
yagit's own code, the page it serves, and the third-party code below. It does
not hold `git`: yagit runs the one already installed on the machine.

### In the page

The frontend's runtime dependencies, compiled into the page the binary embeds.

| Family | Packages | License |
| ------ | -------- | ------- |
| React | `react`, `react-dom`, `scheduler` | MIT |
| TanStack | `@tanstack/react-query`, `@tanstack/query-core`, `@tanstack/react-virtual`, `@tanstack/virtual-core` | MIT |
| highlight.js | `highlight.js`: its core and one grammar per language | BSD-3-Clause |
| Tailwind CSS | `tailwindcss`: its base stylesheet, written into the page's CSS | MIT |
| Inter, the interface font | `@fontsource-variable/inter` | SIL Open Font License 1.1 |
| JetBrains Mono, the code font | `@fontsource-variable/jetbrains-mono` | SIL Open Font License 1.1 |

Frontend dependencies are declared in `web/package.json` with their lockfile;
each must remain OSI-approved under [`OPEN_SOURCE_POLICY.md`](OPEN_SOURCE_POLICY.md).
The build tools listed there under `devDependencies` are not in the binary,
apart from the Tailwind stylesheet named above.

### In the daemon

| Package | License |
| ------- | ------- |
| The Go runtime and standard library | BSD-3-Clause |
| `github.com/fsnotify/fsnotify` | BSD-3-Clause |
| `golang.org/x/sys` | BSD-3-Clause |

## Where the license texts are

Inside the binary, because a release is the binary alone and these licenses
ask for their notice in every copy. The daemon serves one document at
`/licenses.md`, behind the session like every other path, and the interface
links to it from **Preferences… → Open-source notices**. It holds, in order:

1. yagit's own license, read from [`LICENSE`](LICENSE) when the page is built.
2. Each package of the first table with its version, its copyright notice and
   its license text, read at build time from the package's own license file
   (`web/vite.licenses.ts`). The two font packages carry the copyright notices
   of the Inter and JetBrains Mono projects with the full text of the SIL Open
   Font License. The build fails when a bundled package has no license file.
3. The copyright notices and license texts of the second table
   (`internal/assets/third_party_go.md`); a test fails when `go.mod` requires
   a module that file does not name.

The tables above name what to expect. The document in the binary is the list
that counts: `./do test release` reads it back from the built binary and fails
when it names a package this file does not.

## Trademarks

Git and the Git logo are either registered trademarks or trademarks of Software
Freedom Conservancy, Inc., corporate home of the Git Project, in the United
States and/or other countries. yagit is an independent project: it is not
affiliated with, sponsored by or endorsed by the Git Project or Software
Freedom Conservancy. It runs the `git` program already installed on the
machine, includes none of Git's source code, and does not use the Git logo.

GitHub, Linux, macOS, Windows and the other product names in this repository
belong to their respective owners. They are used only to say what yagit works
with, and no affiliation or endorsement is implied.

## Copyright

Copyright notices appearing in source files remain those of their respective
authors and contributors. Preserve them when you modify or redistribute the
software, as required by the MIT License.
