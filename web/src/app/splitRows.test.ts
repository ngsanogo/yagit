import { describe, expect, it } from 'vitest';

import type { DiffLine, DiffLineKind } from '../api/types';
import { splitRows } from './splitRows';

/** A hunk from a compact notation: ' a', '-b', '+c'. */
function hunk(...written: string[]): DiffLine[] {
  const kinds: Record<string, DiffLineKind> = { ' ': 'context', '-': 'removed', '+': 'added' };
  return written.map((line, index) => ({
    kind: kinds[line[0] ?? ' '] ?? 'context',
    text: line.slice(1),
    index,
    old_line: 0,
    new_line: 0,
    no_newline: false,
  }));
}

/** The rows back in the same notation, `old | new`, with `.` for nothing. */
function drawn(lines: DiffLine[]): string[] {
  return splitRows(lines).map((row) => `${row.old?.text ?? '.'} | ${row.new?.text ?? '.'}`);
}

describe('splitRows', () => {
  it('puts a context line on both sides of one row', () => {
    expect(drawn(hunk(' a', ' b'))).toEqual(['a | a', 'b | b']);
  });

  it('pairs each line out with the line that replaced it', () => {
    expect(drawn(hunk(' a', '-b', '-c', '+B', '+C', ' d'))).toEqual([
      'a | a',
      'b | B',
      'c | C',
      'd | d',
    ]);
  });

  it('runs the longer side of a block on alone', () => {
    expect(drawn(hunk('-b', '+B', '+C', '+D'))).toEqual(['b | B', '. | C', '. | D']);
    expect(drawn(hunk('-b', '-c', '+B'))).toEqual(['b | B', 'c | .']);
  });

  it('keeps a pure addition and a pure removal to their own side', () => {
    expect(drawn(hunk(' a', '+new', ' b', '-gone', ' c'))).toEqual([
      'a | a',
      '. | new',
      'b | b',
      'gone | .',
      'c | c',
    ]);
  });

  it('pairs a block the same whichever side git wrote first', () => {
    expect(drawn(hunk('+B', '+C', '-b', '-c'))).toEqual(['b | B', 'c | C']);
  });

  it('gives back every line once on each side it belongs to, in order', () => {
    const lines = hunk(' a', '-b', '+B', '+x', ' c', '-d', '-e', '+E', ' f');
    const rows = splitRows(lines);

    const left = rows.flatMap((row) => (row.old === undefined ? [] : [row.old.index]));
    const right = rows.flatMap((row) => (row.new === undefined ? [] : [row.new.index]));

    expect(left).toEqual(lines.filter((line) => line.kind !== 'added').map((line) => line.index));
    expect(right).toEqual(
      lines.filter((line) => line.kind !== 'removed').map((line) => line.index),
    );
  });
});
