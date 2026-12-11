# License policy

yagit is MIT, and everything it **ships and builds with** is open source under
an [OSI-approved](https://opensource.org/licenses) license. This file says what
that rule covers, what it does not, and how a dependency gets in.

It is a rule of the project, applied in review. It describes how the project
chooses what it depends on; it is not legal advice, and it promises nothing
about a third party's code beyond the license that code is published under.

## Scope

**Covered: what yagit ships and what it is built with.** The release binaries
and everything compiled into them — yagit's own code, the Go modules, the
frontend packages, the fonts — and the dependencies and tools the repository
declares to build, test and lint them, in `go.mod`, `web/package.json` and
`mise.toml`.

**Not covered: hosted services that analyse the code.** CI runs on GitHub
Actions, and two analysis services read the repository there: CodeQL
(`.github/workflows/security.yml`) and SonarCloud (its GitHub App, configured
by `.sonarcloud.properties`). They are services the project uses, run by their
vendors under their own terms. They are not components of yagit: nothing of
theirs is compiled into a binary, shipped in a release, or needed to build,
test or run the product from a checkout. The rules below are not a statement
about their licenses.

## Rules (MUST)

1. **Product license** — yagit itself is **MIT** only.
2. **Dependencies** — libraries we vendor, bundle, or require at build/runtime
   MUST be under an OSI-approved license compatible with MIT distribution of
   this project.
3. **No source-available licenses** — do **not** add code or recommended
   servers under non-OSI “open” licenses, including (non-exhaustive):
   **SSPL**, **BSL**, **SUL**, **Fair Source**, **Commons Clause**,
   **Elastic License**, **Server Side Public License**, proprietary SDKs,
   or “free for non-commercial / evaluation only” terms.
4. **No paid feature locks** in our code — capabilities are open or on the
   public roadmap (`docs/ROADMAP.md`).
5. **Refuse to guess** — if a license is unclear, treat it as **blocked** until
   verified against https://opensource.org/licenses.

## Allowed exception — interoperability

Driving the operator's own **git** binary, credential helpers, SSH agent, and
GPG agent is the product's purpose. Those tools stay on the machine; yagit does
not redistribute them. Connecting **to** a proprietary system the operator
already runs is allowed **only** via an **OSI-licensed** path we ship. We do
**not** redistribute proprietary servers or drivers with non-OSI EULAs.

## Official default stack (OSI)

| Piece     | Choice                                    | License            |
| --------- | ----------------------------------------- | ------------------ |
| App       | yagit                                     | MIT                |
| Language  | Go (toolchain pinned in `mise.toml`)      | BSD-3-Clause       |
| UI        | React, Vite (see `web/package.json`)      | MIT                |
| Types     | TypeScript (pinned in `web/package.json`) | Apache-2.0         |
| Toolchain | mise                                      | MIT                |
| VCS       | The operator's `git` on PATH              | GPL-2.0 (upstream) |

**Prefer** free, redistributable tooling — not a proprietary desktop runtime as
a **requirement**. Documented alternatives are fine.

## Explicitly out of the default path

| Product / pattern                                | Why                                                 |
| ------------------------------------------------ | --------------------------------------------------- |
| Non-OSI “community” editions under SSPL or BSL   | Not OSI-approved                                    |
| Proprietary SDKs or commercial “Pro” libraries   | Proprietary                                         |
| License servers, phone-home entitlement checks   | Paid-lock pattern                                   |
| Telemetry on by default                          | Privacy; SDKs must be OSI and **opt-in** if present |

## How to add a dependency or stack piece

1. Confirm the license is on the [OSI list](https://opensource.org/licenses).
2. Confirm MIT-compatible redistribution for anything we ship in binaries or
   release assets.
3. Prefer well-known permissive (MIT, Apache-2.0, BSD) licenses.
4. Document the license next to the component (`NOTICE.md`, or this file).
5. If unclear: **do not add it**. Open an issue and wait.

Track removals or replacements in `docs/ROADMAP.md` when a dependency fails
this policy.
