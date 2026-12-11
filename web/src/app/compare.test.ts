import { describe, expect, it } from 'vitest';

import type { Commit, CompareResult, Head, Ref } from '../api/types';
import {
  compareCandidates,
  compareSides,
  compareSummary,
  cutNote,
  defaultCompareRef,
  initialSide,
} from './compare';

function result(overrides: Partial<CompareResult> = {}): CompareResult {
  return {
    head: 'topic',
    against: 'refs/heads/main',
    against_short: 'main',
    ahead: 0,
    behind: 0,
    head_sha: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    against_sha: 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
    ahead_commits: [],
    behind_commits: [],
    ...overrides,
  };
}

describe('compareSummary', () => {
  it('names two tips that match', () => {
    expect(compareSummary(result())).toBe('topic and main point at the same commit.');
  });

  it('names only ahead', () => {
    expect(compareSummary(result({ ahead: 2 }))).toBe('topic is 2 commits ahead of main.');
  });

  it('names only behind', () => {
    expect(compareSummary(result({ behind: 1 }))).toBe('topic is 1 commit behind main.');
  });

  it('names both sides', () => {
    expect(compareSummary(result({ ahead: 2, behind: 1 }))).toBe(
      'topic is 2 commits ahead of main and 1 commit behind it.',
    );
  });

  it('says HEAD when detached', () => {
    expect(compareSummary(result({ head: '', ahead: 1 }))).toBe('HEAD is 1 commit ahead of main.');
  });
});

function ref(kind: Ref['kind'], name: string, upstream?: string): Ref {
  const prefix = { branch: 'refs/heads/', remote: 'refs/remotes/', tag: 'refs/tags/', other: '' }[
    kind
  ];
  return {
    name: prefix + name,
    short_name: name,
    kind,
    sha: 'c'.repeat(40),
    ...(upstream === undefined ? {} : { upstream }),
    ahead: 0,
    behind: 0,
    gone: false,
  };
}

const onTopic: Head = { sha: 'a'.repeat(40), name: 'topic', detached: false };

describe('compareCandidates', () => {
  it('leaves out the branch HEAD is on and refs that name no commit', () => {
    const refs = [
      ref('branch', 'topic'),
      ref('branch', 'main'),
      ref('remote', 'origin/main'),
      ref('tag', 'v1'),
      ref('other', 'refs/notes/commits'),
    ];
    expect(compareCandidates(refs, onTopic).map((candidate) => candidate.short_name)).toEqual([
      'main',
      'origin/main',
      'v1',
    ]);
  });

  it('keeps every branch while HEAD is detached', () => {
    const detached: Head = { sha: 'a'.repeat(40), name: 'HEAD', detached: true };
    expect(compareCandidates([ref('branch', 'topic')], detached)).toHaveLength(1);
  });
});

describe('defaultCompareRef', () => {
  it('opens on the upstream of the branch HEAD is on', () => {
    const refs = [
      ref('branch', 'main'),
      ref('branch', 'topic', 'refs/remotes/origin/topic'),
      ref('remote', 'origin/topic'),
    ];
    expect(defaultCompareRef(refs, onTopic)).toBe('refs/remotes/origin/topic');
  });

  it('falls back to the first candidate without an upstream, or one that is gone', () => {
    const refs = [ref('branch', 'topic', 'refs/remotes/origin/topic'), ref('branch', 'main')];
    expect(defaultCompareRef(refs, onTopic)).toBe('refs/heads/main');
  });

  it('answers nothing where there is nothing to compare with', () => {
    expect(defaultCompareRef([ref('branch', 'topic')], onTopic)).toBe('');
  });
});

function commit(subject: string): Commit {
  return {
    sha: subject.padEnd(40, '0'),
    parents: [],
    author: 'Ada',
    date: '2026-01-01T00:00:00Z',
    subject,
    refs: [],
  };
}

describe('compareSides', () => {
  it('reads each side from the other tip to its own', () => {
    const [theirs, ours] = compareSides(
      result({ ahead: 1, behind: 2, ahead_commits: [commit('a')], behind_commits: [commit('b')] }),
    );
    expect(theirs).toMatchObject({ key: 'theirs', name: 'main', count: 2 });
    expect(theirs.from).toBe('a'.repeat(40));
    expect(theirs.to).toBe('b'.repeat(40));
    expect(ours).toMatchObject({ key: 'ours', name: 'topic', count: 1 });
    expect(ours.from).toBe('b'.repeat(40));
    expect(ours.to).toBe('a'.repeat(40));
  });

  it('names HEAD when detached', () => {
    expect(compareSides(result({ head: '' }))[1].name).toBe('HEAD');
  });
});

describe('initialSide', () => {
  it('opens on what the other reference brings', () => {
    expect(initialSide(result({ ahead: 3, behind: 1 }))).toBe('theirs');
  });

  it('opens on HEAD when only HEAD moved', () => {
    expect(initialSide(result({ ahead: 3 }))).toBe('ours');
  });
});

describe('cutNote', () => {
  it('says nothing when the whole side is listed', () => {
    expect(cutNote(compareSides(result({ behind: 1, behind_commits: [commit('b')] }))[0])).toBe(
      undefined,
    );
  });

  it('names how much of a long side is shown', () => {
    expect(cutNote(compareSides(result({ behind: 340, behind_commits: [commit('b')] }))[0])).toBe(
      'Showing the newest 1 of 340 commits.',
    );
  });
});
