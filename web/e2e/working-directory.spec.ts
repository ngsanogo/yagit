import { expect, test, type Page } from '@playwright/test';

import { execFileSync } from 'node:child_process';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

import { violations } from './accessibility';
import { fixtureGitEnvironment, scratchFixture } from './fixtures';
import { closeRepositoryAt, openWorkbench, sessionToken } from './session';

/**
 * Staging, discarding and committing, through the interface, against a real
 * daemon and a real git.
 *
 * The unit tests prove the patch builder produces the right bytes; these prove
 * the bytes reach git, that git accepts them, and that what comes back is what
 * the screen then shows. Every step between those two is a place where the
 * right patch can be applied to the wrong file.
 */
/**
 * The repositories these tests have asked the daemon to open.
 *
 * Given back afterwards, and it is not tidiness. The daemon outlives the run
 * whenever `./do test e2e` reuses a `./do dev`, and the sweep in global-setup
 * refuses to delete a directory the daemon still holds — so a fixture nobody
 * closes is one nothing can ever remove.
 */
const opened: string[] = [];

test.afterEach(async ({ page }) => {
  for (const path of opened.splice(0)) {
    await closeRepositoryAt(page, path);
  }
});

/**
 * A repository with one commit and a working directory in every state that
 * matters.
 *
 *   edited.txt      committed, then changed on disk
 *   untracked.txt   git has never seen it
 *   deleted.txt     committed, then removed
 *
 * Built fresh for each test rather than shared. These tests change the
 * working directory, which is exactly the state a shared fixture cannot have —
 * and a repository the daemon already holds cannot be rebuilt under it: it
 * refuses one whose git directory was replaced, correctly.
 */
async function openChangedRepository(page: Page, name: string): Promise<void> {
  await openWorkbench(page);

  // A scratch name, so the sweep can recognise it: these are rebuilt from
  // nothing by the test that wants them, and a name it cannot classify is one
  // it leaves on disk forever.
  const path = scratchFixture(name);
  rmSync(path, { recursive: true, force: true });
  mkdirSync(path, { recursive: true });

  // An empty configuration: whoever runs this may sign every commit by
  // default, and the test would then pass or fail depending on whose machine
  // it is. The identity is given here for the same reason.
  const git = (...args: string[]) =>
    execFileSync(
      'git',
      ['-c', 'user.name=Ada Lovelace', '-c', 'user.email=ada@example.com', ...args],
      {
        cwd: path,
        env: fixtureGitEnvironment(),
      },
    );

  const write = (file: string, lines: string[]) =>
    writeFileSync(join(path, file), lines.join('\n') + '\n');

  git('init', '-b', 'main');
  write('edited.txt', ['one', 'two', 'three']);
  write('deleted.txt', ['goodbye']);
  git('add', '-A');
  git('commit', '-m', 'first: the committed state');

  // The identity again, on the repository itself: the daemon commits without
  // -c, and the isolated configuration leaves git with no author at all.
  git('config', 'user.name', 'Ada Lovelace');
  git('config', 'user.email', 'ada@example.com');

  write('edited.txt', ['one', 'TWO', 'three', 'four']);
  write('untracked.txt', ['brand new']);
  rmSync(join(path, 'deleted.txt'));

  const response = await page.request.post('/api/repos', {
    headers: { 'X-Yagit-Token': sessionToken() },
    data: { path },
  });
  expect(response.ok(), await response.text()).toBeTruthy();
  opened.push(path);

  await page.reload();

  // The workbench opens on the first repository the daemon lists, which on a
  // machine running several of these in parallel is not the one just made.
  await page.getByRole('tab', { name: new RegExp(name) }).click();
  await page.getByRole('radio', { name: /Changes/ }).click();
}

/**
 * A file's row in one of the two lists.
 *
 * Anchored at the start of the accessible name, which begins with the path.
 * A looser match would also find the row's own Stage and Discard buttons,
 * which name the same file — and finding three buttons where one was meant is
 * how a test starts asserting about whichever one came first.
 */
function fileRow(page: Page, path: string) {
  return page.getByRole('button', { name: new RegExp(`^${path.replace('.', '\\.')}, `) });
}

test('lists what differs, on the side it differs on', async ({ page }) => {
  await openChangedRepository(page, 'wd-lists');

  await expect(page.getByRole('heading', { name: /Changes — 0 staged, 3 unstaged/ })).toBeVisible();

  // All three states reach the list, and the untracked one is there as a FILE
  // rather than as the directory git would otherwise collapse it into.
  await expect(fileRow(page, 'edited.txt')).toBeVisible();
  await expect(fileRow(page, 'untracked.txt')).toBeVisible();
  await expect(fileRow(page, 'deleted.txt')).toBeVisible();

  // The count on the switch is what makes uncommitted work visible from the
  // history too, so it is not merely decoration.
  await expect(page.getByRole('radio', { name: /Changes/ })).toContainText('3');
});

test('shows a file diff, and stages the whole file', async ({ page }) => {
  await openChangedRepository(page, 'wd-stage-file');

  await fileRow(page, 'edited.txt').click();

  // The diff is the unstaged one: the index still holds the committed
  // content, and this is the difference between it and the disk.
  await expect(page.getByText('TWO', { exact: true })).toBeVisible();
  await expect(page.getByText('four', { exact: true })).toBeVisible();

  await page.getByRole('button', { name: 'Stage edited.txt', exact: true }).click();

  await expect(page.getByRole('heading', { name: /Changes — 1 staged, 2 unstaged/ })).toBeVisible();
});

/**
 * The find shortcut is this diff's as soon as the reader has clicked in it.
 *
 * A click lands on the nearest thing that takes the focus. While nothing in
 * the pane did, the key went to the page instead, and the browser's own find
 * opened over a diff that has one.
 */
test('finds in a diff from the keyboard, once it has been clicked', async ({ page }) => {
  await openChangedRepository(page, 'wd-find');

  await fileRow(page, 'edited.txt').click();
  await page.getByText('three', { exact: true }).click();
  await page.keyboard.press('ControlOrMeta+f');

  const find = page.getByRole('searchbox', { name: 'Find in this diff' });
  await expect(find).toBeFocused();
  await find.fill('four');
  await expect(page.getByText('1 of 1', { exact: true })).toBeVisible();
});

/**
 * The operation the whole patch builder exists for.
 *
 * One of the two changes in the file is staged and the other is not, which
 * leaves the same path in BOTH lists at once — the state no single status verb
 * can express, and the reason the interface has two lists rather than one with
 * a checkbox.
 */
test('stages part of a file, leaving the rest behind', async ({ page }) => {
  await openChangedRepository(page, 'wd-stage-lines');

  await fileRow(page, 'edited.txt').click();

  // The added line, and only that one. Its neighbours — the removal of "two"
  // and the addition of "TWO" — stay in the work tree.
  await page.getByRole('button', { name: /Added line: four/ }).click();
  await expect(page.getByText('1 selected')).toBeVisible();

  await page.getByRole('button', { name: 'Stage line' }).click();

  // Both lists hold edited.txt now.
  await expect(page.getByRole('heading', { name: /Changes — 1 staged, 3 unstaged/ })).toBeVisible();

  // And the staged half is the line that was chosen, not the whole file: the
  // substitution is still waiting in the unstaged list, on the same path.
  await expect(page.getByRole('heading', { name: 'Staged', exact: true })).toBeVisible();
  // exact, or "Stage edited.txt" also matches "Unstage edited.txt" — and the
  // whole point of this test is that both buttons exist at once.
  await expect(page.getByRole('button', { name: 'Unstage edited.txt', exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Stage edited.txt', exact: true })).toBeVisible();
});

/**
 * The same choice, made in the side-by-side layout: the line is chosen in the
 * right-hand column, and what reaches git is that line and nothing else.
 */
test('stages a line chosen in the side-by-side layout', async ({ page }) => {
  await openChangedRepository(page, 'wd-split');
  await fileRow(page, 'edited.txt').click();

  const split = page.getByRole('button', { name: 'Split', exact: true });
  await split.click();
  await expect(split).toHaveAttribute('aria-pressed', 'true');

  // "two" and the "TWO" that replaced it are on one row, across from each
  // other; "four" has nothing across from it.
  const removed = page.getByRole('button', { name: /Removed line: two/ });
  const added = page.getByRole('button', { name: /Added line: TWO/ });
  const removedBox = await removed.boundingBox();
  const addedBox = await added.boundingBox();
  expect(removedBox?.y).toBe(addedBox?.y);
  expect(addedBox?.x ?? 0).toBeGreaterThan(removedBox?.x ?? 0);

  await page.getByRole('button', { name: /Added line: four/ }).click();
  await page.getByRole('button', { name: 'Stage line' }).click();
  await expect(page.getByRole('heading', { name: /Changes — 1 staged, 3 unstaged/ })).toBeVisible();

  // The choice is kept for the next diff, and given back.
  await split.click();
  await expect(split).toHaveAttribute('aria-pressed', 'false');
});

test('stages a hunk from its own button', async ({ page }) => {
  await openChangedRepository(page, 'wd-stage-hunk');

  await fileRow(page, 'edited.txt').click();
  await page.getByRole('button', { name: 'Stage hunk' }).click();

  // The fixture's file has one hunk, so its hunk is its whole change.
  await expect(page.getByRole('heading', { name: /Changes — 1 staged, 2 unstaged/ })).toBeVisible();
});

/**
 * Hiding whitespace on the side that can stage.
 *
 * Two things a unit test cannot see: that the daemon is asked again and draws
 * the narrower diff, and that the lines stop being choosable while it is
 * hidden — a patch built from that diff would be leased to bytes the stage
 * route never reads back.
 */
test('hides whitespace, and offers no line to choose while it is hidden', async ({ page }) => {
  await openChangedRepository(page, 'wd-whitespace');
  // Only the indentation of "three" moves, beside the real change.
  writeFileSync(join(scratchFixture('wd-whitespace'), 'edited.txt'), 'one\nTWO\n    three\n');

  await fileRow(page, 'edited.txt').click();
  await expect(page.getByRole('button', { name: /Added line:\s+three/ })).toBeVisible();

  const toggle = page.getByRole('button', { name: 'Hide whitespace' });
  await toggle.click();
  await expect(toggle).toHaveAttribute('aria-pressed', 'true');

  // The reindented line is gone and the real change stays, drawn but not
  // offered: no hunk button, no line to press.
  await expect(page.getByText('TWO', { exact: true })).toBeVisible();
  await expect(page.getByText('three', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: /Added line/ })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Stage hunk' })).toHaveCount(0);

  // A file git has never seen is all additions, which whitespace cannot hide:
  // its diff is the same either way, so its lines are still offered.
  await fileRow(page, 'untracked.txt').click();
  await expect(page.getByRole('button', { name: /Added line:\s+brand new/ })).toBeVisible();

  // The choice is the reader's, so it outlives a reload, and turning it back
  // gives the lines back.
  await page.reload();
  await page.getByRole('tab', { name: /wd-whitespace/ }).click();
  await page.getByRole('radio', { name: /Changes/ }).click();
  await fileRow(page, 'edited.txt').click();
  await expect(toggle).toHaveAttribute('aria-pressed', 'true');
  await toggle.click();
  await expect(page.getByRole('button', { name: /Added line:\s+three/ })).toBeVisible();
});

test('names what a discard destroys, and shows the command', async ({ page }) => {
  await openChangedRepository(page, 'wd-discard');

  await fileRow(page, 'untracked.txt').hover();
  // "Delete", not "Discard": git has never seen this file, so what goes is the
  // file itself — which is exactly what the dialog below has to say too.
  await page
    .getByRole('button', { name: /Delete untracked\.txt, which git has never seen/ })
    .click();

  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();

  // An untracked file is not the same loss as a modified one — the file
  // itself goes — and the wording has to say so.
  await expect(dialog).toContainText('the file itself');

  // The exact command, which is the project's rule for anything destructive —
  // and exact means the pathspec too. `:(literal)` is what keeps a file named
  // `*` from making this line delete every untracked file in the work tree,
  // and a dialog that hid it would be showing a command git never receives.
  // The daemon composes this string; the browser only draws it.
  const command = "git clean --force -- ':(literal)untracked.txt'";
  await expect(dialog).toContainText(command);

  await dialog.getByRole('button', { name: 'Discard' }).click();

  await expect(page.getByRole('heading', { name: /Changes — 0 staged, 2 unstaged/ })).toBeVisible();
  await expect(fileRow(page, 'untracked.txt')).toBeHidden();

  // The other half of the promise: what the dialog showed is what ran. The two
  // strings have one source, and this is where that stops being a claim.
  await page.getByRole('button', { name: 'Command log' }).click();
  await expect(page.getByText(command).first()).toBeVisible();
});

test('cleans what git clean lists, after showing the list and the command', async ({ page }) => {
  await openChangedRepository(page, 'wd-clean');

  // A folder, and an ignored file the default clean leaves alone. Excluded
  // through info/exclude so no .gitignore joins the list.
  const path = scratchFixture('wd-clean');
  writeFileSync(join(path, '.git', 'info', 'exclude'), '*.log\n');
  mkdirSync(join(path, 'build'));
  writeFileSync(join(path, 'build', 'out.js'), 'generated\n');
  writeFileSync(join(path, 'debug.log'), 'ignored\n');
  await expect(fileRow(page, 'build/out.js')).toBeVisible();

  await page.getByRole('button', { name: 'Clean untracked files…' }).click();

  const dialog = page.getByRole('dialog', { name: 'Remove untracked files?' });
  await expect(dialog).toContainText('build/ — the folder');
  await expect(dialog).toContainText('untracked.txt');
  await expect(dialog).not.toContainText('debug.log');
  const command = "git clean --force -d -- ':(literal)build/' ':(literal)untracked.txt'";
  await expect(dialog).toContainText(command);
  expect(await violations(page)).toEqual([]);

  // Ignored files are a choice made on the box, and the list follows it. A
  // click rather than check(): the box shows the plan's answer, so it ticks
  // when the daemon has re-read the dry run, not on the press.
  const ignored = page.getByRole('checkbox', { name: /Include ignored files/ });
  await ignored.click();
  const withIgnored = page.getByRole('dialog', { name: 'Remove untracked and ignored files?' });
  await expect(withIgnored).toContainText(
    "git clean --force -d -x -- ':(literal)build/' ':(literal)debug.log' ':(literal)untracked.txt'",
  );
  await expect(ignored).toBeChecked();
  await ignored.click();
  await expect(dialog).toContainText(command);
  await expect(ignored).not.toBeChecked();

  await dialog.getByRole('button', { name: 'Clean', exact: true }).click();

  await expect(dialog).toBeHidden();
  await expect(page.getByRole('heading', { name: /Changes — 0 staged, 2 unstaged/ })).toBeVisible();
  await expect(fileRow(page, 'untracked.txt')).toBeHidden();
  await expect(fileRow(page, 'build/out.js')).toBeHidden();
  expect(readFileSync(join(path, 'debug.log'), 'utf8')).toBe('ignored\n');

  await page.getByRole('button', { name: 'Command log' }).click();
  await expect(page.getByText(command).first()).toBeVisible();
});

test('ignores an untracked file, after naming what the line would hide', async ({ page }) => {
  await openChangedRepository(page, 'wd-ignore');

  await fileRow(page, 'untracked.txt').hover();
  await page.getByRole('button', { name: 'Ignore untracked.txt…', exact: true }).click();

  const dialog = page.getByRole('dialog');
  const line = dialog.getByRole('textbox', { name: 'Line added to .gitignore' });
  // Anchored: the file that was clicked, and not one of the same name in
  // another folder.
  await expect(line).toHaveValue('/untracked.txt');
  await expect(dialog).toContainText('Hides 1 untracked file');
  expect(await violations(page)).toEqual([]);

  // A comment is a line that matches nothing, and the daemon says so before
  // anything is written.
  await line.fill('# nothing');
  await expect(dialog).toContainText('is a comment');
  await expect(dialog.getByRole('button', { name: 'Add to .gitignore' })).toBeDisabled();

  // Every .txt file — and still only the untracked one: edited.txt is
  // tracked, and a .gitignore line does nothing to a file git already has.
  await dialog.getByRole('radio', { name: 'All .txt files' }).click();
  await expect(line).toHaveValue('*.txt');
  await expect(dialog).toContainText('Hides 1 untracked file');
  await dialog.getByRole('button', { name: 'Add to .gitignore' }).click();

  await expect(dialog).toBeHidden();
  await expect(fileRow(page, 'untracked.txt')).toBeHidden();
  await expect(fileRow(page, '.gitignore')).toBeVisible();
  await expect(fileRow(page, 'edited.txt')).toBeVisible();
  expect(readFileSync(join(scratchFixture('wd-ignore'), '.gitignore'), 'utf8')).toBe('*.txt\n');
});

test('stops tracking a tracked file it is asked to ignore, keeping it on disk', async ({
  page,
}) => {
  await openChangedRepository(page, 'wd-untrack');

  await fileRow(page, 'edited.txt').hover();
  await page.getByRole('button', { name: 'Ignore edited.txt…', exact: true }).click();

  // The line alone would leave a tracked file listed, so the dialog says so
  // and the untracking is on — with the exact command, and what it does to
  // everyone else.
  const dialog = page.getByRole('dialog');
  await expect(dialog).toContainText('Git already tracks a file this line matches');
  await expect(dialog.getByRole('checkbox', { name: /Stop tracking it/ })).toBeChecked();
  await expect(dialog).toContainText("git rm --cached --quiet -- ':(literal)edited.txt'");
  await expect(dialog).toContainText('anyone who pulls that commit');
  expect(await violations(page)).toEqual([]);

  await dialog.getByRole('button', { name: 'Ignore and stop tracking' }).click();
  await expect(dialog).toBeHidden();

  // A staged deletion, and no untracked row for the file still on disk: the
  // line now hides it.
  await expect(
    page.getByRole('button', { name: 'edited.txt, deleted, staged', exact: true }),
  ).toBeVisible();
  await expect(fileRow(page, '.gitignore')).toBeVisible();
  expect(readFileSync(join(scratchFixture('wd-untrack'), 'edited.txt'), 'utf8')).toBe(
    'one\nTWO\nthree\nfour\n',
  );
});

test('says who it commits as, and gives the repository an identity of its own', async ({
  page,
}) => {
  await openChangedRepository(page, 'wd-identity');
  const path = scratchFixture('wd-identity');
  const localEmail = () => {
    try {
      return execFileSync('git', ['config', '--local', '--get', 'user.email'], {
        cwd: path,
        env: fixtureGitEnvironment(),
      })
        .toString()
        .trim();
    } catch {
      return '';
    }
  };

  // The fixture sets its identity in its own configuration, and the line
  // says so: that is the one a commit here is made as.
  await expect(
    page.getByText('Committing as Ada Lovelace <ada@example.com>, set for this repository.'),
  ).toBeVisible();

  await page.getByRole('button', { name: 'Change…' }).click();
  const dialog = page.getByRole('dialog', { name: 'Identity for this repository' });
  const email = dialog.getByRole('textbox', { name: 'user.email' });
  await expect(email).toHaveValue('ada@example.com');
  expect(await violations(page)).toEqual([]);
  await email.fill('ada@work.example');
  await expect(email).toHaveValue('ada@work.example');
  await dialog.getByRole('button', { name: 'Save for this repository' }).click();

  await expect(dialog).toBeHidden();
  await expect(page.getByText(/<ada@work\.example>, set for this repository/)).toBeVisible();
  expect(localEmail()).toBe('ada@work.example');

  // Back to whatever the machine's global identity is — not asserted, since
  // it is the machine's — and the repository no longer sets one.
  await page.getByRole('button', { name: 'Change…' }).click();
  await dialog.getByRole('button', { name: 'Use the global identity' }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByText(/set for this repository/)).toHaveCount(0);
  expect(localEmail()).toBe('');
});

test('commits what is staged, and the history says so', async ({ page }) => {
  await openChangedRepository(page, 'wd-commit');

  await fileRow(page, 'edited.txt').click();
  await page.getByRole('button', { name: 'Stage edited.txt', exact: true }).click();
  await expect(page.getByRole('heading', { name: /1 staged/ })).toBeVisible();

  await page.getByRole('textbox', { name: 'Commit message' }).fill('second: from the interface');
  await page.getByRole('button', { name: /^Commit 1 to main$/ }).click();

  await expect(page.getByRole('heading', { name: /Changes — 0 staged, 2 unstaged/ })).toBeVisible();

  // The notification says it happened, and then it goes. A stack that only
  // ever grew would stand over the screen for the rest of the session, and a
  // danger toast — which stays on purpose, because it carries the stderr —
  // would do it permanently. Waited out rather than dismissed: the timer is
  // the behaviour under test.
  //
  // Asked of the card and not of the page, because the sentence is in two
  // places on purpose: the card that is drawn, and the live region every
  // toast is also said through, which never goes away. It is the card whose
  // four seconds are being counted here.
  const committed = page.getByRole('status').getByText('Committed', { exact: true });
  await expect(committed).toBeVisible();
  await expect(committed).toBeHidden({ timeout: 10_000 });

  // The history is the other half of the proof: the commit exists, and the
  // event stream and the cache between them put it on screen.
  await page.getByRole('radio', { name: 'History' }).click();
  await expect(page.getByRole('heading', { name: 'History — 2' })).toBeVisible();
  // In the history itself: the reflog beside it names the same commit too.
  const commits = page.getByRole('list', { name: 'Commits' });
  await expect(commits.getByText('second: from the interface')).toBeVisible();
});

/**
 * Amend rewrites a commit that already exists, and nothing exercised it.
 *
 * The half worth proving is not that git accepts `--amend`. It is that the box
 * offers a commit the button otherwise refuses — nothing is staged here, and a
 * reword is a perfectly good reason to be in it — that it asks before
 * rewriting, and that the history ends up one commit long rather than two.
 *
 * The dialog's wording is pinned because it is a promise about a command, and
 * the command it promises is asserted against the log of what actually ran.
 * That string is written out twice in this project, in the dialog and in the
 * daemon, which is safe here and only here: it holds no user input, so a test
 * that runs it once has covered every input it can have.
 */
test('amends the last commit, after showing the command it will run', async ({ page }) => {
  await openChangedRepository(page, 'wd-amend');

  // Nothing is staged, and the box says so — for an ordinary commit that is a
  // refusal, and the sentence names the one thing it is not a refusal for.
  await expect(page.getByText('Nothing is staged')).toBeVisible();

  await page.getByRole('checkbox', { name: 'Amend the last commit' }).check();

  const box = page.getByRole('textbox', { name: 'Commit message' });
  // The placeholder changes with the checkbox: the box is no longer where a
  // commit is written, it is where the last one is rewritten.
  await expect(box).toHaveAttribute('placeholder', 'Reword the last commit…');

  // And the box starts from the message being replaced, which git is asked for
  // when the checkbox is ticked and which arrives a request later. Waiting for
  // it is not politeness: a fill selects what is in the box and then inserts
  // over the selection, and a value written in between collapses that
  // selection — so the insert appends. The amend then committed one subject
  // reading "first: the committed statefirst: reworded from the interface",
  // which is how this test failed roughly one run in fifteen.
  await expect(box).toHaveValue('first: the committed state');

  await box.fill('first: reworded from the interface');
  await expect(box).toHaveValue('first: reworded from the interface');

  await page.getByRole('button', { name: 'Amend', exact: true }).click();

  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole('heading', { name: 'Replace the last commit?' })).toBeVisible();

  const command = 'git commit --file=- --cleanup=whitespace --amend';
  await expect(dialog).toContainText(command);

  await dialog.getByRole('button', { name: 'Amend' }).click();

  // Replaced, not added. Two commits here would mean --amend never reached
  // git, and the message alone could not tell the difference.
  await page.getByRole('radio', { name: 'History' }).click();
  await expect(page.getByRole('heading', { name: 'History — 1' })).toBeVisible();
  // In the history: the reflog keeps naming the commit the amend replaced,
  // which is what a reflog is for.
  const commits = page.getByRole('list', { name: 'Commits' });
  await expect(commits.getByText('first: reworded from the interface')).toBeVisible();
  await expect(commits.getByText('first: the committed state')).toBeHidden();

  // And what the dialog promised is what ran.
  await page.getByRole('button', { name: 'Command log' }).click();
  await expect(page.getByText(command).first()).toBeVisible();
});

/**
 * The command log is a promise, not a debugging aid: the user must be able to
 * learn git by watching yagit work. It is only true if what ran is shown.
 */
test('shows the git commands it ran', async ({ page }) => {
  await openChangedRepository(page, 'wd-log');

  await fileRow(page, 'edited.txt').click();
  await page.getByRole('button', { name: 'Stage edited.txt', exact: true }).click();

  await page.getByRole('button', { name: 'Command log' }).click();

  const log = page.getByRole('heading', { name: 'Command log' });
  await expect(log).toBeVisible();
  // first(): the log is the daemon's, not this test's, and the other specs
  // running beside it stage the same fixture file. One entry is the claim.
  //
  // `:(literal)` is part of what ran, so it is part of what is shown. Every
  // path yagit hands git is a literal pathspec — without it a file named `*`
  // is a wildcard by the time git reads it — and a log panel that tidied it
  // away would be teaching the reader a command that does something else.
  await expect(page.getByText("git add -- ':(literal)edited.txt'").first()).toBeVisible();
});

/**
 * The product screen, scanned like the showcase.
 *
 * accessibility.spec.ts covers the design system, where every component is
 * shown alone. This is the other half: components combined — two lists of
 * buttons, a diff of several hundred clickable lines, a form — in an
 * arrangement no showcase predicted. Contrast, names and roles all survive the
 * showcase and can still fail here.
 */
test('the changes view has no accessibility violations', async ({ page }) => {
  await openChangedRepository(page, 'wd-axe');
  await fileRow(page, 'edited.txt').click();

  // Against a mounted diff: axe on a pane still loading finds nothing and
  // passes, which is the most expensive kind of green.
  await expect(page.getByText('TWO', { exact: true })).toBeVisible();

  expect(await violations(page)).toEqual([]);

  // And side by side, where a context line is drawn twice and said once.
  await page.getByRole('button', { name: 'Split', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Split', exact: true })).toHaveAttribute(
    'aria-pressed',
    'true',
  );
  // Back to the state measured above. The press moved focus out of the file's
  // row, and its Stage and Discard fade out with it: axe caught in that fade
  // measures the contrast of a button on its way to not being drawn.
  await fileRow(page, 'edited.txt').click();
  await expect(page.getByRole('button', { name: 'Stage edited.txt', exact: true })).toHaveCSS(
    'opacity',
    '1',
  );
  expect(await violations(page)).toEqual([]);
});
