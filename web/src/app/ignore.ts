import type { IgnorePlan, IgnoreResult } from '../api/types';
import { pluralize } from '../lib/format';

import { splitPath } from './ChangeList';

/** The ways the ignore dialog offers to hide an untracked file. */
export type IgnoreScope = 'file' | 'extension' | 'folder';

export interface IgnoreChoice {
  scope: IgnoreScope;
  label: string;
  /** The line as it would stand in the .gitignore at the top of the work tree. */
  pattern: string;
}

/**
 * What a path could be ignored as, most precise first.
 *
 * Every pattern is anchored or wild on purpose. `debug.log` alone would hide a
 * file of that name in every folder; `/debug.log` hides the one that was
 * clicked. A folder is the one the file sits in, and an extension is offered
 * only where the name has one — `.env` is a name, not an extension.
 */
export function ignoreChoices(path: string): IgnoreChoice[] {
  const { directory, name } = splitPath(path);
  const choices: IgnoreChoice[] = [
    { scope: 'file', label: 'This file', pattern: `/${escapePattern(path)}` },
  ];

  const dot = name.lastIndexOf('.');
  if (dot > 0 && dot < name.length - 1) {
    const extension = name.slice(dot);
    choices.push({
      scope: 'extension',
      label: `All ${extension} files`,
      pattern: `*${escapePattern(extension)}`,
    });
  }

  if (directory !== '') {
    choices.push({
      scope: 'folder',
      label: `Folder ${directory}`,
      pattern: `/${escapePattern(directory)}`,
    });
  }

  return choices;
}

/**
 * A literal name, written so git's matcher reads it as one.
 *
 * `*`, `?`, `[` and `\` are pattern syntax, so a file called `notes[1].txt`
 * would otherwise be read as a character class matching `notes1.txt`. A
 * trailing space is dropped by git unless it is escaped, and with it would go
 * the file that was named. Leading `#` and `!` need nothing: every pattern
 * here starts with `/` or `*`.
 */
export function escapePattern(literal: string): string {
  const escaped = literal.replace(/[\\*?[]/g, '\\$&');
  return escaped.endsWith(' ') ? `${escaped.slice(0, -1)}\\ ` : escaped;
}

/** What the toast says an ignore did: the line, the untracking, or both. */
export function describeIgnored(plan: IgnorePlan, result: IgnoreResult): string {
  const line = result.added
    ? `Added ${plan.pattern} to ${plan.file}`
    : `${plan.pattern} was already in ${plan.file}`;
  if (result.untracked === 0) {
    return line;
  }
  return `${line}; stopped tracking ${pluralize(result.untracked, 'file')}`;
}
