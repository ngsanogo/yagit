import type { DiffLine } from '../api/types';

/**
 * One row of a side-by-side diff: what the old file holds there, on the left,
 * and what the new one holds, on the right. A side with nothing across from
 * the other is absent rather than an empty line: an addition has no old line,
 * and drawing one would number a line the file never had.
 */
export interface SplitRow {
  old?: DiffLine;
  new?: DiffLine;
}

/**
 * The lines of a hunk, paired for drawing side by side.
 *
 * A context line is on both sides, so it is one row with itself on each. A
 * run of changed lines is a block, and inside it the lines removed and the
 * lines added are paired in order: the first line out across from the first
 * line in, which is the line that replaced it whenever the block is an edit.
 * The longer side runs on alone. git writes a block's removals before its
 * additions, and the pairing does not depend on it: each side keeps its own
 * order, so a block written the other way pairs the same.
 *
 * Every line given comes back exactly once on each side it belongs to, in
 * order — what a reader scrolling either column sees is that side's file.
 */
export function splitRows(lines: readonly DiffLine[]): SplitRow[] {
  const rows: SplitRow[] = [];
  let removed: DiffLine[] = [];
  let added: DiffLine[] = [];

  function closeBlock() {
    for (let at = 0; at < Math.max(removed.length, added.length); at++) {
      const row: SplitRow = {};
      const before = removed[at];
      const after = added[at];
      if (before !== undefined) {
        row.old = before;
      }
      if (after !== undefined) {
        row.new = after;
      }
      rows.push(row);
    }
    removed = [];
    added = [];
  }

  for (const line of lines) {
    switch (line.kind) {
      case 'removed':
        removed.push(line);
        break;
      case 'added':
        added.push(line);
        break;
      case 'context':
        closeBlock();
        rows.push({ old: line, new: line });
        break;
    }
  }
  closeBlock();

  return rows;
}
