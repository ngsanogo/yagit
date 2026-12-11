import type { Commit, CompareResult, Head, Ref } from '../api/types';
import { pluralize } from '../lib/format';

/**
 * One sentence about how far HEAD and another tip have drifted.
 *
 * The counts come from the daemon; this only turns them into English the
 * comparison shows.
 */
export function compareSummary(result: CompareResult): string {
  const here = result.head === '' ? 'HEAD' : result.head;
  const there = result.against_short;
  if (result.ahead === 0 && result.behind === 0) {
    return `${here} and ${there} point at the same commit.`;
  }
  if (result.behind === 0) {
    return `${here} is ${pluralize(result.ahead, 'commit')} ahead of ${there}.`;
  }
  if (result.ahead === 0) {
    return `${here} is ${pluralize(result.behind, 'commit')} behind ${there}.`;
  }
  return (
    `${here} is ${pluralize(result.ahead, 'commit')} ahead of ${there} ` +
    `and ${pluralize(result.behind, 'commit')} behind it.`
  );
}

/**
 * The references HEAD can be compared with: branches, remote branches and
 * tags, less the branch HEAD is on.
 *
 * The other refs a repository holds — notes, a bisect's marks, a stash — are
 * left out, since a notes ref names a tree and the count would only ever
 * answer with git's refusal to read it as a commit.
 */
export function compareCandidates(refs: readonly Ref[], head: Head | undefined): Ref[] {
  const current = head === undefined || head.detached ? undefined : head.name;
  return refs.filter(
    (ref) => ref.kind !== 'other' && !(ref.kind === 'branch' && ref.short_name === current),
  );
}

/**
 * What a comparison opens on when nobody named a reference.
 *
 * The upstream of the branch HEAD is on, where it has one: "what is on the
 * server that I do not have, and the other way round" is the comparison
 * asked most. Otherwise the first candidate, and nothing where there is none.
 */
export function defaultCompareRef(refs: readonly Ref[], head: Head | undefined): string {
  const candidates = compareCandidates(refs, head);
  const branch =
    head === undefined || head.detached
      ? undefined
      : refs.find((ref) => ref.kind === 'branch' && ref.short_name === head.name);
  const upstream = branch?.upstream;
  if (upstream !== undefined && candidates.some((ref) => ref.name === upstream)) {
    return upstream;
  }
  return candidates[0]?.name ?? '';
}

/** Which side of a comparison is open: what the other holds, or what HEAD holds. */
export type CompareSideKey = 'theirs' | 'ours';

/**
 * One side of a comparison: the commits only it holds, and the two tips its
 * patch is read between — from the other side's tip to its own, since the
 * fork.
 */
export interface CompareSide {
  key: CompareSideKey;
  /** The name the side goes by: the reference, or the branch HEAD is on. */
  name: string;
  count: number;
  commits: Commit[];
  from: string;
  to: string;
}

export function compareSides(result: CompareResult): [CompareSide, CompareSide] {
  return [
    {
      key: 'theirs',
      name: result.against_short,
      count: result.behind,
      commits: result.behind_commits,
      from: result.head_sha,
      to: result.against_sha,
    },
    {
      key: 'ours',
      name: result.head === '' ? 'HEAD' : result.head,
      count: result.ahead,
      commits: result.ahead_commits,
      from: result.against_sha,
      to: result.head_sha,
    },
  ];
}

/**
 * The side a comparison opens on: what the other reference would bring in,
 * unless it brings nothing and HEAD is the one that moved.
 */
export function initialSide(result: CompareResult): CompareSideKey {
  return result.behind === 0 && result.ahead > 0 ? 'ours' : 'theirs';
}

/** Said under a list the daemon cut, and nothing under one it did not. */
export function cutNote(side: CompareSide): string | undefined {
  if (side.commits.length >= side.count) {
    return undefined;
  }
  return `Showing the newest ${side.commits.length} of ${pluralize(side.count, 'commit')}.`;
}
