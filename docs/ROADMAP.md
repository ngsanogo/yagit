# Roadmap

yagit aims at parity with the established graphical git clients — in features
*and* in visual finish. A screen that looks like an unstyled framework default
has failed.

This page says **what is built**. *Why* it is built that way is in
[ARCHITECTURE.md](ARCHITECTURE.md); a second copy here would be a second copy
to keep in step.

## The graph and the history

- **The commit graph is the main object.** Lanes are assigned in the daemon,
  because a commit's column follows from every commit above it and the browser
  only ever holds a window.
  Drawn in SVG, for the visible rows only.
- **Which refs the picture draws is a choice**: what is checked out (the
  default), every ref, or a set you tick.
- **A line too long to follow is drawn as its two ends**: out of the child's
  dot to an arrow pointing down, and from an arrow pointing up into the
  parent's. A branch merged months after it was forked otherwise runs beside
  every other such branch for thousands of rows, and real histories came out
  fifty to three hundred columns wide; cut, they draw in a dozen or so. The
  trunk in the leftmost column is never cut. Past 24 columns all the same,
  yagit says the history is too wide, with the number, rather than drawing a
  picture that leaves branches out.
- **Search** over message, author, path and content. Every field matches
  literally — a box that passed the query to `git log --grep` would find
  nothing for `fix(api)` and refuse `a(b` with a message about parentheses. The
  answer is a list rather than a filtered graph: lanes drawn over the matches
  alone would show connections the repository does not have.
- **Blame** at a revision, **file history** following renames, and **line
  history** from a blame line number (`git log -L`).
- **A commit's parents and children** are a click away from its pane: down
  the history to a parent, and back up to a child. git records no children,
  so they are read from the walk on screen and name the commits that walk
  holds.
- **Compare** the tip you are on with any branch, remote branch or tag, from
  the history's header or from any row of the references: how many commits
  each side holds that the other does not, which ones, and what each side
  changed since the two forked. Each side's patch starts at the commit they
  last shared, so a file only the other side changed is not drawn as undone
  on this one, which is what a diff between the two tips would show. From the
  header it opens on the upstream of the branch you are on. Counts, lists and
  patches are all read between the two object names the answer gives back.

## Working on a repository

- Repositories open in **tabs**. Open, clone and init; clone and init check
  their destination against `YAGIT_ROOT`, and init pins `--initial-branch`
  rather than letting `init.defaultBranch` decide a name the log panel would
  then misreport.
- **Staging by file, by hunk and by line**, and discard at the same three
  granularities. Anything finer than a path is a patch handed to `git apply`,
  built once for both directions and fuzzed, because a patch with a miscounted
  range applies cleanly and stages a file nobody asked for. The context around
  each hunk widens from git's three lines to fifty on request, and a selection
  made on the wider diff stages the same.
- **Clean** the work tree from the head of the unstaged list: `git clean -d`
  lists what it would remove, folders whole and empty ones included, and
  ignored files only when the box is ticked. The removal names every listed
  path as a literal pathspec and refuses to run if the list has changed since
  it was shown. A nested repository is never touched.
- **Ignore** a file from its row: the file itself, every file with its
  extension, the folder it sits in, or a pattern typed in. git's own matcher
  lists the files the line would hide before it is written, and the line goes
  at the end of the `.gitignore` at the top of the work tree, which is then a
  change like any other. Tracked files the line matches are named apart, and
  can be untracked in the same step with `git rm --cached`, staying on disk.
- **Images** in a diff are drawn rather than called binary: the two sides of a
  PNG, JPEG, GIF, WebP or SVG change beside each other, in the changes panel
  and in a commit or a stash, up to five mebibytes a side.
- **Find** in any drawn diff, literal and case-insensitive like the history
  search, with the current match and every other one marked on its line.
- **Side by side**, or in one column: the old file on the left and the new
  one on the right, each changed line across from the line it replaced. Lines
  are chosen and staged the same way in both layouts.
- **Syntax colours** in every diff, for the languages a file's extension or
  name says, each grammar fetched the first time it is needed. Six roles,
  each readable on every tint a changed line takes, in both themes; a chosen
  line is drawn in ink. Each side of a hunk is read on its own, so a removed
  line that opens a comment does not grey out the line that replaced it.
- **Hide whitespace**, in every diff at once and kept across sessions: a
  reindented block reads as the line that really changed in it. A file that
  only changed whitespace is still listed, and says so. Lines cannot be chosen
  while whitespace is hidden, because a patch built from a diff that leaves
  lines out does not apply to the file that still holds them.
- **Commit and amend**, with the user's hooks and signing configuration. The
  box starts from the message git would open an editor on, in git's own order:
  `MERGE_MSG` or `SQUASH_MSG`, the commit an amend replaces, then
  `commit.template`. The box says who the commit is made as, in git's own
  answer, so an `includeIf`, `author.*` and `committer.*` count and an
  identity git made up is called that. A repository can be given an identity
  of its own with `git config --local`, or handed back to the global one.
- **Conflict resolution in the interface.** Each `<<<<<<<` region is drawn as
  its two sides — git's own labels, the diff3 base where there is one — with
  three buttons between them. Taking a side rewrites the buffer and is
  reversible until the save; taking a side of the whole file goes through
  `git checkout --ours`. Editing by hand is the third way, and the pane refuses
  to stage a file with a marker still in it. Where `merge.tool` is set, the
  path can be handed to it instead through `git mergetool`, and the request
  waits for the tool to close.

## Moving history

Every destructive step shows the exact `git` command before it runs and names
what will be lost.

- **Checkout** through `git switch --no-guess`, never `git checkout`, which
  restores a *file* of that name where one exists. What is not a local branch
  detaches instead of switching.
- **Branches**: create, rename, delete. A name reaches git where git reads a
  name and never where it reads an option.
- **Merge and rebase** read the two branches first and say which of three
  things will happen, because `merge.ff` is a setting and a button that reads a
  setting cannot say what it does. Merge also offers squash-and-merge
  (`git merge --squash`), which stages the fold for a later commit — distinct
  from an interactive-rebase `squash` line.
- **Interactive rebase**: reorder, `fixup`, `fixup -C`, `edit`, `drop`. yagit
  writes the todo list itself and points git's sequence editor at its own
  binary, because `git rebase -i` takes that list from an editor and a daemon
  has no terminal to open one in.
- **Bisect**, started from a commit's menu with that commit as the one that
  worked and HEAD as the one that does not, driven from the banner by good,
  bad and skip, and named when it ends: the first bad commit git found, read
  back from its log, until a reset.
- **Cherry-pick, revert, reset.** Reset's mode is a choice on the confirmation
  and is always pinned on the command; hard names the commits and the
  uncommitted work it discards. A commit that is not on the branch is refused
  rather than offered.
- **Stash**: push, apply, pop, drop, inspect. A push counts tracked and
  untracked files apart, because `git stash push` leaves the second kind where
  they are while exiting 0. Every write names a stash by both its position and
  the object at it.
- **Undo**, on the HEAD reflog, leased by object names: the tip commit or amend, a
  checkout, a reset. Undoing a branch deletion is the one kind the reflog
  cannot answer, so the tip is read before the delete and remembered while the
  repository is open.
- **The reflog**: HEAD's last fifty moves, beside the stash, and any of them
  restored through a reset in one of its three modes. The entry is named by
  its selector and its object together, since every move renumbers the
  selectors, and the confirmation counts what the reset leaves behind.

## Talking to a remote

yagit authenticates nothing and never asks for a password: the network is
git's, and so are the credentials.

- **Fetch, pull and push.** Fetching always prunes. Pulling is three named
  operations rather than one — fast-forward, merge, rebase. Pushing writes the
  refspec out (`main:refs/heads/trunk`), because a branch pushed to its own
  name would create a second branch on the server for one line of work.
- **Forcing** is `--force-with-lease --force-if-includes`, never a bare
  `--force`.
- **Remotes**: add, rename, remove, edit URL. Setting and unsetting a branch's
  upstream sits beside the branch list.
- **Tags**: annotated or lightweight, local delete, push to a chosen remote.
- **Progress** on clone, fetch, pull and push rides the request that started
  it, as NDJSON.

## Beside the repository

- **Worktrees**: which exist, which branch each holds, and making and unmaking
  them through the command shown first.
- **Submodules**: listed, added, updated, synced and removed. The panel appears
  only where there is one to show.
- **LFS**: the patterns a repository routes through the filter, tracking
  through the command shown first, and a committed pointer named wherever a
  diff would otherwise show three unreadable lines of metadata.
- **Git preferences**: `user.name` and `user.email` in the global
  configuration, read and written from the workbench header; `pull.rebase` is
  shown and left alone, because the Pull button already names its three
  strategies. A first session is greeted with the allowed root and, where the
  global configuration has no identity, asked for one with the same form.
- **Signatures** are read and never written. The commit box says a commit is
  about to be signed before the button is pressed, and a commit's pane carries
  git's own verdict on the signature it has.

## What is deliberately not built

- **`squash` and `reword` in an interactive rebase.** Both ask git to open an
  editor over a message nobody has written, which is the state the daemon
  already refuses to continue. `fixup` and `fixup -C` are the same question
  with an answer.
- **Force-updating a tag on a remote.**
- **LFS transfers.** LFS installs itself into git as a filter and git runs it,
  so every transfer yagit already drives carries LFS content. yagit never
  installs git-lfs, and says once, plainly, when a repository needs it.
- **`protocol.file.allow`.** git refuses a submodule clone over the file
  transport by default, and turning a security control off on every user's
  behalf is not a client's decision.
- **Undoing a discard.** It never moved a ref, so the reflog has nothing to
  say about it.

## Phases

The planned phases, 0 through 12, are complete; each ended with something
runnable and testable. Further work is not numbered. Unit tests stay
mandatory on parsing and on lane assignment — the two places where bugs are
silent — and both carry a fuzz target as well.
