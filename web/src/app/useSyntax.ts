import { skipToken, useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';

import type { FileDiff } from '../api/types';
import { MAX_DRAWN_LINES } from './drawnLines';
import { highlighterFor, languageOf, syntaxOf, type SyntaxToken } from './syntax';

/**
 * The colours of a diff's drawn lines, by line index, once its language's
 * grammar has arrived; until then, and for a file yagit cannot name the
 * language of, nothing, and the lines are drawn in ink as before.
 *
 * The grammar is a query so that it is fetched once per language for the
 * session, and every pane showing a file in it shares the one fetch. The
 * colouring is a memo of the diff: the changes view re-reads a diff every two
 * seconds, and an unchanged answer keeps its identity, so nothing is coloured
 * twice.
 *
 * `drawnBefore` is how many lines of the cap the files above this one in a
 * patch already drew; a file past the cap fetches nothing and colours
 * nothing.
 */
export function useSyntax(diff: FileDiff, drawnBefore = 0): Map<number, SyntaxToken[]> | undefined {
  const language = drawnBefore >= MAX_DRAWN_LINES ? undefined : languageOf(diff.path);
  const highlighter = useQuery({
    queryKey: ['syntax', language],
    queryFn: language === undefined ? skipToken : () => highlighterFor(language),
    staleTime: Infinity,
    gcTime: Infinity,
    // The highlighter is a live object, not data to compare field by field.
    structuralSharing: false,
  });
  const hljs = highlighter.data;

  return useMemo(
    () =>
      hljs === undefined || language === undefined
        ? undefined
        : syntaxOf(hljs, language, diff, drawnBefore),
    [hljs, language, diff, drawnBefore],
  );
}
