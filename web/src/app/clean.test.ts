import { describe, expect, it } from 'vitest';

import { CLEAN_NAMED, cleanLosses, describeCleaned } from './clean';

describe('cleanLosses', () => {
  it('says a folder is one, and names a file as it is', () => {
    expect(cleanLosses(['build/', 'notes.txt'])).toEqual([
      'build/ — the folder, and what git would remove in it',
      'notes.txt',
    ]);
  });

  it('names the first few and counts the rest', () => {
    const paths = Array.from({ length: CLEAN_NAMED + 3 }, (_, index) => `f${index}.txt`);
    const losses = cleanLosses(paths as [string, ...string[]]);

    expect(losses).toHaveLength(CLEAN_NAMED + 1);
    expect(losses.at(-1)).toBe('and 3 other paths');
  });
});

describe('describeCleaned', () => {
  it('names one path, and counts several', () => {
    expect(describeCleaned(['build/'])).toBe('Removed build/');
    expect(describeCleaned(['a', 'b'])).toBe('Removed 2 paths git does not track');
  });
});
