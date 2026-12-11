import { describe, expect, it } from 'vitest';

import type { RefKind } from '../api/types';
import { decorationBadge, foldDecorations, SHOWN_DECORATIONS } from './decorations';

const kinds = new Map<string, RefKind>([
  ['main', 'branch'],
  ['feature/login', 'branch'],
  ['origin/main', 'remote'],
  ['origin/HEAD', 'remote'],
  ['v1.0', 'tag'],
]);

describe('decorationBadge', () => {
  it('reads git’s prefixes', () => {
    expect(decorationBadge('HEAD -> main', kinds)).toMatchObject({
      kind: 'head',
      name: 'main',
      current: true,
    });
    expect(decorationBadge('HEAD', kinds)).toMatchObject({ kind: 'head', name: 'HEAD' });
    expect(decorationBadge('tag: v1.0', kinds)).toMatchObject({ kind: 'tag', name: 'v1.0' });
  });

  it('takes a branch with a slash in its name for the branch it is', () => {
    expect(decorationBadge('feature/login', kinds).kind).toBe('branch');
    expect(decorationBadge('origin/main', kinds).kind).toBe('remote');
  });

  it('draws git’s own markers as markers, unless a branch bears the name', () => {
    expect(decorationBadge('grafted', kinds).kind).toBe('marker');
    expect(decorationBadge('replaced', kinds).kind).toBe('marker');
    expect(decorationBadge('grafted', new Map([['grafted', 'branch']])).kind).toBe('branch');
  });

  it('guesses from the slash only for a name the references do not hold yet', () => {
    expect(decorationBadge('upstream/next').kind).toBe('remote');
    expect(decorationBadge('next').kind).toBe('branch');
  });
});

describe('foldDecorations', () => {
  it('draws every reference while there is at most one more than the row shows', () => {
    const decorations = ['HEAD -> main', 'origin/main', 'tag: v1.0'];
    expect(decorations).toHaveLength(SHOWN_DECORATIONS + 1);

    const { shown, folded } = foldDecorations(decorations, kinds);
    expect(shown.map((badge) => badge.decoration)).toEqual([
      'HEAD -> main',
      'tag: v1.0',
      'origin/main',
    ]);
    expect(folded).toEqual([]);
  });

  it('counts the rest past that, keeping what is checked out and the branches', () => {
    const { shown, folded } = foldDecorations(
      ['origin/main', 'origin/HEAD', 'HEAD -> main', 'tag: v1.0', 'feature/login'],
      kinds,
    );
    expect(shown.map((badge) => badge.name)).toEqual(['main', 'feature/login']);
    // Kinds in rank order, and git's own order within a kind.
    expect(folded.map((badge) => badge.name)).toEqual(['v1.0', 'origin/main', 'origin/HEAD']);
  });
});
