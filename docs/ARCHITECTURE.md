# Architecture

yagit is a local daemon plus a web interface: a single Go binary with the
frontend embedded, driving the `git` binary in subprocesses, serving a React
application on the loopback.

This document is the reference for how it is built and why. It describes the
architecture as built, and where a choice had a serious alternative, why. Phase 12 recorded what the planned phases deferred;
further work is not numbered in [ROADMAP.md](ROADMAP.md).

## Principles

These are not decoration. Each one translates into a rule a reviewer can check,
and each one has been cashed out somewhere in the code. The headings are
aphorisms from [PEP 20, “The Zen of Python”](https://peps.python.org/pep-0020/)
by Tim Peters, a text in the public domain; two of them are shortened here.

**Beautiful is better than ugly.** An explicit design system comes before any
screen: type scale, spacing scale, palette, radii, shadows, easing curves. No
magic value inside a component. The commit graph is the main object on screen;
everything else gives way to it.

**Explicit is better than implicit.** Before a command that discards work or
rewrites commits — a discard, a reset, an amend, a rebase, a force push, a
branch, tag, stash, remote or worktree deleted, an operation aborted — yagit
shows the exact command and asks, and the confirmation *names what will be
lost*. Three commands run on the press, without that question, and they are
written down here so the rule is not read as wider than it is: “Pull and
rebase” replays the local commits as every pull runs, under a label that says
so; every fetch passes `--prune`, which drops the remote-tracking branches
whose branch is gone from the remote; and `git worktree prune` forgets the
worktrees whose directory no longer exists. A log panel shows the git commands
actually executed, the last five hundred at most — a user should be able to
learn git by watching yagit work.

**Simple is better than complex. Complex is better than complicated.** Graph
lane assignment is intrinsically complex, so it gets its own isolated, tested
module. Nothing else is, and nothing else may pretend to be.

**Flat is better than nested.** Maximum UI navigation depth: 2. No dialog inside
a dialog. In code, a flat package structure; needing a third level of nesting
means the split is wrong.

**Sparse is better than dense.** The usual mistake in this category of tool is
density — every pane filled, nothing given room. Every view here has one main
object and breathes around it.

**Readability counts.** No clever one-liners. A long clear name beats a short
cryptic one.

**Errors should never pass silently.** No empty `catch`, no `_ = err`. When a
git command fails, the interface shows the exit code, the raw stderr, and the
exact command — never "Something went wrong". Silencing an error requires a
comment explaining why. `errcheck` runs with `check-blank`, so this is enforced
by machine, not by memory.

**In the face of ambiguity, refuse the temptation to guess.** Conflict state,
detached HEAD, interrupted rebase, diverged upstream: yagit describes the state
and offers named actions. It never chooses on the user's behalf.

**There should be one obvious way to do it.** One action, one path in the UI. No
button duplicating a context-menu entry "for discoverability". The same rule
applies to the tooling: every project command is a mise task (`./do <task>`),
and tool versions are defined once, in `mise.toml`.

**If the implementation is hard to explain, it's a bad idea.** If a module
cannot be explained in three sentences in its header doc, it gets rewritten.

**Namespaces are one honking great idea.** Clean module boundaries, one
direction of dependency.

## Layers

Read downwards. Every dependency points down the list, and none points back up.

```
web       the React frontend               → api, over HTTP
api       routes, authentication, errors   → history, repo, git, watch, edit
history   the assigned history, held       → graph, repo, git
graph     lane assignment, pure            → git
repo      open repositories, the boundary  → git
watch     the git directories, watched     → fsnotify, nothing of yagit's
edit      work-tree files, read and written → nothing
git       exec and parsing                 → nothing else in the project
session   the token, minted and checked    → nothing; used by cmd/yagit
protect   owner-only lockdown for secrets  → nothing; used by cmd/yagit
```

`internal/git` knows nothing about HTTP; `internal/api` never spawns a
subprocess; `internal/graph` knows a SHA and a list of parents and nothing
else.

| Package | Responsibility |
| --- | --- |
| `cmd/yagit` | Wiring only: configuration, token, lifecycle. |
| `internal/git` | Runs `git`, parses its machine-readable output. The project's only subprocess boundary. |
| `internal/repo` | Open repositories, and the check that a path is allowed. |
| `internal/graph` | Lane assignment: a pure function from commits to columns and lines. |
| `internal/watch` | Each open repository's git directories, watched: the common one, and a linked worktree's own beside it. Depends on fsnotify and on nothing of yagit's. |
| `internal/history` | Each open repository's assigned history, held between requests. |
| `internal/edit` | Work-tree files, read and written. The only place the daemon opens the user's own files, and it runs no git. |
| `internal/api` | HTTP surface, authentication, error shape. |
| `internal/assets` | The built frontend, embedded through `//go:embed`. |
| `internal/session` | The session token: minted and checked in one place, for the daemon and for `./do`. |
| `internal/publicurl` | The address a reverse proxy serves yagit at, checked and turned into the origin a browser presents. |
| `internal/protect` | Owner-only lockdown for secrets — chmod on Unix, an explicit ACL on Windows. |
| `web/src/design` | Tokens and the design system showcase. |
| `web/src/components` | Base components. |
| `web/src/app` | The workbench: tabs, the history, the graph, the references. |
| `web/e2e` | Playwright end-to-end tests, and the fixtures they build. |

## Stack

- **Backend**: Go. One binary, frontend embedded through `embed.FS`.
- **Frontend**: React, TypeScript, Vite, Tailwind — the utilities generated
  from `tokens.css`, which stays the single source of every visual value.
- **Graph**: assigned in Go, drawn in SVG for the visible window only, one
  `<path>` per column. Not canvas: the list is virtualised, so the graph never
  holds more nodes than the rows beside it, and SVG takes
  `var(--color-lane-N)` directly.
- **Diffs**: no editor component. The daemon parses the patch into hunks and
  lines, and the browser draws that list and lets lines be chosen out of it.
  Embedding a code editor was weighed and set aside, for two reasons of fit
  rather than of quality: every colour here is an OKLCH token, and an editor
  that takes its theme as hex values cannot be given them; and an editor's
  merge view accepts changes into a *document*, while every action here carries
  the patch's own fingerprint back. Colour comes from highlight.js, one grammar
  chunk per language, read back from its markup into ranges so a line stays
  React elements beside the marks of a word diff and of a find; its six roles
  are tokens like every other colour.
- **Server state**: TanStack Query, one key per page of commits, invalidated by
  the event stream. TanStack Virtual for the rows.
- **Routing**: none. Two paths, read once from `window.location.pathname`: the
  workbench and the design system showcase. What survives a reload is
  `localStorage`, not a URL.
- **Updates**: one server-sent event stream for the whole session, never one per
  repository.
- **git**: the `git` binary in a subprocess. No go-git, no libgit2. yagit shows
  the commands it runs, and those commands have to be ones a user can paste into
  their own terminal.
- **File watching**: fsnotify, over a bounded set of paths per repository.

## The git layer

`exec.Command` with arguments as an array, never a string handed to a shell.
Machine-readable formats throughout:

- History:
  `git log HEAD --topo-order --decorate=short --pretty=format:'%H%x00%P%x00%an%x00%aI%x00%s%x00%D%x00%x0a' --`
  `HEAD` is the revision the interface asks for first — what is checked out —
  and `--all` takes its place when every ref is chosen instead.
  The NUL separators and the NUL-then-newline terminator are not optional:
  without them, multi-line commit messages break the parser. NUL is the byte
  git refuses in every field — 0x01, which this format used at first, it does
  not, and a subject reading `Revert "add \x01 handling"` split one commit
  into two.
- Working directory:
  `git status --porcelain=v2 --branch --untracked-files=all -z`
  `--untracked-files=all` because git otherwise collapses an untracked
  directory into one `sub/` entry, and a panel offering to stage `sub/` can
  neither show what is inside it nor leave a file out. A rename spends TWO
  NUL-terminated records — the entry, then the path it came from — and reading
  the first without the second shifts every field after it: every following
  file would carry the wrong path, silently.
- Diffs, on three sides: `git diff --cached` for HEAD against the index, `git
  diff` for the index against the work tree, and `git diff --no-index --
  /dev/null <path>` for a file git has never seen. The last one exits 1 when
  the files differ, which is the case it exists for, so 1 is listed as a
  success code rather than checked for afterwards.
- One commit:
  `git log -1 --decorate=short --pretty=format:'%H%x00%P%x00%an%x00%aI%x00%cn%x00%cI%x00%D%x00%G?%x00%GS%x00%B'`
  — `%G?` and `%GS` are git's own verdict on the signature and who made it —
  and then `git show --format= --patch`. Two reads rather than one, because
  `git show` prints the message and the patch together and telling where one
  ends means either trusting a message not to look like a diff — it can — or
  choosing a separator a message could contain. A merge takes
  `-m --first-parent`: it has one answer per parent, git prints none of them
  by default, and the payload says which one is being shown.
- Refs:
  `git for-each-ref --sort=version:refname --format='%(refname)%00%(objectname)%00%(*objectname)%00%(upstream)%00%(upstream:track)'`
  `--sort=version:refname` so release tags and version-like branch names are
  in version order rather than lexicographic (which puts v0.10.0 before
  v0.9.0). The tags are then read backwards, newest first, and the `tag:`
  decorations `%D` prints on a row are put in that same order, so the sidebar
  and the badges agree. yagit compares no version itself: the order is the
  one git answered, `versionsort.suffix` included. A descending sort on the
  whole namespace would reverse ordinary branches too. `%(*objectname)` is not
  optional either: for an annotated tag `%(objectname)` is the tag object, not
  the commit it points at, and the badge would attach to an object absent from
  the graph.
- Rewriting a range from a plan:
  `git rebase --interactive --no-autosquash --no-autostash --no-rebase-merges --no-update-refs -- <base>`
  The four pins are the plain rebase's four, for the same reasons, and
  `--no-autosquash` matters more here: with the setting on git rewrites the
  todo list it was given, promoting any commit whose subject begins `fixup!`
  into an instruction the user never wrote. `--no-ff` is deliberately absent —
  there it makes "every commit is written again" true, here it would rewrite
  the commits the plan left alone, so git fast-forwards over the untouched
  bottom of the plan and those commits keep their hashes.

  The todo list is the input that is not in the argument list. git obtains it
  by running `GIT_SEQUENCE_EDITOR` over a file it has written, so yagit writes
  the list itself and points that variable at its own executable with a private
  flag — the one program certain to exist wherever the daemon runs. `GIT_EDITOR` is
  pointed at the same executable under a flag whose whole behaviour is to
  refuse and exit non-zero, so a step that asked for a commit message fails at
  once instead of committing one nobody read. Leaving it unset was the first
  answer and is not portable: git says "Terminal is dumb, but EDITOR unset" on
  Linux and macOS, and on Windows opens an editor from its own bundled
  environment that waits for a terminal it has not got.
- Checking out: `git switch --no-guess -- <branch>`, or `git switch --detach --
  <commit-ish>` for everything that is not a local branch. `git checkout` is
  not used and the difference is not cosmetic: `git checkout main` switches
  branch unless a file called `main` exists, where it silently restores that
  file over the user's work instead — same command, same exit code, a different
  operation. `--no-guess` refuses the other silent one, where a name matching a
  remote-tracking branch creates a local branch and sets its upstream from a
  request that named neither.

- Merging: `git merge --ff-only -- refs/heads/<branch>`, or
  `git merge --no-ff --no-edit -m "Merge branch 'x' into main" --
  refs/heads/x` where a commit is recorded. Never a bare `git merge`, which
  reads `merge.ff`; never a short name, which git resolves through `refs/tags`
  before `refs/heads`; never git's own message, which is composed from the name
  as it was given and from `merge.log`. All three are one rule — what runs is
  what the confirmation showed — and the last one is
  why `shellQuote` has a second quoting style: a message with `'x'` inside it
  has to stay a sentence on the confirmation that shows it.

Updates are pushed to the frontend over SSE, debounced at 100 ms, ignoring
`.git/index.lock` — which appears and vanishes around every write, yagit's own
included.

A command that writes outlives the browser that asked for it. Every request
context is cancelled the moment a client disconnects, and a reload during a
merge — the most likely moment for one, because the button has been spinning
while git runs a hook — would otherwise SIGKILL git halfway and leave a
half-written merge and an `index.lock` behind. The write routes run under
`context.WithoutCancel`, so the deadline is the command's own timeout and
nothing else; the reads keep the request's context, because nobody is left to
want them.

Every execution — success or failure — is handed to an observer. That is what
feeds the command log panel, and it is why the panel cannot drift out of sync
with what actually ran.

## Lane assignment

An isolated, pure, tested module — `internal/graph`. In the daemon rather than
in the browser, and that is forced: a commit's column follows from every commit
above it, and the browser only ever holds a window.

Commits are walked in topological order against an array of active columns,
each holding the SHA it is waiting for:

- A commit's column is the leftmost one waiting for it, otherwise the leftmost
  free one.
- Then free **every other** column that was waiting for that same SHA. This is
  branch convergence. Omitting it leaves phantom columns open across hundreds
  of rows, and it is the bug that makes most implementations unreadable.
- The first parent continues the commit's column, which is what keeps a branch
  on one colour for its whole length. Each additional parent takes a column
  already waiting for it if one exists, otherwise the leftmost free one.
- A root commit frees its column.
- A line whose two ends are more than `Reach` (32) rows apart is **cut**,
  unless it is the first parent of a commit in column 0. If another line is
  already running to the same parent it joins that one, which costs no column;
  otherwise it keeps its column for two rows past the child and is given one
  again three rows above the parent, and holds nothing in between.

The answer is a column per commit and one **edge** per (commit, parent) pair:
from a dot, down a single column, to another dot. Not the segments crossing
each row, which is the same picture written per row and is quadratic: a
hundred thousand rows each crossed by a few hundred lines is tens of millions
of segments, gigabytes once written out, where the same history is little more
than a hundred thousand edges, a few megabytes.

A window of that answer is not a scan of it. The edges are ordered by the row
each line leaves, so the lines starting inside a window are two binary searches
away — but a line entering the window from above and leaving below it starts
nowhere near either bound, and no ordering by one end will find it. Assignment
records those once, for the top of every 256 rows, and a window is the two
searches plus that list. On a clone of git's own repository — some eighty-five
thousand commits with every ref walked — the last page is answered in a few
microseconds through that index and in a few hundred by reading every edge:
about two orders of magnitude, on the maintainer's machine and not a figure to
hold the project to. `BenchmarkCrossingAPage` in `internal/graph/real_test.go`
measures both on any repository it is pointed at, and its comment gives the
command.

Links are drawn as Bézier curves, in SVG, for the visible window only. The per-column palette is stable
over time: a branch does not change colour as you scroll.

A cut line is two edges with the same two rows, `leaving` and `arriving`,
each drawn a row and a half long with an arrow pointing at the other. The cut
is what makes real histories drawable. A line holds its column for its whole
length, so the width of the picture is how many lines run side by side, and in
a repository that merges pull requests a branch forked long before it was
merged runs from its last commit down to its fork point beside every other
such branch. Before lines were cut, the main branch of git's own repository
needed some 280 columns — `git log --graph` printed about 160 over the same
order, for the same reason. Cut, that repository needs 13 with every ref
walked: `TestARealHistory` in `internal/graph/real_test.go` prints the width
of any repository it is pointed at, and its comment gives the command. The
width drawn whole is the half this tree no longer measures, since `Reach` is a
constant. A line nobody could follow across several screens becomes an arrow
saying where it goes. Column 0 is exempt because it is the trunk the reader
follows from the top, and measured on that history cutting it saved no column
at all.

The arrow keeps a row and a half of clear column beyond it, which is why a cut
end holds its column for two rows and not one: a dot right under an arrow reads
as the commit it points at.

Which refs are drawn is also a choice on screen, defaulting to what is checked
out. Past a bound the interface still says the history is too wide, with the
number, rather than drawing a picture that leaves branches out.

## Staging part of a file

`git add` takes whole paths. Anything finer has to be expressed as a patch and
handed to `git apply`, and building that patch is the one place in this project
where a bug produces no error at all: a patch with a miscounted range applies
cleanly and stages a file nobody asked for.

`internal/git/patch.go` is that builder, and it is pure, fuzzed, and written
once for both directions. The direction is which side of the diff the patch
will be applied against, and it decides how an UNSELECTED line is written:

|  | applied forward, onto the old side | applied reversed, onto the new side |
| --- | --- | --- |
| unselected addition | dropped — not in the base, must not be in the result | becomes context — in the base, and staying |
| unselected removal | becomes context — in the base, and staying | dropped — already gone, and staying gone |

Reversing a forward patch is **not** the reverse patch. The context lines
differ, `git apply` matches on context, and the mistake is silent whenever a
hunk holds one change. `StageLines`, `UnstageLines` and `DiscardLines` each
pair a direction with a `git apply` flag once, so the two cannot disagree.

A selection covering every changed line is not a patch at all: it is `git add`
or `git restore` on the path, because a patch cannot carry a mode change, a
binary file or a deletion.

The client sends back the **fingerprint** of the diff its selection was made
against. The daemon re-reads the diff before building anything, and refuses
with 409 if it has moved. Without that check a patch built from stale line
numbers can still apply — somewhere.

## Resolving a conflict without leaving

A merge that stops leaves the work-tree file holding both versions between
markers, and the repository holding three index stages for that path. Every
other screen in yagit can describe such a file and none of them could fix it,
which is where a git client stops being one.

Three things had to exist for that, and only the third is about editing.

**The repository has to say what it is doing.** `git status --porcelain` does
not: it reports files and a branch, and says nothing about the merge that
produced them. git records the operation as files in the work tree's own git
directory — `MERGE_HEAD`, `rebase-merge/msgnum` — and `git status` in a
terminal reads exactly those to print "You are currently merging". So
`internal/git/state.go` reads the same ones, in git's own order: an interactive
rebase stopped on a conflict has a rebase directory AND `CHERRY_PICK_HEAD`,
because replaying a commit is how a rebase moves.

**An unmerged path has no diff.** `git diff` answers one with git's combined
format — `diff --cc`, hunks headed `@@@`, two columns of markers per line —
because a conflicted path has three versions and not two. There is no patch to
build from it and no such thing as staging half a conflict. The parser refuses
it by name; before that it failed on the `@@@`, and the interface showed a
message about a range over a file whose real problem was an unfinished merge.

**The file has to be editable.** `internal/edit` is the only place the daemon
opens the user's own files, and it runs no git at all — deleting seven
characters is not a git operation, and driving `git` for it would mean
inventing a command git does not have. What it does have is the part that is
actually hard:

- The work tree is opened as an `os.Root` and no absolute path is ever built,
  so the kernel refuses a component that leaves it — including a symlink
  swapped in after a check, which is the one thing a check cannot cover. What
  the package decides for itself is `.git`: under it, or named at any depth,
  directory or the one-line pointer file a linked worktree uses.
- A save carries the fingerprint of the content it started from, and is refused
  if the file moved. The same guard as a line selection, and the moment it
  matters most is a merge, where a `git checkout --theirs` in another window is
  exactly what a save would silently undo.
- Line endings are recorded and put back. A text box normalises every newline
  it is given to LF, so a CRLF file round-tripped through one returns with
  every line changed: a diff touching the whole file for a one-line fix.
- The write is a temporary file and a rename, so an interrupted save leaves the
  old content rather than half the new.

The choice between the two sides is made in the browser, over the markers, and
rewrites a buffer. Taking a side of a WHOLE file is the other thing and goes
through git — `git checkout --ours`, then `git add`, because the first writes
the file and only the second collapses the index stages.

## The assigned history, held

Paging the transport is not paging the computation: `git log` walks the whole
history whatever page is asked for. `internal/history` holds each open
repository's commits and their assignment — one per repository and per chosen
set of refs, since the two sets see different commits and so are two
assignments — and reassigns them when the refs or HEAD move.

The refs and HEAD are a complete fingerprint, not a heuristic — a commit's name
is a hash of its content, so nothing reachable from either can change without
one of them moving, and a checkout moves HEAD alone. `git for-each-ref` and
`git rev-parse` run on every request and cost milliseconds; the walk behind
them runs when the answer would differ.

That same read is what `GET /api/repos/{id}/refs` answers with. The store hands
back the list it read to decide whether it was still current, which is how
`internal/api` gets to run no git command of its own.

A repository is forgotten when it is closed. Without that, a tab shut after
browsing a large history holds every commit of it for the life of the daemon.

## Security model

The threat model, what the daemon enforces and the known limitations are in
[SECURITY.md](../SECURITY.md). In short:

- Loopback by default; widening the listen address is a deliberate act, and a
  reverse proxy in front reaches the browser without it.
- A session token, 256 bits when yagit mints it, required on every route but
  the one it is presented to, and exchanged there for an HttpOnly cookie.
- Repositories opened by path once, addressed by opaque id afterwards.
- Origin checking on cookie-authenticated mutating requests.
- git never invoked through a shell. The one string git itself runs through one
  — the sequence editor of an interactive rebase — is quoted by yagit and
  holds nothing a client supplied.
- The one route that writes a user's file works through an `os.Root` on the
  work tree, and refuses `.git` at any depth.

## One origin, in development and in production

The browser only ever talks to the daemon, on one origin.

In production the daemon serves the embedded frontend. In development it proxies
everything outside `/api` to Vite, which listens on the loopback and is never
addressed directly. The browser sees no difference, so the token-for-cookie
exchange follows the same path on both sides.

This matters because an authentication model that differs between development
and production is a model nobody ever really tests.

Vite's hot-reload socket is part of the same origin. Its client is told no port
and opens the WebSocket on the page's own, and the daemon passes the upgrade on
to Vite with everything else outside `/api` — so it works whether the browser
came straight to the daemon or through a reverse proxy serving yagit under a
name of its own. A reverse proxy is one more hop in front of that origin, not a
second origin: the browser still talks to one address, which is the proxy's,
and `YAGIT_PUBLIC_URL` is how the daemon learns what that address is.

## Contributor documentation

How to develop, the command table, and review expectations live in
[`CONTRIBUTING.md`](../CONTRIBUTING.md) and
[`docs/DEVELOPMENT.md`](DEVELOPMENT.md). License and dependency rules live in
[`OPEN_SOURCE_POLICY.md`](../OPEN_SOURCE_POLICY.md).

## Toolchain

Everything runs natively. `mise.toml` pins Go, Node, pnpm, air, golangci-lint,
shellcheck, actionlint, zizmor and govulncheck, and defines the project's
tasks; `mise` is the only prerequisite. `./do` (and `do.cmd` on Windows) is a
short shortcut for `mise run`.

Six binaries ship — amd64 and arm64 for Linux, macOS and Windows
(`scripts/build.sh`) — and CI (`.github/workflows/ci.yml`) does not reach them
equally:

- **Linux, amd64.** Everything: lint, the Go tests under the race detector,
  the frontend's unit tests, the interface end to end in Chromium, and the
  release test, which starts the binary just built and loads its page.
- **macOS and Windows.** The Go tests only, each on the runner GitHub hosts
  for that system (arm64 for macOS and amd64 for Windows today), plus `go vet`
  cross-compiled for both from Linux. The interface is not driven in a browser
  on either, and the binary a change builds for them is not started.
- **linux/arm64, darwin/amd64 and windows/arm64.** Compiled by the build, and
  nothing more: no code built for those three targets is executed in CI.

Outside that gate, `.github/workflows/installers.yml` installs the latest
published release on a Linux, a macOS and a Windows runner, once a week and
when the install scripts change, and runs its `--help`. That shows the
published binary starts on those three runners; it is not a required check,
and it loads no page.

Three points deserve care, because each replaced an earlier constraint that no
longer holds:

1. **The listen address.** The built binary binds `127.0.0.1`: the safe default.
   The development stack widens the listen address only when `YAGIT_LISTEN_ALL=1`
   is set (with a non-loopback `YAGIT_PUBLIC_HOST`) — a headless
   development machine browsed from somewhere else, and a person who agreed to
   it. `YAGIT_PUBLIC_URL` is the other way to be browsed from somewhere else,
   through a reverse proxy on the same machine, and it keeps the daemon on the
   loopback; beside either widening setting the daemon refuses to start
   (`parseConfiguration` in `cmd/yagit/main.go`).
   What protects the daemon afterwards is the token, never the address. This is
   exactly the kind of thing someone later "fixes" by mistake.

2. **File watching.** Through fsnotify, the one third-party Go dependency: inotify is Linux's mechanism, macOS uses kqueue and Windows
   `ReadDirectoryChangesW`, and writing all three is a project rather than a
   phase. Do not build a
   polling fallback speculatively: that is a second mechanism to maintain for a
   problem that no longer exists. Watch a bounded set of paths per repository —
   `.git/HEAD`, `.git/index`, `.git/refs`, `.git/packed-refs` — rather than the
   whole tree, and if watching cannot be established, say so loudly. An
   interface that silently stops refreshing is the worst of both worlds.

   Directories, never files: git replaces HEAD, the index and packed-refs by
   writing a temporary file and renaming it over the old one, and a watch on
   the file follows the inode that was replaced. The refs tree is followed as
   it grows — `git branch feat/x` creates a directory, and every branch under
   it would otherwise be invisible.

   That leaves one thing the watch cannot see: a file saved in an editor,
   which touches nothing under `.git`. The interface polls for that, while its
   window has focus: `git status` every two seconds, and the diff of the file
   open beside it on the same interval — the status reports which files differ
   and never what changed inside one, so a second save of an already-modified
   file moves the diff and leaves the status identical. The diff's poll stops
   past the two thousand lines the pane draws, where a re-read costs up to the
   daemon's whole diff cap and changes nothing on screen.

3. **Credentials.** The daemon runs as the user, with their `~/.gitconfig`,
   their SSH agent and their GPG agent already present. There is nothing to
   mount or forward. The real work is elsewhere: `commandEnvironment()` in
   `internal/git/environment.go` builds git's environment from an allowlist rather
   than inheriting it. It pins several settings and passes through `PATH`,
   `HOME`, and `GIT_CONFIG_GLOBAL` / `GIT_CONFIG_SYSTEM` when those are already
   set. Names are added one at a time, each with the operation that made it
   necessary — never by inheriting the whole environment.

   `GNUPGHOME` and `SSH_AUTH_SOCK` arrived with commits, in phase 6: a user
   with `commit.gpgsign` set has decided that an unsigned commit is not
   acceptable, and a daemon that drops the variable their agent lives behind
   makes that decision for them. Two tests hold the line in both directions —
   one fails if any other agent variable appears, the other fails if either of
   these two is ever dropped. `GIT_ASKPASS` and `SSH_ASKPASS` stay out and are
   a different question: they name a program git runs to ask for a passphrase,
   and a daemon with no terminal has nowhere to ask.

   Phase 8 added the rest of the list for the same reason, one name at a time:
   the four proxy variables in both spellings, `GIT_SSH_COMMAND` and `GIT_SSH`,
   `XDG_CONFIG_HOME`, and `DBUS_SESSION_BUS_ADDRESS` where the keyring
   credential helper lives. Each of them breaks a fetch on a machine that sets
   it, and none of them breaks it in a way that looks like an environment
   problem — a dropped proxy hangs until the deadline and blames a network that
   works. yagit still authenticates nothing and never asks for a password:
   `GIT_TERMINAL_PROMPT=0` is what turns a missing credential into an error in
   the same second rather than a request that hangs. Those commands carry a
   ten-minute deadline in place of the Runner's thirty seconds: cloning or
   fetching a repository of any size is minutes of legitimate work, and the
   deadline only has to end a connection that died without closing.
