#!/usr/bin/env node
// The pinned GitHub links in the authored pages.
//
//   node scripts/repin-links.mjs --legacy [--commit <ref>]   one-time codemod: move the links to the four old
//                                                            repositories into this repository, with the component
//                                                            directory in front of the path, pinned to <ref> (HEAD)
//   node scripts/repin-links.mjs --verify [--commit <ref>]   read-only: every pinned link names <ref> (the commit in
//                                                            src/data/provenance.json) and its path exists there
//
// `make sync` keeps the links on the synced commit afterwards (it calls the same `repinText`).
import { readFile, writeFile } from 'node:fs/promises';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { resolveCommit } from './lib/git.mjs';
import { PIN, pinMismatches } from './lib/provenance-pins.mjs';
import { LEGACY_DIRS, pinProblems, readAuthored, repinText } from './lib/repin.mjs';
import { findRepoRoot } from './lib/repo-root.mjs';

const SCRIPTS_DIR = dirname(fileURLToPath(import.meta.url));
const SITE_ROOT = resolve(SCRIPTS_DIR, '..');

function flag(argv, name) {
  const i = argv.findIndex((a) => a === name || a.startsWith(`${name}=`));
  if (i === -1) return null;
  return argv[i].includes('=') ? argv[i].slice(name.length + 1) : (argv[i + 1] ?? '');
}

/** How many pinned links `pages` hold, per repository named in the link. */
function countByRepo(pages) {
  const counts = {};
  for (const { text } of pages) for (const [, repo] of text.matchAll(PIN)) counts[repo] = (counts[repo] ?? 0) + 1;
  return counts;
}

async function main(argv) {
  const legacy = argv.includes('--legacy');
  const verify = argv.includes('--verify');
  if (legacy === verify) throw new Error('usage: node scripts/repin-links.mjs (--legacy | --verify) [--commit <ref>]');

  const manifest = JSON.parse(await readFile(join(SCRIPTS_DIR, 'sync-manifest.json'), 'utf8'));
  const repoRoot = await findRepoRoot();
  // --verify also reads the generated reference pages, whose source links pin the synced commit too.
  const authored = verify ? [...manifest.pins.authored, manifest.prefix] : manifest.pins.authored;
  const pages = await readAuthored(SITE_ROOT, { ...manifest.pins, authored });
  if (pages.length === 0) throw new Error('no authored pages found: check "pins" in sync-manifest.json');

  if (legacy) {
    const commit = await resolveCommit(repoRoot, flag(argv, '--commit') || 'HEAD');
    const before = countByRepo(pages);
    let changed = 0;
    for (const page of pages) {
      const next = repinText(page.text, commit, { legacy: true });
      if (next === page.text) continue;
      await writeFile(page.abs, next);
      page.text = next;
      changed += 1;
    }
    const total = Object.values(before).reduce((a, b) => a + b, 0);
    console.log(`${total} pinned links in ${changed} pages now point at ${commit.slice(0, 7)} in the monorepo`);
    for (const [repo, n] of Object.entries(before).sort()) console.log(`  ${repo}: ${n}${LEGACY_DIRS[repo] ? ` -> ${LEGACY_DIRS[repo]}/` : ''}`);
    return;
  }

  const provenance = JSON.parse(await readFile(join(SITE_ROOT, 'src/data/provenance.json'), 'utf8'));
  const commit = await resolveCommit(repoRoot, flag(argv, '--commit') || provenance.commit);
  const problems = await pinProblems(repoRoot, commit, pages);
  for (const page of pages) {
    for (const m of pinMismatches(page.text, page.rel, commit)) {
      problems.push(`${m.file}:${m.line} pins ${m.actual.slice(0, 7)} in ${m.repo}, expected ${m.expected.slice(0, 7)}`);
    }
  }
  if (problems.length) {
    console.error(`${problems.length} pinned link problems:\n  ${problems.join('\n  ')}`);
    process.exitCode = 1;
    return;
  }
  const total = Object.values(countByRepo(pages)).reduce((a, b) => a + b, 0);
  const linked = pages.filter(({ text }) => new RegExp(PIN.source).test(text)).length;
  console.log(`${total} pinned links in ${linked} pages: all pin ${commit.slice(0, 7)} and every path exists there`);
}

main(process.argv.slice(2)).catch((err) => {
  console.error(err.message);
  process.exit(1);
});
