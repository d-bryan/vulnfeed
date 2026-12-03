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

/** Site-absolute, trailing-slash URL for a page slug under `base` (e.g. `/vulnfeed-docs`); `anchor` keeps its `#`. */
export function siteHref(base, slug, anchor = '') {
  const prefix = base.replace(/\/+$/, '');
  const path = slug.replace(/^\/+|\/+$/g, '');
  return `${prefix}/${path === '' ? '' : `${path}/`}${anchor}`;
}
