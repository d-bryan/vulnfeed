#!/usr/bin/env node
import { cp, mkdir, mkdtemp, readFile, readdir, rm, stat, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join, posix, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { findVfRoot } from './lib/vf-root.mjs';
import { destPathFor, slugFor } from './lib/routes.mjs';
import { fetchMaster, resolveCommit, listFiles, readFile as readSource } from './lib/git.mjs';
import { renderPage } from './lib/transform.mjs';

const SCRIPTS_DIR = dirname(fileURLToPath(import.meta.url));
const SITE_ROOT = resolve(SCRIPTS_DIR, '..');
const OUT_DIR_SUFFIX = 'src/content/docs/reference';

const exists = (p) => stat(p).then(() => true, () => false);

/** Refuse to replace anything but the generated reference directory. */
function assertOutDir(outDir) {
  const normalised = resolve(outDir).split(sep).join('/');
  if (!normalised.endsWith(`/${OUT_DIR_SUFFIX}`)) {
    throw new Error(`refusing to use outDir ${outDir}: it must end in ${OUT_DIR_SUFFIX}`);
  }
}

/** Resolve every repo at `manifest.ref`, then list every source file into FileEntries. Writes nothing. */
async function plan({ vfRoot, manifest, fetch }) {
  const repoDirs = {};
  const shas = {};
  for (const { repo } of manifest.sources) {
    if (repo in shas) continue;
    const dir = join(vfRoot, repo);
    if (!(await exists(dir))) throw new Error(`checkout not found: ${dir} (set VF_ROOT)`);
    if (fetch) await fetchMaster(dir);
    repoDirs[repo] = dir;
    shas[repo] = await resolveCommit(dir, manifest.ref);
  }

  const files = [];
  const seen = new Set();
  for (const source of manifest.sources) {
    const match = new RegExp(source.match);
    const names = await listFiles(repoDirs[source.repo], shas[source.repo], source.dir);
    for (const repoPath of names) {
      const base = posix.basename(repoPath);
      if (!match.test(base)) continue;
      const destPath = destPathFor(source.dest, base);
      if (seen.has(destPath)) throw new Error(`two sources map to ${destPath}`);
      seen.add(destPath);
      files.push({
        repo: source.repo,
        repoPath,
        destPath,
        slug: slugFor(manifest.prefix, destPath),
        kind: base.endsWith('.mmd') ? 'mmd' : 'md',
      });
    }
  }
  return { files, shas, repoDirs };
}

/** Plan, then render every page into a fresh temp directory. Returns the directory and the plan. */
async function renderToTemp({ vfRoot, manifest, fetch }) {
  const { files, shas, repoDirs } = await plan({ vfRoot, manifest, fetch });
  const tmp = await mkdtemp(join(tmpdir(), 'vulnfeed-docs-sync-'));
  try {
    for (const file of files) {
      const text = await readSource(repoDirs[file.repo], shas[file.repo], file.repoPath);
      const page = renderPage({ text, file, sha: shas[file.repo], files, base: manifest.base });
      const target = join(tmp, file.destPath);
      await mkdir(dirname(target), { recursive: true });
      await writeFile(target, page);
    }
  } catch (err) {
    await rm(tmp, { recursive: true, force: true });
    throw err;
  }
  return { tmp, files, shas };
}

/** Regenerate `outDir` from each repo's `manifest.ref`. All-or-nothing: outDir is replaced only after every page rendered. */
export async function sync({ vfRoot, manifest, outDir, fetch = true }) {
  assertOutDir(outDir);
  const { tmp, files, shas } = await renderToTemp({ vfRoot, manifest, fetch });
  try {
    await rm(outDir, { recursive: true, force: true });
    await mkdir(dirname(outDir), { recursive: true });
    await cp(tmp, outDir, { recursive: true });
  } finally {
    await rm(tmp, { recursive: true, force: true });
  }
  return { files, shas };
}

async function listRelative(dir) {
  if (!(await exists(dir))) return [];
  const entries = await readdir(dir, { recursive: true, withFileTypes: true });
  return entries
    .filter((e) => e.isFile())
    .map((e) => join(e.parentPath, e.name).slice(dir.length + 1).split(sep).join('/'))
    .sort();
}

/** Render to a temp dir and compare with `outDir`; never writes to outDir. */
export async function checkSync({ vfRoot, manifest, outDir, fetch = true }) {
  assertOutDir(outDir);
  const { tmp } = await renderToTemp({ vfRoot, manifest, fetch });
  try {
    const fresh = await listRelative(tmp);
    const current = await listRelative(outDir);
    const freshSet = new Set(fresh);
    const currentSet = new Set(current);
    const diff = [];
    for (const p of fresh) {
      if (!currentSet.has(p)) diff.push(`added: ${p}`);
      else if (!(await readFile(join(tmp, p))).equals(await readFile(join(outDir, p)))) diff.push(`changed: ${p}`);
    }
    for (const p of current) if (!freshSet.has(p)) diff.push(`removed: ${p}`);
    return { ok: diff.length === 0, diff };
  } finally {
    await rm(tmp, { recursive: true, force: true });
  }
}

async function main(argv) {
  const check = argv.includes('--check');
  const fetch = !argv.includes('--no-fetch');
  const manifest = JSON.parse(await readFile(join(SCRIPTS_DIR, 'sync-manifest.json'), 'utf8'));
  const outDir = resolve(SITE_ROOT, manifest.outDir);
  const vfRoot = await findVfRoot();
  const args = { vfRoot, manifest, outDir, fetch };

  if (check) {
    const { ok, diff } = await checkSync(args);
    if (!ok) {
      console.error(`${outDir} is out of date with ${manifest.ref}:`);
      for (const line of diff) console.error(`  ${line}`);
      console.error('Run `make sync` and commit the result.');
      process.exitCode = 1;
      return;
    }
    console.log('reference docs are up to date');
    return;
  }

  const { files, shas } = await sync(args);
  for (const [repo, sha] of Object.entries(shas)) console.log(`${repo} @ ${sha.slice(0, 7)}`);
  console.log(`${files.length} pages written to ${manifest.outDir}`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main(process.argv.slice(2)).catch((err) => {
    console.error(err.message);
    process.exit(1);
  });
}
