import { describe, expect, it } from 'vitest';

import type { IgnorePlan, IgnoreResult } from '../api/types';

import { describeIgnored, escapePattern, ignoreChoices } from './ignore';

describe('ignoreChoices', () => {
  it('anchors the file, widens to its extension, then to its folder', () => {
    expect(ignoreChoices('logs/debug.log')).toEqual([
      { scope: 'file', label: 'This file', pattern: '/logs/debug.log' },
      { scope: 'extension', label: 'All .log files', pattern: '*.log' },
      { scope: 'folder', label: 'Folder logs/', pattern: '/logs/' },
    ]);
  });

  it('offers no folder for a file at the top', () => {
    expect(ignoreChoices('notes.txt').map((choice) => choice.scope)).toEqual(['file', 'extension']);
  });

  it('reads a leading dot as part of the name, not as an extension', () => {
    expect(ignoreChoices('.env').map((choice) => choice.pattern)).toEqual(['/.env']);
    expect(ignoreChoices('Makefile.').map((choice) => choice.scope)).toEqual(['file']);
  });

  it('takes the last extension of a name with several', () => {
    expect(ignoreChoices('dist/app.tar.gz')[1]?.pattern).toBe('*.gz');
  });
});

describe('escapePattern', () => {
  it('escapes what git would read as pattern syntax', () => {
    expect(escapePattern('notes[1]*?.txt')).toBe('notes\\[1]\\*\\?.txt');
    expect(escapePattern('a\\b')).toBe('a\\\\b');
  });

  it('keeps a trailing space git would otherwise drop', () => {
    expect(escapePattern('draft ')).toBe('draft\\ ');
    expect(escapePattern('two words')).toBe('two words');
  });
});

describe('describeIgnored', () => {
  const plan = { pattern: '*.log', file: '.gitignore' } as IgnorePlan;
  const result = (added: boolean, untracked: number) => ({ added, untracked }) as IgnoreResult;

  it('names the line, and the files that left the index when any did', () => {
    expect(describeIgnored(plan, result(true, 0))).toBe('Added *.log to .gitignore');
    expect(describeIgnored(plan, result(true, 2))).toBe(
      'Added *.log to .gitignore; stopped tracking 2 files',
    );
    expect(describeIgnored(plan, result(false, 1))).toBe(
      '*.log was already in .gitignore; stopped tracking 1 file',
    );
  });
});
