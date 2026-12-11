import type { Whitespace } from '../api/types';
import { storedChoice } from '../lib/storedChoice';

/**
 * How every patch on screen is drawn: two choices, each one for all of them
 * and kept across reloads.
 *
 * One choice rather than one per pane. A reader who hid whitespace to read a
 * reindented commit expects the next commit, and their own changes, to read
 * the same way; a toggle that forgot itself at every click would have to be
 * found again on each of them.
 */

/** Whether the diffs leave out the changes made of whitespace alone. */
const whitespace = storedChoice<Whitespace>('yagit.whitespace', ['show', 'hide']);

/** The whitespace choice, and a way to turn it over. */
export function useWhitespace(): [Whitespace, () => void] {
  const [choice, choose] = whitespace.useChoice();
  return [choice, () => choose(choice === 'hide' ? 'show' : 'hide')];
}

/**
 * One column with the two sides interleaved, or the two sides beside each
 * other: the old file on the left, the new one on the right, each changed line
 * across from the line it replaced.
 */
export type DiffLayout = 'unified' | 'split';

const layout = storedChoice<DiffLayout>('yagit.diff-layout', ['unified', 'split']);

/** The layout, and a way to turn it over. */
export function useDiffLayout(): [DiffLayout, () => void] {
  const [choice, choose] = layout.useChoice();
  return [choice, () => choose(choice === 'split' ? 'unified' : 'split')];
}

/**
 * Keeps a patch on screen while the same one is read again the other way.
 *
 * For `placeholderData` on a query whose key ends in the choice. Turning
 * whitespace over asks for the same commit, stash or file under a new key, and
 * without this the pane blinks to a spinner and back for an answer that is
 * mostly the one already drawn. Anything else that changed — another commit,
 * another file — is a different answer, and keeping the old one on screen
 * would show it under the wrong name.
 */
export function keepAcrossWhitespace<T>(key: readonly unknown[]) {
  return (previous: T | undefined, previousQuery?: { queryKey: readonly unknown[] }) => {
    const before = previousQuery?.queryKey;
    if (before?.length !== key.length) {
      return undefined;
    }
    const sameOtherwise = before.every(
      (part, position) => position === key.length - 1 || Object.is(part, key[position]),
    );
    return sameOtherwise ? previous : undefined;
  };
}
