// Pinned GitHub links in the authored pages. `make sync` moves every link to the commit it synced
// (`repinText`); `repin-links.mjs --legacy` converted the links to the four old repositories once.
import { readdir, readFile, stat } from 'node:fs/promises';
import { join, sep } from 'node:path';
import { missingPaths } from './git.mjs';
import { OWNER, REPO } from './github.mjs';
import { PIN } from './provenance-pins.mjs';

/** Where each old repository lives in the monorepo. Used once, by the `--legacy` codemod. */
export const LEGACY_DIRS = {
  vulnfeed: 'server',
  'vulnfeed-sdk': 'sdk',
  'vulnfeed-client': 'web',
  'vulnfeed-charts': 'deploy',
};

const pinned = (kind, commit, path) => `github.com/${OWNER}/${REPO}/${kind}/${commit}${path}`;

/**
 * `text` with every pinned link moved to `commit`. With `legacy`, links to the four old repositories
 * also move into the monorepo, with the component directory put in front of the path. Without it only
 * links to this repository move (the server's old links look the same as the new ones, so the one-time
 * conversion has to be asked for).
 */
export function repinText(text, commit, { legacy = false } = {}) {
  return text.replace(PIN, (match, repo, kind, _sha, path = '') => {
    if (legacy) {
      const dir = LEGACY_DIRS[repo];
      return dir ? pinned(kind, commit, `/${dir}${path}`) : match;
    }
    return repo === REPO ? pinned(kind, commit, path) : match;
  });
}

/** Every pinned link in `text` that targets this repository: its line and its root-relative path (`''` for the root). */
export function pinTargets(text) {
  const out = [];
  text.split('\n').forEach((content, i) => {
    for (const [, repo, , , path = ''] of content.matchAll(PIN)) {
      if (repo === REPO) out.push({ line: i + 1, path: path.replace(/^\/|\/+$/g, '') });
    }
  });
  return out;
}

async function walk(dir) {
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) out.push(...(await walk(path)));
    else if (/\.mdx?$/.test(entry.name)) out.push(path);
  }
  return out.sort();
}

/**
 * The authored pages that carry pinned links, read from the working tree: `[{ rel, abs, text }]` with `rel`
 * relative to `siteRoot`. `pins` is the manifest's `{ content, authored }`; an entry that does not exist is skipped.
 */
export async function readAuthored(siteRoot, pins) {
  if (!pins) return [];
  const out = [];
  for (const name of pins.authored) {
    const abs = join(siteRoot, pins.content, name);
    const info = await stat(abs).catch(() => null);
    if (!info) continue;
    for (const path of info.isDirectory() ? await walk(abs) : [abs]) {
      out.push({ rel: path.slice(siteRoot.length + 1).split(sep).join('/'), abs: path, text: await readFile(path, 'utf8') });
    }
  }
  return out;
}

/** The distinct root-relative paths that `tree` links to this repository in `pages` target (directories), sorted. */
export function pinDirPaths(pages) {
  const dirs = new Set();
  for (const { text } of pages) {
    for (const [, repo, kind, , path = ''] of text.matchAll(PIN)) {
      if (repo === REPO && kind === 'tree') dirs.add(path.replace(/^\/|\/+$/g, ''));
    }
  }
  return [...dirs].filter(Boolean).sort();
}

/** The distinct root-relative paths the pinned links in `pages` target, sorted. */
export function pinPaths(pages) {
  return [...new Set(pages.flatMap(({ text }) => pinTargets(text).map((t) => t.path)).filter(Boolean))].sort();
}

/**
 * Problems with the pinned links in `pages` for `commit`, as readable lines: a link to an old repository,
 * and a link whose path does not exist at `commit` (`git cat-file -e <commit>:<path>`).
 */
export async function pinProblems(repoRoot, commit, pages) {
  const problems = [];
  for (const { rel, text } of pages) {
    text.split('\n').forEach((content, i) => {
      for (const [, repo] of content.matchAll(PIN)) {
        if (repo !== REPO && LEGACY_DIRS[repo]) problems.push(`${rel}:${i + 1} still links ${repo}; run node scripts/repin-links.mjs --legacy`);
      }
    });
  }
  const missing = new Set(await missingPaths(repoRoot, commit, pinPaths(pages)));
  for (const { rel, text } of pages) {
    for (const { line, path } of pinTargets(text)) {
      if (missing.has(path)) problems.push(`${rel}:${line} links ${path}, which does not exist at ${commit.slice(0, 7)}`);
    }
  }
  return problems;
}
