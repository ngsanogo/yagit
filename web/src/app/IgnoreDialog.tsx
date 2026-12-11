import { useQuery } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';

import { api } from '../api/client';
import type { FileStatus, IgnorePlan } from '../api/types';
import { Button } from '../components/Button';
import { Dialog } from '../components/Dialog';
import { Field } from '../components/Field';
import { GitCommand } from '../components/GitCommand';
import { SegmentedControl } from '../components/SegmentedControl';
import { Spinner } from '../components/Spinner';
import { errorSummary } from '../lib/errorDisplay';
import { pluralize } from '../lib/format';

import { ignoreChoices, type IgnoreScope } from './ignore';

/** How many of the hidden paths are named before the rest become a count. */
const NAMED = 8;

/** How long the line has to sit still before git is asked what it matches. */
const SETTLE_MS = 200;

/**
 * Hides an untracked file by adding a line to the .gitignore at the top of
 * the work tree.
 *
 * Nothing is written until the list under the line says what it would hide,
 * and that list is git's own answer for the exact line in the box: a pattern
 * is easy to get subtly wrong, and the files it catches are how it is read.
 * The line goes in a file that is committed with the project, which is why it
 * shows up in the changes list afterwards.
 */
export function IgnoreDialog({
  repositoryId,
  file,
  busy,
  onCancel,
  onConfirm,
}: {
  repositoryId: string;
  file: FileStatus;
  busy: boolean;
  onCancel: () => void;
  /** untrack: also take the tracked files the line matches out of the index. */
  onConfirm: (plan: IgnorePlan, untrack: boolean) => void;
}) {
  const choices = ignoreChoices(file.path);
  // On for a file git tracks, which is the one case where the line alone
  // would do nothing to the row that was clicked; off otherwise, so a
  // pattern that happens to match a tracked file somewhere else does not
  // take it out of the repository without being asked.
  const [untrack, setUntrack] = useState(file.kind !== 'untracked');
  const [scope, setScope] = useState<IgnoreScope | 'custom'>('file');
  const [pattern, setPattern] = useState(choices[0]?.pattern ?? '');
  const settled = useSettled(pattern, SETTLE_MS);
  const fieldRef = useRef<HTMLInputElement>(null);

  const plan = useQuery({
    queryKey: ['ignore-plan', repositoryId, settled],
    queryFn: () => api.ignorePlan(repositoryId, settled),
    enabled: settled.trim() !== '',
    // A refusal is about the line, not the network: asking again changes
    // nothing until the line does.
    retry: false,
    staleTime: 0,
    refetchOnWindowFocus: false,
  });

  // The answer on screen has to be for the line in the box. Between a
  // keystroke and the next answer it is not, and confirming then would write
  // a line nobody was shown the effect of.
  const current = settled === pattern && plan.data?.pattern === pattern ? plan.data : undefined;
  const refusal =
    settled === pattern && plan.isError
      ? (errorSummary(plan.error) ?? plan.error.message)
      : undefined;
  const untracking = untrack && current !== undefined && current.tracked_count > 0;

  return (
    <Dialog
      open
      onClose={onCancel}
      title={`Ignore ${file.path}?`}
      description="Adds a line to the .gitignore at the top of the repository, so git stops listing the untracked files it matches. That file is committed with the project, so the line is shared with everyone who clones it. A file git already tracks stays listed until it is untracked."
      initialFocus={fieldRef}
      busy={busy}
      footer={
        <>
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancel
          </Button>
          <Button
            variant="primary"
            loading={busy}
            disabled={current === undefined || (current.already && !untracking)}
            onClick={() => {
              if (current !== undefined) {
                onConfirm(current, untracking);
              }
            }}
          >
            {confirmLabel(current, untracking)}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-3">
        <SegmentedControl
          label="What to ignore"
          value={scope}
          disabled={busy}
          onChange={(next) => {
            setScope(next);
            const chosen = choices.find((choice) => choice.scope === next);
            if (chosen !== undefined) {
              setPattern(chosen.pattern);
            } else {
              fieldRef.current?.focus();
            }
          }}
          segments={[
            ...choices.map((choice) => ({ value: choice.scope, label: choice.label })),
            { value: 'custom' as const, label: 'Pattern' },
          ]}
        />

        <Field
          ref={fieldRef}
          label="Line added to .gitignore"
          value={pattern}
          spellCheck={false}
          autoComplete="off"
          disabled={busy}
          onChange={(event) => {
            const typed = event.target.value;
            setPattern(typed);
            setScope(choices.find((choice) => choice.pattern === typed)?.scope ?? 'custom');
          }}
          {...(refusal === undefined ? {} : { error: refusal })}
        />

        <Effect
          plan={current}
          pending={pattern.trim() !== '' && refusal === undefined && current === undefined}
        />

        {current !== undefined && current.tracked_count > 0 && (
          <Tracked plan={current} untrack={untrack} busy={busy} onUntrack={setUntrack} />
        )}
      </div>
    </Dialog>
  );
}

function confirmLabel(plan: IgnorePlan | undefined, untracking: boolean): string {
  if (!untracking) {
    return 'Add to .gitignore';
  }
  return plan?.already === true ? 'Stop tracking' : 'Ignore and stop tracking';
}

/**
 * The tracked files the line names and cannot hide, and the one way to change
 * that: taking them out of the index.
 *
 * The consequence that matters is not on this machine. The files stay on
 * disk here; the commit that records them as deleted deletes them from the
 * work tree of everyone who pulls it, which is the sentence a person needs
 * before ticking this for a configuration file their colleagues rely on.
 */
function Tracked({
  plan,
  untrack,
  busy,
  onUntrack,
}: {
  plan: IgnorePlan;
  untrack: boolean;
  busy: boolean;
  onUntrack: (untrack: boolean) => void;
}) {
  const named = plan.tracked.slice(0, NAMED);
  const rest = plan.tracked_count - named.length;
  return (
    <div className="flex flex-col gap-2 rounded-md border border-line px-3 py-2">
      <p className="text-xs text-ink-muted">
        {plan.tracked_count === 1
          ? 'Git already tracks a file this line matches, so it stays listed whatever .gitignore says:'
          : `Git already tracks ${pluralize(plan.tracked_count, 'file')} this line matches, so they stay listed whatever .gitignore says:`}
      </p>
      <ul className="max-h-28 overflow-auto">
        {named.map((path) => (
          <li key={path} className="truncate font-mono text-xs text-ink" title={path}>
            {path}
          </li>
        ))}
        {rest > 0 && <li className="text-xs text-ink-subtle">and {pluralize(rest, 'other')}</li>}
      </ul>
      <label className="flex cursor-pointer items-center gap-1.5 text-xs text-ink">
        <input
          type="checkbox"
          checked={untrack}
          disabled={busy}
          onChange={(event) => onUntrack(event.target.checked)}
          className="accent-accent"
        />
        {plan.tracked_count === 1 ? 'Stop tracking it' : 'Stop tracking them'}, keeping{' '}
        {plan.tracked_count === 1 ? 'the file' : 'the files'} on this disk
      </label>
      {untrack && (
        <>
          <p className="text-xs text-ink-muted">
            The next commit records {plan.tracked_count === 1 ? 'it' : 'them'} as deleted, and git
            deletes {plan.tracked_count === 1 ? 'it' : 'them'} from the work tree of anyone who
            pulls that commit.
          </p>
          <div className="flex flex-col gap-1.5">
            <p className="text-xs font-medium text-ink-muted">yagit will also run</p>
            <GitCommand command={plan.untrack_command} />
          </div>
        </>
      )}
    </div>
  );
}

/** What the line in the box would hide, as git answered it. */
function Effect({ plan, pending }: { plan: IgnorePlan | undefined; pending: boolean }) {
  if (plan === undefined) {
    return pending ? (
      <div className="flex items-center gap-2 text-xs text-ink-muted">
        <Spinner size={12} label="Asking git which files the line matches" />
        <span>Asking git which files the line matches</span>
      </div>
    ) : null;
  }

  if (plan.already) {
    return (
      <p className="text-xs text-ink-muted">
        This line is already in {plan.file}, so adding it would change nothing.
        {plan.count > 0 &&
          ' The files it names are still listed because a later line starting with ! brings them back.'}
      </p>
    );
  }

  if (plan.count === 0) {
    return (
      <p className="text-xs text-ink-muted">
        No untracked file listed now matches this line. It would still hide any that appear later.
      </p>
    );
  }

  const named = plan.hidden.slice(0, NAMED);
  const rest = plan.count - named.length;
  return (
    <div className="flex flex-col gap-1.5">
      <p className="text-xs font-medium text-ink-muted">
        Hides {pluralize(plan.count, 'untracked file')} from the changes list
      </p>
      <ul className="max-h-40 overflow-auto rounded-md border border-line bg-sunken px-2.5 py-1.5">
        {named.map((path) => (
          <li key={path} className="truncate font-mono text-xs text-ink" title={path}>
            {path}
          </li>
        ))}
        {rest > 0 && <li className="text-xs text-ink-subtle">and {pluralize(rest, 'other')}</li>}
      </ul>
    </div>
  );
}

/** The value once it has stopped changing for `delay` milliseconds. */
function useSettled(value: string, delay: number): string {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setSettled(value), delay);
    return () => window.clearTimeout(timer);
  }, [value, delay]);
  return settled;
}
