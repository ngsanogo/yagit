import { expect, test, type Page } from '@playwright/test';

import { execFileSync } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

import { violations } from './accessibility';
import { fixtureGitEnvironment, scratchFixture } from './fixtures';
import { closeRepositoryAt, openWorkbench, sessionToken } from './session';

/**
 * Comparing HEAD with another reference, against a real git.
 *
 * What only a running daemon can show: that each side's patch starts where the
 * two forked, so a file the other side changed is not drawn as undone on this
 * one — the mistake a tip-to-tip diff makes — and that the lists, the counts
 * and the patch all describe the same two tips.
 */

const opened: string[] = [];

test.afterEach(async ({ page }) => {
  for (const path of opened.splice(0)) {
    await closeRepositoryAt(page, path);
  }
});

function gitIn(path: string) {
  return (...args: string[]) =>
    execFileSync('git', args, {
      cwd: path,
      env: fixtureGitEnvironment(),
    });
}

/**
 * HEAD on topic, two commits past the fork; main one past it, on a file
 * topic never touched.
 *
 *   main    base ─── main.md changed
 *   topic   base ─── topic.md added ─── topic.md extended   ← checked out
 */
async function openDivergedRepository(page: Page, name: string): Promise<string> {
  await openWorkbench(page);

  const path = scratchFixture(name);
  rmSync(path, { recursive: true, force: true });
  mkdirSync(path, { recursive: true });

  const git = gitIn(path);
  git('init', '-b', 'main');
  git('config', 'user.name', 'Ada Lovelace');
  git('config', 'user.email', 'ada@example.com');
  git('config', 'commit.gpgsign', 'false');

  writeFileSync(join(path, 'main.md'), 'base\n');
  git('add', '-A');
  git('commit', '-m', 'base');

  git('switch', '-c', 'topic');
  writeFileSync(join(path, 'topic.md'), 'first\n');
  git('add', '-A');
  git('commit', '-m', 'topic one');
  writeFileSync(join(path, 'topic.md'), 'first\nsecond\n');
  git('commit', '-am', 'topic two');

  git('switch', 'main');
  writeFileSync(join(path, 'main.md'), 'base\nmain moved on\n');
  git('commit', '-am', 'main one');
  git('switch', 'topic');

  const response = await page.request.post('/api/repos', {
    headers: { 'X-Yagit-Token': sessionToken() },
    data: { path },
  });
  expect(response.ok(), await response.text()).toBeTruthy();
  opened.push(path);

  await page.reload();
  await page.getByRole('tab', { name: new RegExp(name) }).click();
  await expect(page.getByRole('heading', { name: /^History/ })).toBeVisible();
  return path;
}

function fileHeader(page: Page, path: string) {
  return page.locator(`[data-diff-path="${path}"]`);
}

test('lists each side and patches it from the fork', async ({ page }) => {
  await openDivergedRepository(page, 'cmp-sides');

  await page.getByRole('button', { name: 'Compare', exact: true }).click();
  const panel = page.getByRole('region', { name: 'Compare' });
  await expect(panel.getByRole('combobox', { name: 'Compare topic with' })).toHaveValue(
    'refs/heads/main',
  );
  await expect(
    panel.getByText('topic is 2 commits ahead of main and 1 commit behind it.'),
  ).toBeVisible();

  // Opens on what main would bring in: its one commit, and its one file.
  const theirs = panel.getByRole('list', { name: 'Commits only on main' });
  await expect(theirs.getByRole('button')).toHaveCount(1);
  await expect(theirs.getByRole('button', { name: /main one/ })).toBeVisible();
  await expect(fileHeader(page, 'main.md')).toBeVisible();
  await expect(fileHeader(page, 'topic.md')).toHaveCount(0);

  // topic's side holds its two commits and its file — and nothing of main's,
  // which a diff between the two tips would have shown as reverted.
  await panel.getByRole('radio', { name: /Only on topic/ }).click();
  const ours = panel.getByRole('list', { name: 'Commits only on topic' });
  await expect(ours.getByRole('button')).toHaveCount(2);
  await expect(fileHeader(page, 'topic.md')).toBeVisible();
  await expect(fileHeader(page, 'main.md')).toHaveCount(0);

  // A row is a commit like any other: it opens in the same slot.
  await ours.getByRole('button', { name: /topic one/ }).click();
  await expect(page.getByRole('button', { name: /Copy SHA/ })).toBeVisible();
});

test('opens a commit only the other reference holds, drawing that reference too', async ({
  page,
}) => {
  await openDivergedRepository(page, 'cmp-reach');

  // The history is drawn from topic alone, and main's commit is in no walk
  // from it: opened as it is, it would be refused as not in the picture.
  await expect(page.getByRole('radio', { name: 'Current branch' })).toBeChecked();
  await page.getByRole('button', { name: 'Compare', exact: true }).click();
  const panel = page.getByRole('region', { name: 'Compare' });
  await panel
    .getByRole('list', { name: 'Commits only on main' })
    .getByRole('button', { name: /main one/ })
    .click();

  await expect(page.getByRole('button', { name: /Copy SHA/ })).toBeVisible();
  await expect(page.getByText('Not in the history being drawn')).toHaveCount(0);
  await expect(page.getByRole('radio', { name: /^Selected/ })).toBeChecked();
});

test('opens from a reference row, on that reference', async ({ page }) => {
  await openDivergedRepository(page, 'cmp-row');

  const trigger = page.getByRole('button', { name: 'More actions for main', exact: true });
  await trigger.hover({ force: true });
  await trigger.click();
  await page.getByRole('menuitem', { name: 'Compare with current branch' }).click();

  const panel = page.getByRole('region', { name: 'Compare' });
  await expect(panel.getByRole('combobox', { name: 'Compare topic with' })).toHaveValue(
    'refs/heads/main',
  );
  await expect(panel.getByRole('list', { name: 'Commits only on main' })).toBeVisible();
});

test('an open comparison has no accessibility violations', async ({ page }) => {
  await openDivergedRepository(page, 'cmp-axe');

  await page.getByRole('button', { name: 'Compare', exact: true }).click();
  await expect(fileHeader(page, 'main.md')).toBeVisible();

  expect(await violations(page)).toEqual([]);
});
