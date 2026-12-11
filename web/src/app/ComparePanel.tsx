import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';

import { api } from '../api/client';
import type { CompareResult, Head, Ref } from '../api/types';
import { CloseButton } from '../components/CloseButton';
import { EmptyState } from '../components/EmptyState';
import { Panel } from '../components/Panel';
import { QueryErrorState } from '../components/PanelState';
import { SegmentedControl } from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { Spinner } from '../components/Spinner';
import { refusalHeading } from '../lib/errorDisplay';
import {
  compareCandidates,
  compareSides,
  compareSummary,
  cutNote,
  defaultCompareRef,
  initialSide,
  type CompareSide,
  type CompareSideKey,
} from './compare';
import { keepAcrossWhitespace, useWhitespace } from './diffOptions';
import { ReadOnlyPatch } from './DiffView';
import { HistoryRow } from './FileHistory';

/**
 * HEAD beside another reference: the commits each holds that the other does
 * not, and what either side changed since the two forked.
 *
 * In the slot under the history rather than a dialog, because it is read the
 * way a commit is — a list and a patch — and it leads to commits: a row opens
 * that commit in this same slot. Merging and rebasing keep their one place, the
 * branch's menu; this is the reading that comes before either.
 */
export function ComparePanel({
  repositoryId,
  refs,
  head,
  requested,
  onCompare,
  onSelectCommit,
  onFileHistory,
  onBlame,
  onClose,
}: {
  repositoryId: string;
  /** Undefined until the references have been read. */
  refs: readonly Ref[] | undefined;
  head: Head | undefined;
  /**
   * Full name of the reference HEAD is compared with, or empty for the
   * default — resolved here rather than where the panel was opened, because
   * the references may not have been read yet when it was.
   */
  requested: string;
  onCompare: (ref: string) => void;
  /** reachedFrom names the compared reference when only it holds the commit. */
  onSelectCommit: (sha: string, reachedFrom: string | undefined) => void;
  onFileHistory: (path: string, revision: string) => void;
  onBlame: (path: string, revision: string) => void;
  onClose: () => void;
}) {
  const candidates = compareCandidates(refs ?? [], head);
  const against =
    requested !== '' && candidates.some((ref) => ref.name === requested)
      ? requested
      : defaultCompareRef(refs ?? [], head);
  const options = candidates.map((ref) => ({
    value: ref.name,
    label:
      ref.kind === 'remote'
        ? `${ref.short_name} (remote)`
        : ref.kind === 'tag'
          ? `${ref.short_name} (tag)`
          : ref.short_name,
  }));

  const comparison = useQuery({
    queryKey: ['compare', repositoryId, against],
    queryFn: () => api.compare(repositoryId, against),
    enabled: against !== '',
  });

  return (
    <Panel
      title="Compare"
      className="h-full min-h-0"
      flush
      actions={
        <div className="flex min-w-0 items-center gap-2">
          {options.length > 0 && (
            <Select
              label={`Compare ${head === undefined || head.detached ? 'HEAD' : head.name} with`}
              hideLabel
              className="w-56"
              options={options}
              value={against}
              onChange={(event) => onCompare(event.target.value)}
            />
          )}
          <CloseButton label="Close the comparison" onClose={onClose} />
        </div>
      }
    >
      {refs === undefined ? (
        <div className="flex h-full items-center justify-center">
          <Spinner label="Reading the references" />
        </div>
      ) : options.length === 0 ? (
        <EmptyState
          title="Nothing to compare with"
          description="This repository has no other branch, remote branch or tag."
        />
      ) : comparison.isPending ? (
        <div className="flex h-full items-center justify-center">
          <Spinner label="Comparing" />
        </div>
      ) : comparison.isError ? (
        <QueryErrorState
          title={refusalHeading(comparison.error) ?? 'Could not compare'}
          error={comparison.error}
          retry={comparison}
        />
      ) : (
        <Comparison
          // Keyed by the two tips, so the side chosen for one comparison is
          // not carried into another where it may hold nothing.
          key={`${comparison.data.head_sha}..${comparison.data.against_sha}`}
          repositoryId={repositoryId}
          result={comparison.data}
          onSelectCommit={onSelectCommit}
          onFileHistory={onFileHistory}
          onBlame={onBlame}
        />
      )}
    </Panel>
  );
}

function Comparison({
  repositoryId,
  result,
  onSelectCommit,
  onFileHistory,
  onBlame,
}: {
  repositoryId: string;
  result: CompareResult;
  onSelectCommit: (sha: string, reachedFrom: string | undefined) => void;
  onFileHistory: (path: string, revision: string) => void;
  onBlame: (path: string, revision: string) => void;
}) {
  const [chosen, choose] = useState<CompareSideKey>(() => initialSide(result));
  const sides = compareSides(result);
  const side = sides.find((candidate) => candidate.key === chosen) ?? sides[0];
  const other = sides.find((candidate) => candidate.key !== side.key) ?? sides[1];
  const same = result.ahead === 0 && result.behind === 0;

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-line px-3 py-2">
        <p className="text-sm text-ink" aria-live="polite">
          {compareSummary(result)}
        </p>
        {!same && (
          <SegmentedControl
            label="Commits shown"
            segments={sides.map((candidate) => ({
              value: candidate.key,
              label: `Only on ${candidate.name}`,
              badge: <span className="tabular-nums">{candidate.count}</span>,
            }))}
            value={side.key}
            onChange={choose}
          />
        )}
      </div>

      {same ? (
        <EmptyState
          title="Nothing to compare"
          description="Both point at the same commit, so neither holds anything the other does not."
        />
      ) : (
        <div className="flex min-h-0 flex-1">
          <div className="flex w-72 shrink-0 flex-col border-r border-line">
            {side.count === 0 ? (
              <EmptyState
                compact
                title={`Nothing only on ${side.name}`}
                description={`Every commit on ${side.name} is also on ${other.name}.`}
              />
            ) : (
              <ul
                className="min-h-0 flex-1 overflow-auto"
                aria-label={`Commits only on ${side.name}`}
              >
                {side.commits.map((commit) => (
                  <HistoryRow
                    key={commit.sha}
                    commit={commit}
                    onSelect={() =>
                      onSelectCommit(commit.sha, side.key === 'theirs' ? result.against : undefined)
                    }
                  />
                ))}
                {cutNote(side) !== undefined && (
                  <li className="px-3 py-2 text-2xs text-ink-subtle">{cutNote(side)}</li>
                )}
              </ul>
            )}
          </div>

          <div className="relative min-w-0 flex-1">
            {side.count > 0 && (
              <SideChanges
                repositoryId={repositoryId}
                side={side}
                other={other}
                onFileHistory={onFileHistory}
                onBlame={onBlame}
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
}

/**
 * What one side changed since the fork, as one patch.
 *
 * Keyed by object names, which never change what they name: the answer is
 * kept for as long as the cache holds it, and a branch that moves asks for a
 * new pair rather than a fresher copy of this one.
 */
function SideChanges({
  repositoryId,
  side,
  other,
  onFileHistory,
  onBlame,
}: {
  repositoryId: string;
  side: CompareSide;
  other: CompareSide;
  onFileHistory: (path: string, revision: string) => void;
  onBlame: (path: string, revision: string) => void;
}) {
  const [whitespace, toggleWhitespace] = useWhitespace();
  const queryKey = ['fork-diff', repositoryId, side.from, side.to, whitespace] as const;
  const changes = useQuery({
    queryKey,
    queryFn: () => api.compareDiff(repositoryId, side.from, side.to, whitespace),
    staleTime: Infinity,
    placeholderData: keepAcrossWhitespace(queryKey),
  });

  if (changes.isPending) {
    return (
      <div className="flex h-full items-center justify-center">
        <Spinner label={`Reading what ${side.name} changed`} />
      </div>
    );
  }
  if (changes.isError) {
    return (
      <QueryErrorState
        title={refusalHeading(changes.error) ?? `Could not read what ${side.name} changed`}
        error={changes.error}
        retry={changes}
      />
    );
  }
  if (changes.data.files.length === 0) {
    return (
      <EmptyState
        title="No change in any file"
        description={`The commits only on ${side.name} leave every file as it was where it forked from ${other.name} — a revert, or a change made on both sides.`}
      />
    );
  }

  // Absolute fill — see CommitDetails: a tall patch otherwise grows the page
  // rather than scrolling inside the slot.
  return (
    <div className="absolute inset-0 overflow-auto">
      <ReadOnlyPatch
        files={changes.data.files}
        repositoryId={repositoryId}
        revision={side.to}
        base={changes.data.base}
        whitespace={whitespace}
        onToggleWhitespace={toggleWhitespace}
        onFileHistory={(path) => onFileHistory(path, side.to)}
        onBlame={(path) => onBlame(path, side.to)}
      />
    </div>
  );
}
