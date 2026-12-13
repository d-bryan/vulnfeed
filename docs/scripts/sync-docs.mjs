#!/usr/bin/env node
import { cp, mkdir, mkdtemp, readFile, readdir, rm, stat, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, isAbsolute, join, posix, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { findVfRoot } from './lib/vf-root.mjs';
import { destPathFor, slugFor } from './lib/routes.mjs';
import { fetchMaster, resolveCommit, listFiles, listTree, readFile as readSource, tagsMergedInto } from './lib/git.mjs';
import { latestRelease } from './lib/releases.mjs';
import { buildSdkMeta, JAVA_SRC, SDK_FILES } from './lib/sdk-meta.mjs';
import { renderPage } from './lib/transform.mjs';
import { buildApi, compareOperations } from './lib/openapi.mjs';
import { parseSchemaManifest } from './lib/schemas.mjs';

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

/** The site root: `outDir` minus the reference suffix that `assertOutDir` guarantees. */
function siteRootFor(outDir) {
  const normalised = resolve(outDir).split(sep).join('/');
  return normalised.slice(0, -(OUT_DIR_SUFFIX.length + 1));
}

const DATA_PREFIXES = ['src/data/', 'public/openapi/'];

/** Data outputs are written under the site root, so they must be relative and stay inside `src/data/` or `public/openapi/`. */
function assertDataPath(out) {
  const ok =
    typeof out === 'string' &&
    !isAbsolute(out) &&
    !out.split(/[\\/]/).includes('..') &&
    DATA_PREFIXES.some((prefix) => out.startsWith(prefix));
  if (!ok) throw new Error(`refusing data output ${out}: it must start with src/data/ or public/openapi/`);
}

/** `{ "<repo>": "<sha>" }` with sorted keys, for the repos the plan resolved. */
function renderProvenance(shas) {
  const sorted = Object.fromEntries(Object.entries(shas).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)));
  return JSON.stringify(sorted, null, 2) + '\n';
}

/** `{ "<repo>": "vX.Y.Z" | null }`: each repo's latest release tag merged into the synced commit. */
async function renderReleases({ repoDirs, shas }, repos) {
  const entries = [];
  for (const repo of [...repos].sort()) {
    entries.push([repo, latestRelease(await tagsMergedInto(repoDirs[repo], shas[repo]))]);
  }
  return JSON.stringify(Object.fromEntries(entries), null, 2) + '\n';
}

/** The text of `repoPath` in `repo` at the commit the plan resolved. */
const readAt = ({ repoDirs, shas }, repo, repoPath) => readSource(repoDirs[repo], shas[repo], repoPath);

/** Build `api.json` from the server spec, once the SDK spec carries the same operations. */
async function renderApi(ctx, api) {
  const serverText = await readAt(ctx, api.repo, api.spec);
  const sdkText = await readAt(ctx, api.sdkRepo, api.sdkSpec);
  const { serverOnly, sdkOnly } = compareOperations(serverText, sdkText);
  if (serverOnly.length || sdkOnly.length) {
    const list = (ids) => (ids.length ? ids.join(', ') : '(none)');
    throw new Error(
      `operations differ between ${api.repo} and ${api.sdkRepo}: server only: ${list(serverOnly)}; sdk only: ${list(sdkOnly)}. Release the SDK, then re-sync.`,
    );
  }
  return JSON.stringify(buildApi(serverText), null, 2) + '\n';
}

/** Build `sdk.json` from the SDK packages' own metadata at the synced commit. */
async function renderSdk(ctx, sdk) {
  const texts = Object.fromEntries(await Promise.all(SDK_FILES.map(async (path) => [path, await readAt(ctx, sdk.repo, path)])));
  const javaPaths = await listTree(ctx.repoDirs[sdk.repo], ctx.shas[sdk.repo], JAVA_SRC);
  return JSON.stringify(buildSdkMeta((path) => texts[path], javaPaths), null, 2) + '\n';
}

/** Build `schemas.json` from vulnfeed's schema manifest and the `.sql` and `.mmd` of each template an item names. */
async function renderSchemas(ctx, cfg) {
  const items = parseSchemaManifest(await readAt(ctx, cfg.repo, cfg.manifest));
  const firstItem = new Map();
  for (const { item, template } of items) if (!firstItem.has(template)) firstItem.set(template, item);
  const templates = {};
  for (const name of [...firstItem.keys()].sort()) {
    const read = async (ext) => {
      const path = posix.join(cfg.templates, `${name}.${ext}`);
      try {
        return await readAt(ctx, cfg.repo, path);
      } catch (err) {
        throw new Error(`schemas: ${firstItem.get(name)} names template ${name}, but ${path} is missing at ${ctx.shas[cfg.repo]}`, { cause: err });
      }
    };
    templates[name] = { sql: await read('sql'), mmd: await read('mmd') };
  }
  return JSON.stringify({ repo: cfg.repo, items, templates }, null, 2) + '\n';
}

/**
 * Every data output the manifest declares, as `{ out, repos, render }`: the path under the site root,
 * the repos it reads (resolved by the plan) and `render({ repoDirs, shas })` returning its text.
 * Declare a new generator here only: validation, the repo union, rendering, writing and the check all derive from this list.
 */
function dataGenerators(manifest) {
  const data = manifest.data ?? {};
  const generators = [
    ...(data.copies ?? []).map(({ repo, path, out }) => ({ out, repos: [repo], render: (ctx) => readAt(ctx, repo, path) })),
  ];
  if (data.provenance) {
    generators.push({ out: data.provenance.out, repos: data.provenance.repos, render: ({ shas }) => renderProvenance(shas) });
  }
  if (data.releases) {
    generators.push({ out: data.releases.out, repos: data.releases.repos, render: (ctx) => renderReleases(ctx, data.releases.repos) });
  }
  if (data.api) {
    generators.push({ out: data.api.out, repos: [data.api.repo, data.api.sdkRepo], render: (ctx) => renderApi(ctx, data.api) });
  }
  if (data.sdk) {
    generators.push({ out: data.sdk.out, repos: [data.sdk.repo], render: (ctx) => renderSdk(ctx, data.sdk) });
  }
  if (data.schemas) {
    generators.push({ out: data.schemas.out, repos: [data.schemas.repo], render: (ctx) => renderSchemas(ctx, data.schemas) });
  }
  const seen = new Set();
  for (const { out } of generators) {
    assertDataPath(out);
    if (seen.has(out)) throw new Error(`duplicate data output ${out}`);
    seen.add(out);
  }
  return generators;
}

/** The repos a plan must resolve: the sources and every repo a data generator reads. */
function repoNames(manifest, generators) {
  return [...new Set([...manifest.sources.map((s) => s.repo), ...generators.flatMap((g) => g.repos)])];
}

/** Resolve every repo at `manifest.ref`, then list every source file into FileEntries. Writes nothing. */
async function plan({ vfRoot, manifest, generators, fetch }) {
  const repoDirs = {};
  const shas = {};
  for (const repo of repoNames(manifest, generators)) {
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

/**
 * Plan, then render every page into `<tmp>/reference/` and every data output into `<tmp>/files/<out>`.
 * Returns the directory, the plan and the data output paths. Writes nothing outside the temp directory.
 */
async function renderToTemp({ vfRoot, manifest, fetch }) {
  const generators = dataGenerators(manifest);
  const outs = generators.map((g) => g.out);
  const { files, shas, repoDirs } = await plan({ vfRoot, manifest, generators, fetch });
  const tmp = await mkdtemp(join(tmpdir(), 'vulnfeed-docs-sync-'));
  const put = async (target, text) => {
    await mkdir(dirname(target), { recursive: true });
    await writeFile(target, text);
  };
  try {
    for (const file of files) {
      const text = await readSource(repoDirs[file.repo], shas[file.repo], file.repoPath);
      const page = renderPage({ text, file, sha: shas[file.repo], files, base: manifest.base });
      await put(join(tmp, 'reference', file.destPath), page);
    }
    for (const { out, render } of generators) {
      await put(join(tmp, 'files', out), await render({ repoDirs, shas }));
    }
  } catch (err) {
    await rm(tmp, { recursive: true, force: true });
    throw err;
  }
  return { tmp, files, shas, outs };
}

/** Regenerate `outDir` and the data files from each repo's `manifest.ref`. All-or-nothing: nothing is written until everything rendered. */
export async function sync({ vfRoot, manifest, outDir, fetch = true }) {
  assertOutDir(outDir);
  const siteRoot = siteRootFor(outDir);
  const { tmp, files, shas, outs } = await renderToTemp({ vfRoot, manifest, fetch });
  try {
    await rm(outDir, { recursive: true, force: true });
    await mkdir(dirname(outDir), { recursive: true });
    await cp(join(tmp, 'reference'), outDir, { recursive: true });
    for (const out of outs) {
      const target = join(siteRoot, out);
      await mkdir(dirname(target), { recursive: true });
      await cp(join(tmp, 'files', out), target);
    }
  } finally {
    await rm(tmp, { recursive: true, force: true });
  }
  return { files, shas, dataFiles: outs };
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
  const siteRoot = siteRootFor(outDir);
  const { tmp, outs } = await renderToTemp({ vfRoot, manifest, fetch });
  try {
    const fresh = await listRelative(join(tmp, 'reference'));
    const current = await listRelative(outDir);
    const freshSet = new Set(fresh);
    const currentSet = new Set(current);
    const diff = [];
    for (const p of fresh) {
      if (!currentSet.has(p)) diff.push(`added: ${p}`);
      else if (!(await readFile(join(tmp, 'reference', p))).equals(await readFile(join(outDir, p)))) diff.push(`changed: ${p}`);
    }
    for (const p of current) if (!freshSet.has(p)) diff.push(`removed: ${p}`);
    for (const out of outs) {
      const target = join(siteRoot, out);
      if (!(await exists(target))) diff.push(`added: ${out}`);
      else if (!(await readFile(join(tmp, 'files', out))).equals(await readFile(target))) diff.push(`changed: ${out}`);
    }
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
      console.error(`Synced output is out of date with ${manifest.ref}:`);
      for (const line of diff) console.error(`  ${line}`);
      console.error('Run `make sync` and commit the result.');
      process.exitCode = 1;
      return;
    }
    console.log('synced output is up to date');
    return;
  }

  const { files, shas, dataFiles } = await sync(args);
  for (const [repo, sha] of Object.entries(shas)) console.log(`${repo} @ ${sha.slice(0, 7)}`);
  console.log(`${files.length} pages written to ${manifest.outDir}`);
  console.log(`${dataFiles.length} data files written`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main(process.argv.slice(2)).catch((err) => {
    console.error(err.message);
    process.exit(1);
  });
}
