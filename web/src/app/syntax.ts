import type { HLJSApi, LanguageFn } from 'highlight.js';

import type { DiffLine, FileDiff } from '../api/types';
import { MAX_DRAWN_LINES } from './drawnLines';

/**
 * What a run of code is, for colouring: six roles and no more.
 *
 * The grammar knows forty kinds of thing, and a palette with forty colours is
 * a page nobody can read. Six is what a reader actually uses — where the
 * words of the language are, where text starts and stops, what is commented
 * out, the literal values, the names being defined or called, and the types —
 * and six is how many colours can each keep AA contrast on every tint a diff
 * line can sit on.
 */
export type SyntaxRole = 'keyword' | 'string' | 'comment' | 'constant' | 'name' | 'type';

/** One coloured run of a line: its characters [start, end) and what they are. */
export interface SyntaxToken {
  start: number;
  end: number;
  role: SyntaxRole;
}

type Loader = () => Promise<{ default: LanguageFn }>;

/**
 * The grammars yagit knows, each its own chunk, fetched the first time a file
 * in that language is drawn. Written out rather than globbed: a glob would put
 * all four hundred of the package's grammars in the build for the sake of a
 * few dozen anyone opens.
 */
const GRAMMARS = {
  bash: () => import('highlight.js/lib/languages/bash'),
  c: () => import('highlight.js/lib/languages/c'),
  clojure: () => import('highlight.js/lib/languages/clojure'),
  cmake: () => import('highlight.js/lib/languages/cmake'),
  cpp: () => import('highlight.js/lib/languages/cpp'),
  csharp: () => import('highlight.js/lib/languages/csharp'),
  css: () => import('highlight.js/lib/languages/css'),
  dart: () => import('highlight.js/lib/languages/dart'),
  dockerfile: () => import('highlight.js/lib/languages/dockerfile'),
  elixir: () => import('highlight.js/lib/languages/elixir'),
  erlang: () => import('highlight.js/lib/languages/erlang'),
  fsharp: () => import('highlight.js/lib/languages/fsharp'),
  go: () => import('highlight.js/lib/languages/go'),
  graphql: () => import('highlight.js/lib/languages/graphql'),
  groovy: () => import('highlight.js/lib/languages/groovy'),
  haskell: () => import('highlight.js/lib/languages/haskell'),
  ini: () => import('highlight.js/lib/languages/ini'),
  java: () => import('highlight.js/lib/languages/java'),
  javascript: () => import('highlight.js/lib/languages/javascript'),
  json: () => import('highlight.js/lib/languages/json'),
  julia: () => import('highlight.js/lib/languages/julia'),
  kotlin: () => import('highlight.js/lib/languages/kotlin'),
  latex: () => import('highlight.js/lib/languages/latex'),
  less: () => import('highlight.js/lib/languages/less'),
  lua: () => import('highlight.js/lib/languages/lua'),
  makefile: () => import('highlight.js/lib/languages/makefile'),
  markdown: () => import('highlight.js/lib/languages/markdown'),
  nginx: () => import('highlight.js/lib/languages/nginx'),
  nix: () => import('highlight.js/lib/languages/nix'),
  objectivec: () => import('highlight.js/lib/languages/objectivec'),
  ocaml: () => import('highlight.js/lib/languages/ocaml'),
  perl: () => import('highlight.js/lib/languages/perl'),
  php: () => import('highlight.js/lib/languages/php'),
  powershell: () => import('highlight.js/lib/languages/powershell'),
  properties: () => import('highlight.js/lib/languages/properties'),
  protobuf: () => import('highlight.js/lib/languages/protobuf'),
  python: () => import('highlight.js/lib/languages/python'),
  r: () => import('highlight.js/lib/languages/r'),
  ruby: () => import('highlight.js/lib/languages/ruby'),
  rust: () => import('highlight.js/lib/languages/rust'),
  scala: () => import('highlight.js/lib/languages/scala'),
  scss: () => import('highlight.js/lib/languages/scss'),
  sql: () => import('highlight.js/lib/languages/sql'),
  swift: () => import('highlight.js/lib/languages/swift'),
  typescript: () => import('highlight.js/lib/languages/typescript'),
  xml: () => import('highlight.js/lib/languages/xml'),
  yaml: () => import('highlight.js/lib/languages/yaml'),
} satisfies Record<string, Loader>;

export type Language = keyof typeof GRAMMARS;

const BY_EXTENSION: Record<string, Language> = {
  bash: 'bash',
  c: 'c',
  cc: 'cpp',
  cjs: 'javascript',
  clj: 'clojure',
  cljs: 'clojure',
  cmake: 'cmake',
  cpp: 'cpp',
  cs: 'csharp',
  css: 'css',
  cts: 'typescript',
  cxx: 'cpp',
  dart: 'dart',
  erl: 'erlang',
  ex: 'elixir',
  exs: 'elixir',
  fs: 'fsharp',
  go: 'go',
  gql: 'graphql',
  gradle: 'groovy',
  graphql: 'graphql',
  groovy: 'groovy',
  h: 'c',
  hh: 'cpp',
  hpp: 'cpp',
  hs: 'haskell',
  htm: 'xml',
  html: 'xml',
  ini: 'ini',
  java: 'java',
  jl: 'julia',
  js: 'javascript',
  json: 'json',
  jsonc: 'json',
  jsx: 'javascript',
  kt: 'kotlin',
  kts: 'kotlin',
  less: 'less',
  lua: 'lua',
  m: 'objectivec',
  markdown: 'markdown',
  md: 'markdown',
  mjs: 'javascript',
  mk: 'makefile',
  ml: 'ocaml',
  mli: 'ocaml',
  mm: 'objectivec',
  mts: 'typescript',
  nix: 'nix',
  php: 'php',
  pl: 'perl',
  pm: 'perl',
  plist: 'xml',
  properties: 'properties',
  proto: 'protobuf',
  ps1: 'powershell',
  py: 'python',
  pyi: 'python',
  r: 'r',
  rb: 'ruby',
  rs: 'rust',
  scala: 'scala',
  scss: 'scss',
  sh: 'bash',
  sql: 'sql',
  svg: 'xml',
  swift: 'swift',
  tex: 'latex',
  toml: 'ini',
  ts: 'typescript',
  tsx: 'typescript',
  xml: 'xml',
  yaml: 'yaml',
  yml: 'yaml',
  zsh: 'bash',
};

/** Files whose name, not their extension, says what they are. */
const BY_NAME: Record<string, Language> = {
  '.bash_profile': 'bash',
  '.bashrc': 'bash',
  '.gitconfig': 'ini',
  '.gitmodules': 'ini',
  '.profile': 'bash',
  '.zshrc': 'bash',
  'cmakelists.txt': 'cmake',
  containerfile: 'dockerfile',
  dockerfile: 'dockerfile',
  gemfile: 'ruby',
  gnumakefile: 'makefile',
  makefile: 'makefile',
  rakefile: 'ruby',
};

/**
 * The language a path is written in, from its name: none when yagit cannot
 * tell, and then the file is drawn as it always was.
 *
 * Guessing from the content instead — the grammar package can — was turned
 * down. It runs every grammar over the text to score them, which is the most
 * expensive thing this module could do, on every diff, and its wrong guesses
 * colour a prose file as Perl.
 */
export function languageOf(path: string): Language | undefined {
  const name = (path.split('/').pop() ?? '').toLowerCase();
  const named = BY_NAME[name];
  if (named !== undefined) {
    return named;
  }
  // "Dockerfile.dev", "Makefile.am": the name says it before the extension.
  const stem = name.split('.')[0] ?? '';
  if (stem === 'dockerfile' || stem === 'makefile') {
    return BY_NAME[stem];
  }
  const dot = name.lastIndexOf('.');
  return dot <= 0 ? undefined : BY_EXTENSION[name.slice(dot + 1)];
}

let core: Promise<HLJSApi> | undefined;
const registered = new Set<Language>();

/**
 * The highlighter with a language's grammar in it, fetched once per session.
 *
 * One instance for every language: the core is the large part, and a grammar
 * that embeds another — PHP in HTML, CSS in a style tag — finds it there when
 * it has been loaded for some other file.
 */
export async function highlighterFor(language: Language): Promise<HLJSApi> {
  core ??= import('highlight.js/lib/core').then((module) => module.default);
  const [hljs, grammar] = await Promise.all([core, GRAMMARS[language]()]);
  if (!registered.has(language)) {
    hljs.registerLanguage(language, grammar.default);
    registered.add(language);
  }
  return hljs;
}

/**
 * Past this many characters on one side of one diff, nothing is coloured.
 *
 * The grammars are regular expressions, and a pathological line can make one
 * of them slow; the line cap keeps the count of lines down and not their
 * length. Colour is the part of a diff that can be dropped without losing
 * anything the reader needs.
 */
const MAX_HIGHLIGHTED_CHARACTERS = 256 * 1024;

/**
 * The coloured runs of every drawn line of a diff, by the line's index.
 *
 * A hunk is coloured as its two sides, each read whole: the old side is its
 * context and removed lines, the new side its context and added lines. Read
 * line by line, a string or a comment that spans lines would lose its colour
 * after the first; read as one interleaved block, a removed line that opens a
 * comment would grey out the added line that replaced it. A context line
 * takes the new side's colours, which is the file as it is now.
 *
 * A hunk starts wherever git cut it, often inside a block, and the grammar
 * reads it as the start of a file. A hunk that begins in the middle of a
 * comment is coloured as code until the comment closes: wrong, but readable,
 * and not worth reading the whole file to avoid.
 *
 * Only the lines the pane draws are read. `drawnBefore` is what the files
 * above this one in a patch already spent of the cap, the same count the
 * pane draws by: past it, a file is drawn as a notice, and colouring its two
 * thousand lines would be work for nothing, on the thread that draws.
 */
export function syntaxOf(
  hljs: HLJSApi,
  language: Language,
  diff: FileDiff,
  drawnBefore = 0,
): Map<number, SyntaxToken[]> {
  const coloured = new Map<number, SyntaxToken[]>();
  let lines = drawnBefore;

  for (const hunk of diff.hunks) {
    if (lines >= MAX_DRAWN_LINES) {
      break;
    }
    const drawn = hunk.lines.slice(0, MAX_DRAWN_LINES - lines);
    lines += drawn.length;

    for (const side of [
      drawn.filter((line) => line.kind !== 'added'),
      drawn.filter((line) => line.kind !== 'removed'),
    ]) {
      const tokens = highlightLines(
        hljs,
        language,
        side.map((line) => line.text),
      );
      if (tokens === undefined) {
        continue;
      }
      side.forEach((line: DiffLine, at) => {
        // The old side runs first, and the new side's colours for a context
        // line replace its own: the file as it is now.
        coloured.set(line.index, tokens[at] ?? []);
      });
    }
  }

  return coloured;
}

/** The coloured runs of each line of one block of code, or none past the size cap. */
export function highlightLines(
  hljs: HLJSApi,
  language: Language,
  lines: readonly string[],
): SyntaxToken[][] | undefined {
  const text = lines.join('\n');
  if (text.length > MAX_HIGHLIGHTED_CHARACTERS) {
    return undefined;
  }
  const html = hljs.highlight(text, { language, ignoreIllegals: true }).value;
  return tokensOf(html, lines.length);
}

/**
 * The runs of each line, read back out of the highlighter's HTML.
 *
 * The HTML is the highlighter's only public output, and it is a narrow one:
 * nested `<span class="…">`, `</span>`, and text with five characters
 * escaped. Reading it back into ranges is what lets a line be drawn as React
 * elements, beside the marks of a word diff and of a find, instead of handed
 * to the page as markup. A span left open at a newline carries on to the next
 * line, which is how a block comment stays grey to its end.
 */
export function tokensOf(html: string, lineCount: number): SyntaxToken[][] {
  const lines: SyntaxToken[][] = Array.from({ length: Math.max(lineCount, 1) }, () => []);
  // The role of every span open at this point; undefined where a span says
  // nothing of its own and takes its parent's.
  const open: (SyntaxRole | 'plain' | undefined)[] = [];
  let line = 0;
  let column = 0;

  function current(): SyntaxRole | undefined {
    for (let at = open.length - 1; at >= 0; at--) {
      const role = open[at];
      if (role !== undefined) {
        return role === 'plain' ? undefined : role;
      }
    }
    return undefined;
  }

  function emit(text: string) {
    for (const [at, piece] of text.split('\n').entries()) {
      if (at > 0) {
        line++;
        column = 0;
      }
      if (piece.length === 0) {
        continue;
      }
      const role = current();
      const tokens = lines[line];
      if (role !== undefined && tokens !== undefined) {
        const last = tokens[tokens.length - 1];
        if (last !== undefined && last.role === role && last.end === column) {
          last.end += piece.length;
        } else {
          tokens.push({ start: column, end: column + piece.length, role });
        }
      }
      column += piece.length;
    }
  }

  const tag = /<span class="([^"]*)">|<\/span>/g;
  let from = 0;
  for (let match = tag.exec(html); match !== null; match = tag.exec(html)) {
    emit(unescape(html.slice(from, match.index)));
    if (match[1] === undefined) {
      open.pop();
    } else {
      open.push(roleOf(match[1]));
    }
    from = tag.lastIndex;
  }
  emit(unescape(html.slice(from)));

  return lines.slice(0, lineCount);
}

const ENTITIES: Record<string, string> = {
  '&amp;': '&',
  '&lt;': '<',
  '&gt;': '>',
  '&quot;': '"',
  '&#x27;': "'",
};

function unescape(text: string): string {
  return text.replace(/&(?:amp|lt|gt|quot|#x27);/g, (entity) => ENTITIES[entity] ?? entity);
}

/**
 * What a highlighter class means here.
 *
 * `hljs-title function_` is a function's name, `hljs-title class_` a class's.
 * A class this table does not know takes its parent's role, and the code
 * inside a template string's `${…}` is code again rather than string.
 */
export function roleOf(classes: string): SyntaxRole | 'plain' | undefined {
  const [scope = '', ...modifiers] = classes.split(' ');
  if (!scope.startsWith('hljs-')) {
    return undefined;
  }
  const kind = scope.slice('hljs-'.length);
  let modifier = modifiers[0];
  if (modifier !== undefined) {
    while (modifier.endsWith('_')) {
      modifier = modifier.slice(0, -1);
    }
  }

  switch (kind) {
    case 'keyword':
    case 'meta':
    case 'doctag':
    case 'name':
    case 'selector-tag':
    case 'selector-pseudo':
    case 'template-tag':
    case 'bullet':
      return 'keyword';
    case 'string':
    case 'regexp':
    case 'char':
    case 'code':
    case 'link':
      return 'string';
    case 'comment':
    case 'quote':
      return 'comment';
    case 'number':
    case 'literal':
    case 'symbol':
    case 'template-variable':
      return 'constant';
    case 'title':
      return modifier === 'class' ? 'type' : 'name';
    case 'section':
    case 'attr':
    case 'attribute':
    case 'selector-id':
    case 'selector-class':
      return 'name';
    case 'type':
    case 'built_in':
      return 'type';
    case 'variable':
      return modifier === 'language' ? 'keyword' : modifier === 'constant' ? 'constant' : undefined;
    case 'subst':
      return 'plain';
    default:
      return undefined;
  }
}

/** The pieces of text[from, from + text.length) under the runs that colour them. */
export function paint(
  text: string,
  from: number,
  tokens: readonly SyntaxToken[],
): { text: string; role?: SyntaxRole }[] {
  const to = from + text.length;
  const pieces: { text: string; role?: SyntaxRole }[] = [];
  let at = from;
  for (const token of tokens) {
    if (token.end <= at) {
      continue;
    }
    if (token.start >= to) {
      break;
    }
    if (token.start > at) {
      pieces.push({ text: text.slice(at - from, token.start - from) });
      at = token.start;
    }
    const end = Math.min(token.end, to);
    pieces.push({ text: text.slice(at - from, end - from), role: token.role });
    at = end;
  }
  if (at < to) {
    pieces.push({ text: text.slice(at - from) });
  }
  return pieces;
}
