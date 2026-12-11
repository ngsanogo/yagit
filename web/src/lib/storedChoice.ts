import { useCallback, useSyncExternalStore } from 'react';

/**
 * A choice between a few words, kept in localStorage and shared by every
 * component that reads it.
 *
 * Shared is the point. Two panes drawing patches side by side must not
 * disagree about how, and a choice each component read once at mount would
 * leave the one that did not change it drawing the old way until it was
 * opened again. Every reader is told of a change made in any of them, and in
 * another window of the same session.
 *
 * The first word is the default, and it is stored as the absence of the key,
 * so a reader who never touched the control gets whatever the default is the
 * day they read it.
 */
export function storedChoice<Word extends string>(key: string, words: readonly [Word, ...Word[]]) {
  const fallback = words[0];
  const listeners = new Set<() => void>();
  // What write was asked for where localStorage refused it.
  let remembered: Word | undefined;

  function read(): Word {
    try {
      const stored = localStorage.getItem(key);
      return words.find((word) => word === stored) ?? fallback;
    } catch {
      // localStorage can throw in a private context; the default is the
      // answer that needs nothing stored.
      return fallback;
    }
  }

  function current(): Word {
    return remembered ?? read();
  }

  function write(choice: Word): void {
    try {
      if (choice === fallback) {
        localStorage.removeItem(key);
      } else {
        localStorage.setItem(key, choice);
      }
      remembered = undefined;
    } catch {
      // The choice holds for this session and is forgotten on reload.
      remembered = choice;
    }
    for (const listener of listeners) {
      listener();
    }
  }

  function subscribe(onChange: () => void): () => void {
    listeners.add(onChange);
    window.addEventListener('storage', onChange);
    return () => {
      listeners.delete(onChange);
      window.removeEventListener('storage', onChange);
    };
  }

  /** The choice, and a way to make another. */
  function useChoice(): [Word, (choice: Word) => void] {
    const choice = useSyncExternalStore(subscribe, current, () => fallback);
    const choose = useCallback((next: Word) => write(next), []);
    return [choice, choose];
  }

  return { read: current, write, useChoice };
}
