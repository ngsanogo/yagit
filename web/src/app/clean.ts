import { pluralize } from '../lib/format';

/**
 * How many of the paths a clean would remove the confirmation names one by
 * one. The rest are counted, and every one of them is still in the command
 * underneath.
 */
export const CLEAN_NAMED = 8;

/**
 * What a clean takes away, in the words the confirmation lists it in.
 *
 * A folder is said to be one, because `build/` on its own reads as a file
 * with an odd name and it is everything git would remove inside it.
 */
export function cleanLosses(paths: readonly [string, ...string[]]): [string, ...string[]] {
  const named: [string, ...string[]] = [
    describeCleanLoss(paths[0]),
    ...paths.slice(1, CLEAN_NAMED).map(describeCleanLoss),
  ];
  if (paths.length > named.length) {
    named.push(`and ${pluralize(paths.length - named.length, 'other path')}`);
  }
  return named;
}

function describeCleanLoss(path: string): string {
  return path.endsWith('/') ? `${path} — the folder, and what git would remove in it` : path;
}

/** What a clean removed, in the toast that confirms it. */
export function describeCleaned(paths: readonly string[]): string {
  const [only] = paths;
  if (paths.length === 1 && only !== undefined) {
    return `Removed ${only}`;
  }
  return `Removed ${pluralize(paths.length, 'path')} git does not track`;
}
