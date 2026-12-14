#!/usr/bin/env node
// Syncs the reference pages and data files from this repository's components (`server/`, `sdk/`, `web/`, `deploy/`)
// at one commit, and moves the pinned GitHub links in the authored pages to the synced commit.
//
// Which commit goes into the output: the sync reads `manifest.ref` (`HEAD`), but records the newest commit at or
// below it that changed a path the output depends on. A committed file cannot name its own commit, so recording
// `HEAD` would turn `--check` red after every commit. The paths are not listed anywhere: every read and directory
// listing is recorded while rendering, plus the target of every pinned link, and written to `sync-paths.txt` so CI
// can run the docs job for a change to any of them. `releases.json` is the exception: it
// reads the tags merged into `HEAD`, so a new release tag turns `--check` red until the next sync.
import { mkdir, readFile, readdir, rm, stat, writeFile } from 'node:fs/promises';
import { dirname, isAbsolute, join, posix, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { REPO } from './lib/github.mjs';
import { findRepoRoot } from './lib/repo-root.mjs';
import { destPathFor, slugFor } from './lib/routes.mjs';
import { lastCommitTouching, listFiles, listTree, missingPaths, readFile as readSource, resolveCommit, tagsMergedInto } from './lib/git.mjs';
import { latestRelease } from './lib/releases.mjs';
import { pinDirPaths, pinPaths, pinProblems, readAuthored, repinText } from './lib/repin.mjs';
import { renderSyncPaths } from './lib/sync-paths.mjs';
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

/**
 * Reads of the repository at one commit, by component. Every path read or listed is recorded in `paths`
 * (root-relative), which is what the recorded commit depends on. Paths in and out are relative to the component's directory.
 */
function makeReader(repoRoot, sha, components) {
  const paths = new Set();
  const dirs = new Set(); // the directories among `paths`: they depend on everything beneath them
  const dirOf = (component) => {
    const dir = components[component];
    if (!dir) throw new Error(`unknown component "${component}": add it to "components" in the manifest`);
    return dir;
  };
  const full = (component, path) => posix.join(dirOf(component), path);
  const relative = (component) => (path) => posix.relative(dirOf(component), path);
  const readAt = (path) => {
    paths.add(path);
    return readSource(repoRoot, sha, path);
  };
  return {
    paths,
    dirs,
    full,
    dirOf,
    readAt,
    read: (component, path) => readAt(full(component, path)),
    files: async (component, dir) => {
      const root = full(component, dir);
      paths.add(root);
      dirs.add(root);
      return (await listFiles(repoRoot, sha, root)).map(relative(component));
    },
    tree: async (component, dir) => {
      const root = full(component, dir);
      paths.add(root);
      dirs.add(root);
      return (await listTree(repoRoot, sha, root)).map(relative(component));
    },
  };
}

/** `{ "commit": "<sha>" }`: the commit the output was synced at. */
const renderProvenance = ({ sha }) => JSON.stringify({ commit: sha }, null, 2) + '\n';

/** `{ "<component>": "vX.Y.Z" | null }`: each component's latest release tag merged into `HEAD`. */
async function renderReleases({ tags }, cfg) {
  const all = await tags();
  const legacy = new Set(cfg.legacyUnprefixed ?? []);
  const entries = [...cfg.components].sort().map((c) => [c, latestRelease(all, c, { legacy: legacy.has(c) })]);
  return JSON.stringify(Object.fromEntries(entries), null, 2) + '\n';
}

/** Build `api.json` from the server spec, once the SDK spec carries the same operations. */
async function renderApi({ reader }, api) {
  const serverText = await reader.read(api.component, api.spec);
  const sdkText = await reader.read(api.sdkComponent, api.sdkSpec);
  const { serverOnly, sdkOnly } = compareOperations(serverText, sdkText);
  if (serverOnly.length || sdkOnly.length) {
    const list = (ids) => (ids.length ? ids.join(', ') : '(none)');
    throw new Error(
      `operations differ between ${api.component} and ${api.sdkComponent}: server only: ${list(serverOnly)}; sdk only: ${list(sdkOnly)}. Release the SDK, then re-sync.`,
    );
  }
  return JSON.stringify(buildApi(serverText), null, 2) + '\n';
}

/** Build `sdk.json` from the SDK packages' own metadata. */
async function renderSdk({ reader }, sdk) {
  const texts = Object.fromEntries(await Promise.all(SDK_FILES.map(async (path) => [path, await reader.read(sdk.component, path)])));
  const javaPaths = await reader.tree(sdk.component, JAVA_SRC);
  return JSON.stringify(buildSdkMeta((path) => texts[path], javaPaths), null, 2) + '\n';
}

/** Build `schemas.json` from the server's schema manifest and the `.sql` and `.mmd` of each template an item names. */
async function renderSchemas({ reader, sha }, cfg) {
  const items = parseSchemaManifest(await reader.read(cfg.component, cfg.manifest));
  const firstItem = new Map();
  for (const { item, template } of items) if (!firstItem.has(template)) firstItem.set(template, item);
  const templates = {};
  for (const name of [...firstItem.keys()].sort()) {
    const read = async (ext) => {
      const path = posix.join(cfg.templates, `${name}.${ext}`);
      try {
        return await reader.read(cfg.component, path);
      } catch (err) {
        throw new Error(`schemas: ${firstItem.get(name)} names template ${name}, but ${reader.full(cfg.component, path)} is missing at ${sha}`, { cause: err });
      }
    };
    templates[name] = { sql: await read('sql'), mmd: await read('mmd') };
  }
  return JSON.stringify({ repo: REPO, items, templates }, null, 2) + '\n';
}

/**
 * Every data output the manifest declares, as `{ out, components, render }`: the path under the site root,
 * the components whose directories it reads and `render({ reader, sha, tags })` returning its text.
 * Declare a new generator here only: validation, the component union, rendering, writing and the check all derive from this list.
 */
function dataGenerators(manifest) {
  const data = manifest.data ?? {};
  const generators = [
    ...(data.copies ?? []).map(({ component, path, out }) => ({ out, components: [component], render: ({ reader }) => reader.read(component, path) })),
  ];
  if (data.provenance) {
    generators.push({ out: data.provenance.out, components: [], render: renderProvenance });
  }
  if (data.releases) {
    const unknown = data.releases.components.filter((c) => !(c in manifest.components));
    if (unknown.length) throw new Error(`releases: unknown component ${unknown.join(', ')}: add it to "components" in the manifest`);
    generators.push({ out: data.releases.out, components: [], render: (ctx) => renderReleases(ctx, data.releases) });
  }
  if (data.api) {
    generators.push({ out: data.api.out, components: [data.api.component, data.api.sdkComponent], render: (ctx) => renderApi(ctx, data.api) });
  }
  if (data.sdk) {
    generators.push({ out: data.sdk.out, components: [data.sdk.component], render: (ctx) => renderSdk(ctx, data.sdk) });
  }
  if (data.schemas) {
    generators.push({ out: data.schemas.out, components: [data.schemas.component], render: (ctx) => renderSchemas(ctx, data.schemas) });
  }
  const seen = new Set();
  for (const { out } of generators) {
    assertDataPath(out);
    if (seen.has(out)) throw new Error(`duplicate data output ${out}`);
    seen.add(out);
  }
  return generators;
}

/** Fail unless every component the sync reads has its directory at `sha`. */
async function assertComponentDirs(repoRoot, sha, manifest, generators) {
  const used = new Set([...manifest.sources.map((s) => s.component), ...generators.flatMap((g) => g.components)]);
  const dirs = [...used].map((component) => {
    const dir = manifest.components[component];
    if (!dir) throw new Error(`unknown component "${component}": add it to "components" in the manifest`);
    return dir;
  });
  const missing = await missingPaths(repoRoot, sha, dirs);
  if (missing.length) throw new Error(`component directory ${missing.map((d) => `${d}/`).join(', ')} not found at ${sha} (REPO_ROOT is ${repoRoot})`);
}

/** List every source file into FileEntries. Reads nothing but directory listings. */
async function planFiles(reader, manifest) {
  const files = [];
  const seen = new Set();
  for (const source of manifest.sources) {
    const match = new RegExp(source.match);
    for (const path of await reader.files(source.component, source.dir)) {
      const base = posix.basename(path);
      if (!match.test(base)) continue;
      const destPath = destPathFor(source.dest, base);
      if (seen.has(destPath)) throw new Error(`two sources map to ${destPath}`);
      seen.add(destPath);
      files.push({
        component: source.component,
        componentDir: reader.dirOf(source.component),
        repoPath: reader.full(source.component, path),
        destPath,
        slug: slugFor(manifest.prefix, destPath),
        kind: base.endsWith('.mmd') ? 'mmd' : 'md',
      });
    }
  }
  return files;
}

/** Render every page and data output as if the sync read commit `head` and recorded `sha`. Writes nothing. */
async function buildOutputs({ repoRoot, manifest, generators, head, sha }) {
  const reader = makeReader(repoRoot, head, manifest.components);
  let tagList;
  const tags = () => (tagList ??= tagsMergedInto(repoRoot, head));
  const files = await planFiles(reader, manifest);
  const pages = new Map();
  for (const file of files) {
    const text = await reader.readAt(file.repoPath);
    pages.set(file.destPath, renderPage({ text, file, sha, files, base: manifest.base }));
  }
  const data = new Map();
  for (const { out, render } of generators) data.set(out, await render({ reader, sha, tags }));
  return { files, pages, data, paths: [...reader.paths], dirs: [...reader.dirs] };
}

/**
 * Resolve `manifest.ref`, find the commit to record, and render every page, data output and repinned authored page.
 * Returns everything in memory: nothing is written, so a failure anywhere leaves the checkout untouched.
 */
async function render({ repoRoot, manifest, siteRoot }) {
  const generators = dataGenerators(manifest);
  const head = await resolveCommit(repoRoot, manifest.ref);
  await assertComponentDirs(repoRoot, head, manifest, generators);
  const authored = await readAuthored(siteRoot, manifest.pins);

  // First pass: render at `head` to learn which paths the output depends on.
  const probe = await buildOutputs({ repoRoot, manifest, generators, head, sha: head });
  const commit = (await lastCommitTouching(repoRoot, head, [...probe.paths, ...pinPaths(authored)])) ?? head;

  // `sync-paths.txt` lists what the recorded commit depends on, so CI can tell which changes need a docs sync.
  const pinDirs = pinDirPaths(authored);
  const syncPaths = manifest.syncPaths
    ? {
        out: manifest.syncPaths.out,
        text: renderSyncPaths({
          files: probe.paths.filter((p) => !probe.dirs.includes(p)),
          dirs: probe.dirs,
          pinFiles: pinPaths(authored).filter((p) => !pinDirs.includes(p)),
          pinDirs,
          exclude: manifest.syncPaths.exclude,
        }),
      }
    : null;

  const out = await buildOutputs({ repoRoot, manifest, generators, head, sha: commit });
  const pins = authored.map((page) => ({ ...page, next: repinText(page.text, commit) }));
  const problems = await pinProblems(repoRoot, commit, pins.map(({ rel, next }) => ({ rel, text: next })));
  if (problems.length) throw new Error(`pinned links do not resolve at ${commit}:\n  ${problems.join('\n  ')}`);
  return { head, commit, files: out.files, pages: out.pages, data: out.data, syncPaths, pins: pins.filter((p) => p.next !== p.text) };
}

/** Regenerate `outDir`, the data files and the pinned links from `manifest.ref`. All-or-nothing: nothing is written until everything rendered. */
export async function sync({ repoRoot, manifest, outDir }) {
  assertOutDir(outDir);
  const siteRoot = siteRootFor(outDir);
  const { head, commit, files, pages, data, syncPaths, pins } = await render({ repoRoot, manifest, siteRoot });
  const put = async (target, text) => {
    await mkdir(dirname(target), { recursive: true });
    await writeFile(target, text);
  };
  await rm(outDir, { recursive: true, force: true });
  await mkdir(outDir, { recursive: true });
  for (const [destPath, text] of pages) await put(join(outDir, destPath), text);
  for (const [out, text] of data) await put(join(siteRoot, out), text);
  if (syncPaths) await put(join(siteRoot, syncPaths.out), syncPaths.text);
  for (const { abs, next } of pins) await writeFile(abs, next);
  return { files, head, commit, dataFiles: [...data.keys()], pinned: pins.map((p) => p.rel) };
}

async function listRelative(dir) {
  if (!(await exists(dir))) return [];
  const entries = await readdir(dir, { recursive: true, withFileTypes: true });
  return entries
    .filter((e) => e.isFile())
    .map((e) => join(e.parentPath, e.name).slice(dir.length + 1).split(sep).join('/'))
    .sort();
}

/** Render in memory and compare with `outDir`, the data files and the authored pages; never writes. */
export async function checkSync({ repoRoot, manifest, outDir }) {
  assertOutDir(outDir);
  const siteRoot = siteRootFor(outDir);
  const { pages, data, syncPaths, pins } = await render({ repoRoot, manifest, siteRoot });
  const current = await listRelative(outDir);
  const currentSet = new Set(current);
  const diff = [];
  for (const [p, text] of pages) {
    if (!currentSet.has(p)) diff.push(`added: ${p}`);
    else if ((await readFile(join(outDir, p), 'utf8')) !== text) diff.push(`changed: ${p}`);
  }
  for (const p of current) if (!pages.has(p)) diff.push(`removed: ${p}`);
  const outputs = [...data, ...(syncPaths ? [[syncPaths.out, syncPaths.text]] : [])];
  for (const [out, text] of outputs) {
    const target = join(siteRoot, out);
    if (!(await exists(target))) diff.push(`added: ${out}`);
    else if ((await readFile(target, 'utf8')) !== text) diff.push(`changed: ${out}`);
  }
  for (const { rel } of pins) diff.push(`changed: ${rel}`);
  return { ok: diff.length === 0, diff };
}

/** `--ref <ref>` or `--ref=<ref>`, else null. */
function refFlag(argv) {
  const i = argv.findIndex((a) => a === '--ref' || a.startsWith('--ref='));
  if (i === -1) return null;
  const value = argv[i].startsWith('--ref=') ? argv[i].slice('--ref='.length) : argv[i + 1];
  if (!value) throw new Error('--ref needs a ref');
  return value;
}

async function main(argv) {
  const check = argv.includes('--check');
  const manifest = JSON.parse(await readFile(join(SCRIPTS_DIR, 'sync-manifest.json'), 'utf8'));
  const ref = refFlag(argv);
  if (ref) manifest.ref = ref;
  const outDir = resolve(SITE_ROOT, manifest.outDir);
  const repoRoot = await findRepoRoot();
  const args = { repoRoot, manifest, outDir };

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

  const { files, head, commit, dataFiles, pinned } = await sync(args);
  console.log(`${manifest.ref} is ${head.slice(0, 7)}; synced at ${commit.slice(0, 7)}`);
  console.log(`${files.length} pages written to ${manifest.outDir}`);
  console.log(`${dataFiles.length} data files written`);
  console.log(`${pinned.length} authored pages repinned`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main(process.argv.slice(2)).catch((err) => {
    console.error(err.message);
    process.exit(1);
  });
}
