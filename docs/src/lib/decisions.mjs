// The monorepo ADRs live in docs/decisions/ as plain Markdown (no frontmatter, so they read the same on
// GitHub): the one source. This loader publishes them as Starlight pages under /decisions/ without a copy.
import { readdir, readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const FENCE = /^\s*(`{3,}|~{3,})/;
/** A link to a sibling ADR file, with an optional anchor: `](ADR-M001-monorepo.md#decision)`. */
const SIBLING_LINK = /\]\((ADR-M\d+-[A-Za-z0-9-]+|README)\.md(#[^)\s]*)?\)/g;

/** Inline code spans, blanked so a `](#x)` written as an example is not read as a link. */
const INLINE_CODE = /(`+)(?!`).+?(?<!`)\1(?!`)/g;
/** A link whose target is a fragment of this page or of a sibling file: the links validator cannot check it. */
const ANCHOR_LINK = /\]\((#[^)\s]*|(?:ADR-M\d+-[A-Za-z0-9-]+|README)\.md#[^)\s]*)\)/;

/** `text` without fenced code blocks and inline code spans: what is left is the prose a link can sit in. */
export function withoutCode(text) {
  let fenced = false;
  return text
    .split('\n')
    .map((line) => {
      if (FENCE.test(line)) {
        fenced = !fenced;
        return '';
      }
      return fenced ? '' : line.replace(INLINE_CODE, '');
    })
    .join('\n');
}

/** `line` with `fn` applied to the text between inline code spans, the spans themselves untouched. */
function mapOutsideCode(line, fn) {
  let out = '';
  let last = 0;
  for (const m of line.matchAll(INLINE_CODE)) {
    out += fn(line.slice(last, m.index)) + m[0];
    last = m.index + m[0].length;
  }
  return out + fn(line.slice(last));
}

/** The text of a heading without its inline Markdown: code spans, links, emphasis. Page titles and sidebar labels are plain text. */
export function plainTitle(markdown) {
  return markdown
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/(`+)(?!`)\s?(.+?)\s?(?<!`)\1(?!`)/g, '$2')
    .replace(/(\*\*|__)(?=\S)(.+?)(?<=\S)\1/g, '$2')
    .replace(/(?<![\w*])([*_])(?=\S)(.+?)(?<=\S)\1(?![\w*])/g, '$2')
    .replace(/\s+/g, ' ')
    .trim();
}

/** Page id and trailing-slash directory name for a source file; the README is the section index. */
export function slugForDecision(fileName) {
  const stem = fileName.replace(/\.md$/, '');
  return stem === 'README' ? 'index' : stem.toLowerCase();
}

/** The routed slug of a page id: a trailing `/index` collapses to its directory. */
function slugForPage(id) {
  return id.replace(/\/index$/, '');
}

/**
 * Starlight entry fields for one source file. The title is the first `# ` heading, which the page then
 * renders itself, so it comes out of the body. Links to sibling files point at the sibling's page, as
 * site-absolute URLs under `base` (the site's links validator rejects relative ones).
 */
export function prepareDecision(fileName, text, base = '') {
  const lines = text.replace(/\r\n/g, '\n').split('\n');
  const originalLength = lines.length;
  const first = lines.findIndex((l) => l.trim() !== '');
  const heading = first === -1 ? null : /^#\s+(.+?)\s*$/.exec(lines[first]);
  if (!heading) throw new Error(`${fileName}: the first line must be a "# Title" heading`);
  const title = plainTitle(heading[1]);
  if (!title) throw new Error(`${fileName}: the "# Title" heading is empty`);
  lines.splice(first, 1);
  while (lines[first]?.trim() === '') lines.splice(first, 1);

  const removed = originalLength - lines.length; // heading and blank lines taken out at `first`
  const slug = slugForDecision(fileName);
  const prefix = `${base.replace(/\/+$/, '')}/decisions/`;
  let fenced = false;
  const body = lines
    .map((line, i) => {
      if (FENCE.test(line)) fenced = !fenced;
      if (fenced) return line;
      const anchor = ANCHOR_LINK.exec(line.replace(INLINE_CODE, ''));
      if (anchor) {
        // starlight-links-validator sees no heading ids on a page a loader renders (Astro adds them after its plugin
        // runs), so it rejects every #anchor link into one. Fail here, naming the line, instead of in the validator.
        throw new Error(
          `${fileName}:${i + 1 + (i >= first ? removed : 0)}: the link target ${anchor[1]} points at a heading in a decisions page; the site's links validator rejects those. Link the page without the #anchor.`,
        );
      }
      // Inline code stays as written: an example link in a code span is text, not a link.
      return mapOutsideCode(line, (text) =>
        text.replace(SIBLING_LINK, (_, name, anchor = '') => {
          const sibling = slugForDecision(`${name}.md`);
          return `](${prefix}${sibling === 'index' ? '' : `${sibling}/`}${anchor})`;
        }),
      );
    })
    .join('\n');

  const data = { title };
  if (slug === 'index') data.sidebar = { label: 'Overview' };
  return { id: `decisions/${slug}`, data, body };
}

/** Loader for `docs/decisions/*.md`, run after Starlight's `docsLoader()` on the same collection (content.config.ts). */
export function decisionsLoader({ dir = './decisions' } = {}) {
  return {
    name: 'monorepo-decisions-loader',
    async load({ config, store, parseData, renderMarkdown, generateDigest, watcher, logger }) {
      const base = new URL(`${dir.replace(/\/$/, '')}/`, config.root);
      const basePath = fileURLToPath(base);

      async function sync() {
        const names = (await readdir(basePath)).filter((n) => n.endsWith('.md')).sort();
        // The docs collection also holds Starlight's own entries: drop only this loader's.
        for (const key of store.keys()) if (key.startsWith('decisions/')) store.delete(key);
        for (const name of names) {
          const text = await readFile(join(basePath, name), 'utf8');
          const { id, data, body } = prepareDecision(name, text, config.base);
          const fileURL = new URL(name, base);
          store.set({
            id,
            data: await parseData({ id, data }),
            body,
            filePath: `${dir.replace(/^\.\//, '').replace(/\/$/, '')}/${name}`, // relative to the site root, as the store requires
            digest: generateDigest(text),
            // The links validator keys a page by its path under src/content/docs, which these files are not
            // under; a `slug` in the frontmatter it sees names the page instead.
            rendered: await renderMarkdown(`---\nslug: ${slugForPage(id)}\n---\n${body}`, { fileURL }),
          });
        }
        logger.info(`${names.length} monorepo decision pages`);
      }

      await sync();
      watcher?.add(basePath);
      // An ADR added or removed under `astro dev` reloads too (a rename is an unlink plus an add).
      for (const event of ['change', 'add', 'unlink']) {
        watcher?.on(event, (path) => {
          if (path.startsWith(basePath) && path.endsWith('.md')) sync().catch((e) => logger.error(String(e)));
        });
      }
    },
  };
}
