import { posix } from 'node:path';
import { OWNER, REPO } from './github.mjs';
import { siteHref } from './routes.mjs';

const FENCE = /^\s*(`{3,}|~{3,})(.*)$/;
const SCHEME = /^[a-z][a-z0-9+.-]*:/i;
const INLINE_CODE = /(?<!`)(`+)(?!`).+?(?<!`)\1(?!`)/g;
/** `](target "optional title")`: the closing bracket of a link or image text plus its destination. */
const INLINE_DEST = /\]\(\s*(<[^>\s]*>|[^\s)]*)((?:\s+(?:"[^"]*"|'[^']*'))?\s*)\)/g;
/** `[id]: target "optional title"`; footnote definitions (`[^id]:`) don't match. */
const REF_DEF = /^( {0,3}\[[^\]^][^\]]*\]:\s*)(<[^>\s]*>|\S+)(.*)$/;
const MASK = /\u0000(\d+)\u0000/g;

/** Is the link text that ends at `closeIdx` (its `]`) preceded by `!`, i.e. is this an image? */
function isImage(line, closeIdx) {
  let depth = 0;
  for (let i = closeIdx; i >= 0; i--) {
    if (line[i] === ']') depth++;
    else if (line[i] === '[' && --depth === 0) return line[i - 1] === '!';
  }
  return false;
}

/** New destination for a relative `target`, or `null` to leave it as written. */
function rewriteTarget(target, image, { file, sha, files, base }) {
  if (target === '' || target.startsWith('#') || target.startsWith('/') || SCHEME.test(target)) return null;

  const hash = target.indexOf('#');
  const rawPath = hash === -1 ? target : target.slice(0, hash);
  const anchor = hash === -1 ? '' : target.slice(hash);
  if (rawPath === '') return null;

  // `repoPath` is relative to the repository root. The source wrote its links for a repository of its own, so a link that
  // leaves the component's directory points at nothing the source meant, and stays as written.
  const path = posix.normalize(posix.join(posix.dirname(file.repoPath), rawPath)).replace(/\/+$/, '');
  if (!path.startsWith(`${file.componentDir}/`)) return null;

  const entry = files.find((f) => f.component === file.component && f.repoPath === path);
  if (entry) return siteHref(base, entry.slug, anchor);
  if (image) return `https://raw.githubusercontent.com/${OWNER}/${REPO}/${sha}/${path}`;
  return `https://github.com/${OWNER}/${REPO}/blob/${sha}/${path}${anchor}`;
}

/** Rewrite a destination as written in the source, keeping `<...>` wrapping when present. */
function rewriteWritten(written, image, ctx) {
  const angled = written.startsWith('<') && written.endsWith('>');
  const next = rewriteTarget(angled ? written.slice(1, -1) : written, image, ctx);
  if (next === null) return written;
  return angled ? `<${next}>` : next;
}

function rewriteLine(line, ctx) {
  // Mask inline code so its contents are never touched, then restore it byte for byte.
  const spans = [];
  const masked = line.replace(INLINE_CODE, (span) => `\u0000${spans.push(span) - 1}\u0000`);

  let out = masked.replace(INLINE_DEST, (match, dest, rest, offset) =>
    `](${rewriteWritten(dest, isImage(masked, offset), ctx)}${rest})`,
  );
  out = out.replace(REF_DEF, (_m, head, dest, tail) => `${head}${rewriteWritten(dest, false, ctx)}${tail}`);

  return out.replace(MASK, (_m, i) => spans[Number(i)]);
}

/**
 * Rewrite relative links, images and reference definitions in a markdown body: to a site-absolute route (under `base`) when the
 * target is a synced page, otherwise to a GitHub URL pinned to `sha`. Fenced and inline code are untouched.
 */
export function rewriteLinks(body, { file, sha, files, base }) {
  const ctx = { file, sha, files, base };
  let fence = null; // { char, length } while inside a fenced block
  return body
    .split('\n')
    .map((line) => {
      const m = line.match(FENCE);
      if (fence) {
        if (m && m[1][0] === fence.char && m[1].length >= fence.length && m[2].trim() === '') fence = null;
        return line;
      }
      if (m && !(m[1][0] === '`' && m[2].includes('`'))) {
        fence = { char: m[1][0], length: m[1].length };
        return line;
      }
      return rewriteLine(line, ctx);
    })
    .join('\n');
}
