#!/usr/bin/env node
// Generates the reference pages and data files from this repository's components (`server/`, `sdk/`, `web/`, `deploy/`)
// as they are on disk, and checks that the GitHub links in the authored pages name `master` and paths that exist.
// Nothing it writes is committed: `make build` and `make dev` run it first (DEV-56).
//
// Which files exist is git's answer (tracked, plus untracked and not ignored) minus what is gone from the disk; their
// content is read from disk, so an uncommitted edit shows up. `provenance.json` records the SHA of `HEAD`, with no
// mark for an edit that is not committed. `releases.json` reads the tags merged into `HEAD`.
import { mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { dirname, isAbsolute, join, posix, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { REPO } from './lib/github.mjs';
import { findRepoRoot } from './lib/repo-root.mjs';
import { destPathFor, slugFor } from './lib/routes.mjs';
import { listFiles, listTree, missingPaths, readFile as readSource, resolveCommit, tagsMergedInto } from './lib/git.mjs';
import { latestRelease } from './lib/releases.mjs';
import { linkProblems, readPages } from './lib/master-links.mjs';
import { buildSdkMeta, JAVA_SRC, SDK_FILES } from './lib/sdk-meta.mjs';
import { renderPage } from './lib/transform.mjs';
import { buildApi, compareOperations } from './lib/openapi.mjs';
import { parseSchemaManifest } from './lib/schemas.mjs';

const SCRIPTS_DIR = dirname(fileURLToPath(import.meta.url));
const SITE_ROOT = resolve(SCRIPTS_DIR, '..');
const OUT_DIR_SUFFIX = 'src/content/docs/reference';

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

/** Reads of the repository's checkout, by component. Paths in and out are relative to the component's directory. */
function makeReader(repoRoot, components) {
  const dirOf = (component) => {
    const dir = components[component];
    if (!dir) throw new Error(`unknown component "${component}": add it to "components" in the manifest`);
    return dir;
  };
  const full = (component, path) => posix.join(dirOf(component), path);
  const relative = (component) => (path) => posix.relative(dirOf(component), path);
  const readAt = (path) => readSource(repoRoot, path);
  return {
    full,
    dirOf,
    readAt,
    read: (component, path) => readAt(full(component, path)),
    files: async (component, dir) => (await listFiles(repoRoot, full(component, dir))).map(relative(component)),
    tree: async (component, dir) => (await listTree(repoRoot, full(component, dir))).map(relative(component)),
  };
}

/** `{ "commit": "<sha>" }`: the commit the output was generated from. */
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
async function renderSchemas({ reader }, cfg) {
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
        throw new Error(`schemas: ${firstItem.get(name)} names template ${name}, but ${reader.full(cfg.component, path)} is missing from the checkout`, { cause: err });
      }
    };
    templates[name] = { sql: await read('sql'), mmd: await read('mmd') };
  }
  return JSON.stringify({ repo: REPO, items, templates }, null, 2) + '\n';
}

/**
 * Every data output the manifest declares, as `{ out, components, render }`: the path under the site root,
 * the components whose directories it reads and `render({ reader, sha, tags })` returning its text.
 * Declare a new generator here only: validation, the component union, rendering and writing all derive from this list.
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

/** Fail unless every component the sync reads has its directory in the checkout. */
async function assertComponentDirs(repoRoot, manifest, generators) {
  const used = new Set([...manifest.sources.map((s) => s.component), ...generators.flatMap((g) => g.components)]);
  const dirs = [...used].map((component) => {
    const dir = manifest.components[component];
    if (!dir) throw new Error(`unknown component "${component}": add it to "components" in the manifest`);
    return dir;
  });
  const missing = await missingPaths(repoRoot, dirs);
  if (missing.length) throw new Error(`component directory ${missing.map((d) => `${d}/`).join(', ')} not found in the checkout (REPO_ROOT is ${repoRoot})`);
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
      });
    }
  }
  return files;
}

/**
 * Render every page and data output from the checkout, after checking the links in the authored pages. `HEAD`'s SHA
 * goes into `provenance.json` and the pages' source links.
 * Returns everything in memory: nothing is written, so a failure anywhere leaves the checkout untouched.
 */
async function render({ repoRoot, manifest, outDir, siteRoot }) {
  const generators = dataGenerators(manifest);
  const head = await resolveCommit(repoRoot, 'HEAD');
  await assertComponentDirs(repoRoot, manifest, generators);

  if (manifest.linkCheck) {
    const pages = await readPages(siteRoot, manifest.linkCheck.content, { skip: outDir });
    if (pages.length === 0) throw new Error(`no pages found under ${manifest.linkCheck.content}: check "linkCheck" in sync-manifest.json`);
    const problems = await linkProblems(repoRoot, pages);
    if (problems.length) throw new Error(`GitHub links in the authored pages do not resolve in the checkout:\n  ${problems.join('\n  ')}`);
  }

  const reader = makeReader(repoRoot, manifest.components);
  let tagList;
  const tags = () => (tagList ??= tagsMergedInto(repoRoot, head));
  const files = await planFiles(reader, manifest);
  const pages = new Map();
  for (const file of files) {
    const text = await reader.readAt(file.repoPath);
    pages.set(file.destPath, renderPage({ text, file, sha: head, files, base: manifest.base }));
  }
  const data = new Map();
  for (const { out, render: renderOut } of generators) data.set(out, await renderOut({ reader, sha: head, tags }));
  return { head, files, pages, data };
}

/** Regenerate `outDir` and the data files from the checkout. All-or-nothing: nothing is written until everything rendered. */
export async function sync({ repoRoot, manifest, outDir }) {
  assertOutDir(outDir);
  const siteRoot = siteRootFor(outDir);
  const { head, files, pages, data } = await render({ repoRoot, manifest, outDir, siteRoot });
  const put = async (target, text) => {
    await mkdir(dirname(target), { recursive: true });
    await writeFile(target, text);
  };
  await rm(outDir, { recursive: true, force: true });
  await mkdir(outDir, { recursive: true });
  for (const [destPath, text] of pages) await put(join(outDir, destPath), text);
  for (const [out, text] of data) await put(join(siteRoot, out), text);
  return { files, head, dataFiles: [...data.keys()] };
}

async function main(argv) {
  // --ref used to pick another commit; refuse it rather than ignore it and read the checkout without a word.
  if (argv.length) throw new Error(`unexpected argument ${argv[0]}: the sync takes no arguments and reads the checkout`);
  const manifest = JSON.parse(await readFile(join(SCRIPTS_DIR, 'sync-manifest.json'), 'utf8'));
  const outDir = resolve(SITE_ROOT, manifest.outDir);
  const repoRoot = await findRepoRoot();

  const { files, head, dataFiles } = await sync({ repoRoot, manifest, outDir });
  console.log(`read the checkout; HEAD is ${head.slice(0, 7)}`);
  console.log(`${files.length} pages written to ${manifest.outDir}`);
  console.log(`${dataFiles.length} data files written`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main(process.argv.slice(2)).catch((err) => {
    console.error(err.message);
    process.exit(1);
  });
}
