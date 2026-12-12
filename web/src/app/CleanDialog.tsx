import type { CleanPlan } from '../api/types';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { cleanLosses } from './clean';

/** A clean plan that has something in it, and the switch it was read with. */
export interface CleanRequest extends CleanPlan {
  ignored: boolean;
  paths: [string, ...string[]];
  commands: [string, ...string[]];
}

/**
 * Narrows a plan to one worth asking about: git listed at least one path, so
 * there is a command to show. Anything else is nothing to clean.
 */
export function cleanRequestOf(plan: CleanPlan, ignored: boolean): CleanRequest | undefined {
  const [path, ...paths] = plan.paths;
  const [command, ...commands] = plan.commands;
  if (path === undefined || command === undefined) {
    return undefined;
  }
  return { ...plan, ignored, paths: [path, ...paths], commands: [command, ...commands] };
}

/**
 * The confirmation for `git clean`.
 *
 * It opens on git's own dry run, and the list it names is the whole work
 * tree's rather than the rows on screen: folders go whole, empty ones
 * included, which the changes list never shows. The removal is leased on that
 * list, so a file written while the box is open is refused rather than
 * removed with the rest.
 *
 * Ignored files are a switch on the box, and switching it reads the dry run
 * again: the list and the command both change with `-x`.
 */
export function CleanDialog({
  request,
  busy,
  planning,
  onIgnoredChange,
  onCancel,
  onConfirm,
}: {
  request: CleanRequest;
  busy: boolean;
  /** True while the switch is re-reading the dry run. */
  planning: boolean;
  onIgnoredChange: (ignored: boolean) => void;
  onCancel: () => void;
  onConfirm: (request: CleanRequest) => void;
}) {
  return (
    <ConfirmDialog
      open
      destructive
      title={request.ignored ? 'Remove untracked and ignored files?' : 'Remove untracked files?'}
      description="Everything git clean lists in this work tree, whatever the filter shows. A nested repository stays where it is."
      command={request.commands}
      losing={cleanLosses(request.paths)}
      confirmLabel="Clean"
      busy={busy}
      confirmDisabled={planning}
      onCancel={onCancel}
      onConfirm={() => onConfirm(request)}
    >
      <label className="flex items-start gap-2 text-xs text-ink-muted">
        <input
          type="checkbox"
          checked={request.ignored}
          disabled={busy || planning}
          onChange={(event) => onIgnoredChange(event.target.checked)}
          className="mt-0.5 accent-accent"
        />
        <span>
          Include ignored files
          <span className="block text-ink-subtle">
            What the ignore rules hide: build output, dependencies, and local settings such as .env
            files.
          </span>
        </span>
      </label>
    </ConfirmDialog>
  );
}
