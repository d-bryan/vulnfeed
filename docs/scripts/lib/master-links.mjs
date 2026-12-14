// GitHub links in the authored pages. Authored pages link their sources on GitHub by branch, as
// github.com/d-bryan/vulnfeed/blob/master/<path> (or tree/master/<path>), never by commit (DEV-56): the synced data
// is generated at build time, so nothing keeps a pinned SHA in step with it. What can go wrong instead is a file that
// moves, so `make sync` checks that every such path exists at the commit it reads and fails the docs build when not.
import { readdir, readFile, stat } from 'node:fs/promises';
import { join, sep } from 'node:path';
import { missingPaths } from './git.mjs';
import { OWNER, REPO } from './github.mjs';

/**
 * A GitHub source link to this repository: blob or tree, the ref and the path after it (with its leading slash;
 * absent for a link to the root of the ref). The path stops at whitespace, a closing bracket or quote, # and ?.
 */
const LINK = new RegExp(`github\\.com/${OWNER}/${REPO}/(blob|tree)/([^/\\s)"'\`>\\]#?]+)(/[^\\s)"'\`>\\]#?]*)?`, 'g');

/** A ref that names a commit rather than a branch: 7 to 40 hex digits. */
const COMMIT_REF = /^[0-9a-f]{7,40}$/;

/** Every link to this repository's sources in `text`: `{ line, kind, ref, path }`, `path` root-relative (empty for the root). */
export function sourceLinks(text) {
  const out = [];
  text.split('\n').forEach((content, i) => {
    for (const [, kind, ref, path = ''] of content.matchAll(LINK)) {
      out.push({ line: i + 1, kind, ref, path: path.replace(/^\/|\/+$/g, '') });
    }
  });
  return out;
}

async function walk(dir, skip) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (path === skip) continue;
    if (entry.isDirectory()) out.push(...(await walk(path, skip)));
    else if (/\.mdx?$/.test(entry.name)) out.push(path);
  }
  return out.sort();
}

/**
 * The pages under `siteRoot/content` read from the working tree, `[{ rel, text }]` with `rel` relative to `siteRoot`.
 * `skip` is a directory to leave out: the generated reference pages, which are not authored.
 */
export async function readPages(siteRoot, content, { skip } = {}) {
  const root = join(siteRoot, content);
  if (!(await stat(root).catch(() => null))) return [];
  const out = [];
  for (const path of await walk(root, skip)) {
    out.push({ rel: path.slice(siteRoot.length + 1).split(sep).join('/'), text: await readFile(path, 'utf8') });
  }
  return out;
}

/**
 * Problems with the links in `pages`, as readable lines, for the checkout at `commit`: a link that names a commit or
 * any ref but master, and a master link whose path does not exist at `commit` (git cat-file -e <commit>:<path>).
 */
export async function linkProblems(repoRoot, commit, pages) {
  const problems = [];
  const targets = [];
  for (const { rel, text } of pages) {
    for (const { line, kind, ref, path } of sourceLinks(text)) {
      const suffix = path ? `/${path}` : '';
      if (ref === 'master') {
        if (path) targets.push({ rel, line, path });
      } else if (COMMIT_REF.test(ref)) {
        problems.push(`${rel}:${line} pins commit ${ref.slice(0, 7)}; link ${kind}/master${suffix} instead`);
      } else {
        problems.push(`${rel}:${line} links ref ${ref}; link ${kind}/master${suffix} instead`);
      }
    }
  }
  const missing = new Set(await missingPaths(repoRoot, commit, [...new Set(targets.map((t) => t.path))]));
  for (const { rel, line, path } of targets) {
    if (missing.has(path)) problems.push(`${rel}:${line} links ${path}, which does not exist at ${commit.slice(0, 7)}`);
  }
  return problems;
}
