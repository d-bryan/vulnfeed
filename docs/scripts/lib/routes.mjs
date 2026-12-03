import { posix } from 'node:path';

/** Destination path (relative to the reference content root) for a source file synced into `dest`. */
export function destPathFor(dest, fileName) {
  let name = fileName.toLowerCase();
  if (name === 'readme.md') name = 'index.md';
  if (name.endsWith('.mmd')) name = `${name.slice(0, -'.mmd'.length)}.md`;
  return posix.join(dest, name);
}

/** Site slug for a destination path: drops `.md`, and `.../index` collapses to its directory. */
export function slugFor(prefix, destPath) {
  const stem = destPath.replace(/\.md$/, '');
  const slug = stem === 'index' ? '' : stem.replace(/\/index$/, '');
  return posix.join(prefix, slug);
}

/** Trailing-slash URL from one page slug to another, relative to the page's own URL. */
export function relativeHref(fromSlug, toSlug, anchor = '') {
  const rel = posix.relative(fromSlug, toSlug);
  return `${rel === '' ? './' : `${rel}/`}${anchor}`;
}
