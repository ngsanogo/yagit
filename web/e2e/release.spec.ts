import { expect, test } from '@playwright/test';

import { readFileSync } from 'node:fs';
import { join } from 'node:path';

import { openWorkbench, projectRoot } from './session';

/**
 * The development end-to-end suite runs against Vite behind the daemon.
 * `./do test release` starts the built binary instead — embedded frontend,
 * production Content-Security-Policy — and runs only this file.
 *
 * One page load is enough: if the bundle is missing, the fonts are inlined as
 * data: URIs, or the SPA fallback is broken, the workbench never mounts and
 * the console says why.
 */
test('serves the embedded frontend', async ({ page }) => {
  const problems: string[] = [];
  page.on('pageerror', (error) => problems.push(`pageerror: ${error.message}`));
  page.on('console', (message) => {
    if (message.type() === 'error') {
      problems.push(`console: ${message.text()}`);
    }
  });

  await openWorkbench(page);
  await expect(page.getByRole('heading', { name: 'yagit', level: 1 })).toBeVisible();

  expect(problems).toEqual([]);
});

/**
 * The licences of what the binary holds travel inside it, because a release is
 * the binary and nothing beside it. Asked for by name rather than by count: a
 * dependency that stops being bundled should drop out of the file, and one
 * that is bundled must be in it.
 */
test('carries its own licence and those of everything it embeds', async ({ page }) => {
  // Behind the session like every other path the daemon serves.
  await openWorkbench(page);
  const response = await page.request.get('/licenses.md');
  expect(response.status()).toBe(200);

  const text = await response.text();

  // yagit's own, first, and the very text at the root of the repository: the
  // build reads that file, so the notice in the binary cannot say something
  // the repository does not.
  const own = readFileSync(join(projectRoot(), 'LICENSE'), 'utf8').trim();
  expect(own).toContain('Copyright (c) 2026 Issa Sanogo and yagit contributors');
  expect(text.startsWith(`# yagit\n\n${own}\n`)).toBe(true);

  expect(text).toContain('## react ');
  expect(text).toContain('## highlight.js ');
  expect(text).toContain('BSD 3-Clause License');

  // The two font families are files the stylesheet points at, not code, and
  // the SIL Open Font License asks that every copy carry the font's copyright
  // notice and the licence itself. Each package's file holds both.
  expect(text).toContain('## @fontsource-variable/inter ');
  expect(text).toContain('The Inter Project Authors');
  expect(text).toContain('## @fontsource-variable/jetbrains-mono ');
  expect(text).toContain('The JetBrains Mono Project Authors');
  expect(text.match(/SIL OPEN FONT LICENSE Version 1\.1/g)).toHaveLength(2);

  // In the page without being a module of it: Tailwind's base stylesheet is
  // written into the CSS, which no bundler's list of modules ever sees.
  expect(text).toContain('## tailwindcss ');
  expect(text).toContain('Copyright (c) Tailwind Labs, Inc.');

  // Linked into the daemon itself, not the page: the same URL has to name
  // them so a redistributed binary still carries the notices BSD-3-Clause asks
  // for without a file beside the executable.
  expect(text).toContain('## github.com/fsnotify/fsnotify');
  expect(text).toContain('## golang.org/x/sys');
  expect(text).toContain('## Go runtime and standard library');
});

/**
 * NOTICE.md says in prose what the binary bundles, and prose is the copy
 * nothing regenerates. Read against the document the binary serves, so a
 * dependency added to the page or to go.mod fails here until the file a
 * redistributor reads names it too.
 */
test('NOTICE.md names every package the binary carries a licence for', async ({ page }) => {
  await openWorkbench(page);
  const text = await (await page.request.get('/licenses.md')).text();
  const notice = readFileSync(join(projectRoot(), 'NOTICE.md'), 'utf8');

  const [frontend, daemon] = text.split('\n# Go dependencies\n');
  if (frontend === undefined || daemon === undefined) {
    throw new Error('the served document has no "# Go dependencies" section to split on');
  }

  const bundled = [...frontend.matchAll(/^## (\S+) - /gm)].map((match) => match[1]);
  const linked = [...daemon.matchAll(/^## (.+)$/gm)].map((match) => match[1]);
  // An empty list would pass every assertion below without reading a line.
  expect(bundled.length).toBeGreaterThan(0);
  expect(linked.length).toBeGreaterThan(0);

  for (const name of bundled) {
    expect(notice, `NOTICE.md does not name ${name}`).toContain(`\`${name}\``);
  }
  for (const name of linked) {
    expect(notice, `NOTICE.md does not name ${name}`).toContain(name);
  }
});

/**
 * The same document, by the road a person takes: the link in the preferences,
 * followed from the keyboard. This is the only gate that follows it into the
 * built binary, where the address answers with the whole list.
 */
test('the preferences open the notices the binary carries', async ({ page }) => {
  await openWorkbench(page);

  await page.getByRole('button', { name: 'Preferences…' }).click();
  const link = page.getByRole('link', { name: 'Open-source notices' });

  const opened = page.waitForEvent('popup');
  await link.focus();
  await page.keyboard.press('Enter');
  const notices = await opened;

  await expect(notices.locator('body')).toContainText('Issa Sanogo and yagit contributors');
  await expect(notices.locator('body')).toContainText('SIL OPEN FONT LICENSE Version 1.1');
  await expect(notices.locator('body')).toContainText('Go runtime and standard library');
});
