import { describe, expect, it } from 'vitest';

import type { DiffLine, DiffLineKind, FileDiff } from '../api/types';
import { MAX_DRAWN_LINES } from './drawnLines';
import {
  highlighterFor,
  highlightLines,
  languageOf,
  paint,
  roleOf,
  syntaxOf,
  tokensOf,
  type SyntaxToken,
} from './syntax';

/** Each run of a line as `role:text`, the way a reader would check it. */
function runs(line: string, tokens: readonly SyntaxToken[] | undefined): string[] {
  return (tokens ?? []).map((token) => `${token.role}:${line.slice(token.start, token.end)}`);
}

describe('languageOf', () => {
  it('reads the extension, whatever its case', () => {
    expect(languageOf('web/src/app/DiffView.tsx')).toBe('typescript');
    expect(languageOf('cmd/yagit/main.go')).toBe('go');
    expect(languageOf('docs/README.MD')).toBe('markdown');
  });

  it('reads the name where the name is what says it', () => {
    expect(languageOf('Dockerfile')).toBe('dockerfile');
    expect(languageOf('build/Dockerfile.dev')).toBe('dockerfile');
    expect(languageOf('Makefile')).toBe('makefile');
    expect(languageOf('home/.bashrc')).toBe('bash');
  });

  it('says nothing rather than guess', () => {
    expect(languageOf('LICENSE')).toBeUndefined();
    expect(languageOf('.gitignore')).toBeUndefined();
    expect(languageOf('notes.unknown')).toBeUndefined();
  });
});

describe('roleOf', () => {
  it('tells a function name from a class name', () => {
    expect(roleOf('hljs-title function_')).toBe('name');
    expect(roleOf('hljs-title class_')).toBe('type');
  });

  it('makes the code inside a template string code again', () => {
    expect(roleOf('hljs-subst')).toBe('plain');
  });

  it('leaves a class it does not know to its parent', () => {
    expect(roleOf('hljs-params')).toBeUndefined();
    expect(roleOf('language-xml')).toBeUndefined();
  });
});

describe('tokensOf', () => {
  it('counts the characters on the page, not the escapes', () => {
    const lines = tokensOf('a &lt; <span class="hljs-string">&quot;b&quot;</span>', 1);
    expect(runs('a < "b"', lines[0])).toEqual(['string:"b"']);
  });

  it('carries a span left open at a newline on to the next line', () => {
    const lines = tokensOf('x <span class="hljs-comment">/* one\ntwo */</span> y', 2);
    expect(runs('x /* one', lines[0])).toEqual(['comment:/* one']);
    expect(runs('two */ y', lines[1])).toEqual(['comment:two */']);
  });

  it('takes the innermost role a span says, and its parent where it says none', () => {
    const html =
      '<span class="hljs-string">`a<span class="hljs-subst">${<span class="hljs-params">b</span>}</span>`</span>';
    const line = '`a${b}`';
    expect(runs(line, tokensOf(html, 1)[0])).toEqual(['string:`a', 'string:`']);
  });
});

describe('highlightLines', () => {
  it('colours a real grammar, a comment across lines included', async () => {
    const hljs = await highlighterFor('go');
    const lines = ['func main() {', '\t/* a', '\tb */', '\treturn', '}'];
    const tokens = highlightLines(hljs, 'go', lines);

    expect(runs(lines[0] ?? '', tokens?.[0])).toContain('keyword:func');
    expect(runs(lines[1] ?? '', tokens?.[1])).toEqual(['comment:/* a']);
    // The indentation is inside the comment, so it is the comment's too.
    expect(runs(lines[2] ?? '', tokens?.[2])).toEqual(['comment:\tb */']);
    expect(runs(lines[3] ?? '', tokens?.[3])).toEqual(['keyword:return']);
  });
});

describe('syntaxOf', () => {
  function diffOf(...written: string[]): FileDiff {
    const kinds: Record<string, DiffLineKind> = { ' ': 'context', '-': 'removed', '+': 'added' };
    const lines: DiffLine[] = written.map((line, index) => ({
      kind: kinds[line[0] ?? ' '] ?? 'context',
      text: line.slice(1),
      index,
      old_line: 0,
      new_line: 0,
      no_newline: false,
    }));
    return {
      path: 'a.go',
      hunks: [{ header: '', old_start: 1, old_lines: 0, new_start: 1, new_lines: 0, lines }],
    } as unknown as FileDiff;
  }

  it('reads each side of a hunk on its own', async () => {
    const hljs = await highlighterFor('go');
    // The removed line opens a comment it never closes. Read interleaved,
    // the line that replaced it would be grey.
    const tokens = syntaxOf(hljs, 'go', diffOf('-x := 1 /* old', '+return x', ' }'));

    expect(runs('x := 1 /* old', tokens.get(0))).toContain('comment:/* old');
    expect(runs('return x', tokens.get(1))).toEqual(['keyword:return']);
  });
});

describe('syntaxOf, in a patch of several files', () => {
  it('colours only what is left of the cap after the files above', async () => {
    const hljs = await highlighterFor('go');
    const lines: DiffLine[] = ['+x := 1', '+y := 2'].map((text, index) => ({
      kind: 'added',
      text: text.slice(1),
      index,
      old_line: 0,
      new_line: index + 1,
      no_newline: false,
    }));
    const diff = {
      path: 'a.go',
      hunks: [{ header: '', old_start: 0, old_lines: 0, new_start: 1, new_lines: 2, lines }],
    } as unknown as FileDiff;

    expect([...syntaxOf(hljs, 'go', diff, MAX_DRAWN_LINES - 1).keys()]).toEqual([0]);
    expect(syntaxOf(hljs, 'go', diff, MAX_DRAWN_LINES).size).toBe(0);
  });
});

describe('paint', () => {
  const tokens: SyntaxToken[] = [
    { start: 0, end: 4, role: 'keyword' },
    { start: 5, end: 9, role: 'name' },
  ];

  it('cuts a slice of the line at the runs that cross it', () => {
    // "func main()", painted from the third character to the seventh.
    expect(paint('nc ma', 2, tokens)).toEqual([
      { text: 'nc', role: 'keyword' },
      { text: ' ' },
      { text: 'ma', role: 'name' },
    ]);
  });

  it('gives back the text untouched where nothing colours it', () => {
    expect(paint('()', 9, tokens)).toEqual([{ text: '()' }]);
  });
});
