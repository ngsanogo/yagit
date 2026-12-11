import { api } from '../api/client';
import type { Ref, RefKind } from '../api/types';
import { Badge, RefBadge } from '../components/Badge';

/**
 * The references a commit row carries, read as badges.
 *
 * `%D` writes them as `HEAD -> main`, `origin/main`, `tag: v1.0`. The prefixes
 * are git's own words, and stripping them here rather than in the parser keeps
 * the API answering exactly what git said — the interface is where a
 * presentation decision belongs.
 */

/**
 * The repository's references, as one query every reader shares: the history
 * panel lists them, and the rows and the commit pane read what kind of
 * reference each decoration is from the same answer.
 */
export function refsQuery(repositoryId: string) {
  return {
    queryKey: ['refs', repositoryId],
    queryFn: () => api.refs(repositoryId),
  };
}

/** What each reference's short name is: branch, remote, tag or other. */
export function refKinds(refs: readonly Ref[] | undefined): ReadonlyMap<string, RefKind> {
  return new Map((refs ?? []).map((ref) => [ref.short_name, ref.kind]));
}

export interface Decoration {
  /** git's own string, unique on its row. */
  decoration: string;
  /** A reference, or `marker` for a word git adds that names none. */
  kind: 'head' | 'branch' | 'remote' | 'tag' | 'marker';
  name: string;
  current?: boolean;
}

/**
 * The words `%D` prints beside the references that are not references: git
 * marks a shallow clone's boundary and a replaced commit this way. Drawn as a
 * branch, "grafted" read as a branch nobody made.
 */
const MARKERS: Record<string, string> = {
  grafted: 'This clone is shallow: git fetched none of this commit’s parents.',
  replaced: 'git replace stands another object in for this commit.',
};

/**
 * Turns one entry of git's decoration into a badge.
 *
 * Whether a name is a local branch or a remote one is read from the
 * repository's references. A slash says nothing: `feature/login` is as
 * ordinary a branch name as there is, and reading every name with a slash as
 * remote drew half a team's branches with the wrong icon and colour. The
 * slash stays only as the guess for a name the references do not hold yet,
 * the moment between a fetch and the list that follows it.
 */
export function decorationBadge(
  decoration: string,
  kinds: ReadonlyMap<string, RefKind> = new Map(),
): Decoration {
  if (decoration.startsWith('HEAD -> ')) {
    return { decoration, kind: 'head', name: decoration.slice('HEAD -> '.length), current: true };
  }
  if (decoration === 'HEAD') {
    return { decoration, kind: 'head', name: 'HEAD', current: true };
  }
  if (decoration.startsWith('tag: ')) {
    return { decoration, kind: 'tag', name: decoration.slice('tag: '.length) };
  }
  const known = kinds.get(decoration);
  if (known === 'branch' || known === 'remote' || known === 'tag') {
    return { decoration, kind: known, name: decoration };
  }
  // After the references: a branch may be called "grafted", and then it is
  // one.
  if (Object.hasOwn(MARKERS, decoration)) {
    return { decoration, kind: 'marker', name: decoration };
  }
  return { decoration, kind: decoration.includes('/') ? 'remote' : 'branch', name: decoration };
}

/** One decoration, drawn: a reference's badge, or a marker's word. */
export function DecorationBadge({ badge }: { badge: Decoration }) {
  if (badge.kind === 'marker') {
    return (
      <Badge className="shrink-0" title={MARKERS[badge.name]}>
        {badge.name}
      </Badge>
    );
  }
  return <RefBadge kind={badge.kind} name={badge.name} current={badge.current} />;
}

/**
 * The order badges are drawn in when a row has more than it can show: what is
 * checked out, then the branches somebody works on, the tags that name
 * releases, the remote copies, which usually repeat a branch, and last git's
 * own markers.
 */
const RANK: Record<Decoration['kind'], number> = {
  head: 0,
  branch: 1,
  tag: 2,
  remote: 3,
  marker: 4,
};

/**
 * How many references a row of the history draws before it counts the rest.
 *
 * The tip of a busy branch carries four or five — HEAD, the branch, its
 * remote copy, the remote's HEAD, a tag — and drawn whole they leave the
 * subject no room. Shortened to fit, every name became two letters and an
 * ellipsis, which names nothing. Two whole names and a count do; the commit's
 * own pane still lists every one.
 */
export const SHOWN_DECORATIONS = 2;

/**
 * Splits a row's references into the badges drawn and the ones counted.
 *
 * One more than SHOWN_DECORATIONS is drawn rather than folded: a count of one
 * takes the room the badge it hides would have.
 */
export function foldDecorations(
  decorations: readonly string[],
  kinds: ReadonlyMap<string, RefKind>,
): { shown: Decoration[]; folded: Decoration[] } {
  // Sorted on a copy and by rank alone, so badges of one kind keep the order
  // git printed them in: the sort is stable.
  const badges = decorations
    .map((decoration) => decorationBadge(decoration, kinds))
    .sort((left, right) => RANK[left.kind] - RANK[right.kind]);

  if (badges.length <= SHOWN_DECORATIONS + 1) {
    return { shown: badges, folded: [] };
  }
  return { shown: badges.slice(0, SHOWN_DECORATIONS), folded: badges.slice(SHOWN_DECORATIONS) };
}
