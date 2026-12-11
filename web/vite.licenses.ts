import { readdirSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';
import type { Plugin } from 'vite';

/**
 * The notices the binary carries: yagit's own licence, then the licence of
 * every package the page bundles, in one document served at `/licenses.md`.
 *
 * A release is the binary and nothing beside it, and most of these licences
 * ask for their notice to travel with every copy. Vite collects the packages
 * whose modules reach the bundle; this plugin adds the two things that reach
 * it by another road and writes the document. Every text is read from the
 * file that owns it at build time, so none can drift from a copy kept here.
 */

/** The document, as the daemon serves it and as the interface links to it. */
const DOCUMENT = 'licenses.md';

/**
 * Vite's list, in the raw form it documents for further processing. Read in
 * `generateBundle` and removed from the output: the document replaces it.
 */
const COLLECTED = 'licenses.json';

/**
 * Packages that are in the built page without being a module of it.
 *
 * Tailwind's base stylesheet is written into the CSS by the Tailwind plugin,
 * from an `@import` no bundler follows, so Vite's list never sees the package
 * — and the minifier drops the banner comment that named its licence.
 */
const WRITTEN_INTO_THE_STYLESHEET = ['tailwindcss'];

/** One package, as Vite writes it into the JSON form of its list. */
interface Entry {
  name: string;
  version: string;
  identifier?: string;
  text?: string;
}

/** The file names a package's licence travels under; the same three Vite reads. */
const LICENCE_FILE = /^(license|licence|copying)/i;

/** A package installed for the frontend, read where pnpm put it. */
function installed(name: string, root: string): Entry {
  const manifestPath = createRequire(join(root, 'package.json')).resolve(`${name}/package.json`);
  const manifest = JSON.parse(readFileSync(manifestPath, 'utf8')) as {
    version: string;
    license?: string;
  };

  const directory = dirname(manifestPath);
  const licenceFile = readdirSync(directory).find((file) => LICENCE_FILE.test(file));

  return {
    name,
    version: manifest.version,
    identifier: manifest.license,
    text:
      licenceFile === undefined ? undefined : readFileSync(join(directory, licenceFile), 'utf8'),
  };
}

/** yagit's own licence: the file at the root of the repository, one level above `web/`. */
function ownLicence(root: string): string {
  return `# yagit\n\n${readFileSync(join(root, '..', 'LICENSE'), 'utf8').trim()}\n`;
}

function section(entry: Entry): string {
  const identifier = entry.identifier === undefined ? '' : ` (${entry.identifier.trim()})`;
  return `## ${entry.name} - ${entry.version}${identifier}\n\n${(entry.text ?? '').trim()}\n`;
}

function render(own: string, entries: Entry[]): string {
  const sorted = entries.toSorted((a, b) => a.name.localeCompare(b.name, 'en'));
  return [
    own,
    '# Frontend dependencies\n\n' +
      'The page embedded in the yagit binary bundles the packages below. Each is\n' +
      'listed with its version, its licence, and the copyright notice and licence\n' +
      'text its own package carries.\n',
    ...sorted.map(section),
  ].join('\n');
}

export function licences(): Plugin {
  let root = '';

  return {
    name: 'yagit:licences',

    config: () => ({ build: { license: { fileName: COLLECTED } } }),

    configResolved(config) {
      root = config.root;
    },

    /*
     * The development server bundles nothing, so it has no list. It still
     * answers the address: the interface links to it, and Vite would otherwise
     * answer any unknown path with the application itself.
     */
    configureServer(server) {
      server.middlewares.use(`/${DOCUMENT}`, (_request, response) => {
        response.setHeader('Content-Type', 'text/markdown; charset=utf-8');
        response.end(
          `${ownLicence(root)}\n# Frontend dependencies\n\n` +
            'The development server bundles nothing. `./do build` writes here the\n' +
            'licence of every package it bundles into the page, and the binary it\n' +
            'builds serves them at this address, followed by the Go notices.\n',
        );
      });
    },

    generateBundle: {
      // After Vite's own plugin, which is the one that emits the list.
      order: 'post',
      handler(_options, bundle) {
        const collected = bundle[COLLECTED];
        if (collected?.type !== 'asset' || typeof collected.source !== 'string') {
          this.error(`${COLLECTED} is not in the bundle: build.license no longer writes it`);
        }

        const entries = [
          ...(JSON.parse(collected.source) as Entry[]),
          ...WRITTEN_INTO_THE_STYLESHEET.map((name) => installed(name, root)),
        ];

        // Listed by name alone, a package would be redistributed without the
        // notice its licence asks for, and nothing would say so.
        const bare = entries.filter((entry) => (entry.text ?? '').trim() === '');
        if (bare.length > 0) {
          this.error(
            `no licence file found for ${bare.map((entry) => entry.name).join(', ')}: ` +
              'the binary cannot carry a notice it does not have',
          );
        }

        delete bundle[COLLECTED];
        this.emitFile({
          type: 'asset',
          fileName: DOCUMENT,
          source: render(ownLicence(root), entries),
        });
      },
    },
  };
}
