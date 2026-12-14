// Checks that every example under examples/ compiles against the in-tree SDK (`sdk/` of this repository).
// Local only: it needs the toolchains in mise.examples.toml
// (run `MISE_ENV=examples mise install` once). Usage: node scripts/examples-check.mjs [--lang=<group>]
//
// The SDK is read through `git archive HEAD sdk/<lang>` into a temp dir, a clean check: the working tree
// is never touched (mvn and pip would write build output into it) and uncommitted SDK edits are not seen.
import { execFile } from 'node:child_process';
import { copyFile, mkdir, mkdtemp, readFile, readdir, rm, stat, symlink, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, dirname, join, resolve } from 'node:path';
import { promisify } from 'node:util';
import { fileURLToPath } from 'node:url';
import { findRepoRoot } from './lib/repo-root.mjs';
import { extractArchive } from './lib/extract-archive.mjs';

const run = promisify(execFile);
const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const EXAMPLES = join(ROOT, 'examples');
const MAX_BUFFER = 64 * 1024 * 1024;

/** Files directly inside `dir` with one of `exts`, as absolute paths in name order. A missing dir is empty. */
async function files(dir, exts) {
  try {
    return (await readdir(join(ROOT, dir)))
      .filter((f) => exts.some((e) => f.endsWith(e)))
      .sort()
      .map((f) => join(ROOT, dir, f));
  } catch (err) {
    if (err.code === 'ENOENT') return [];
    throw err;
  }
}

/** Files for `lang` under `examples/patterns/<pattern>/<lang>/`, whichever patterns exist. */
async function patternFiles(lang, exts) {
  let patterns = [];
  try {
    patterns = (await readdir(join(EXAMPLES, 'patterns'))).sort();
  } catch (err) {
    if (err.code !== 'ENOENT') throw err;
  }
  const out = [];
  for (const p of patterns) out.push(...(await files(`examples/patterns/${p}/${lang}`, exts)));
  return out;
}

/** Run a tool and throw an error that carries its whole output. */
async function tool(cmd, args, opts = {}) {
  try {
    return await run(cmd, args, { maxBuffer: MAX_BUFFER, encoding: 'utf8', ...opts });
  } catch (err) {
    const out = [err.stdout, err.stderr].filter(Boolean).join('\n').trim();
    const e = new Error(`${cmd} ${args.join(' ')} failed${out ? `:\n${out}` : `: ${err.message}`}`);
    e.reported = true;
    throw e;
  }
}

const usage = (message) => Object.assign(new Error(`examples-check: ${message}`), { reported: true });

/** The SDK directories the groups read, repo-relative. The rest of `sdk/` (spec, docs, tests, tools) is not needed. */
const SDK_DIRS = ['go', 'java', 'python', 'typescript-fetch', 'typescript-angular'].map((d) => `sdk/${d}`);

/** Unpack `SDK_DIRS` at `ref` into `dir/sdk/<lang>/`: `git archive` streams a tar into `tar -x`. Only the object database is read. */
const unpackSdk = (repo, ref, dir) =>
  extractArchive({ archiveCmd: ['git', '-C', repo, 'archive', ref, ...SDK_DIRS], extractCmd: ['tar', '-x'], dir }).catch((err) => {
    throw usage(err.message);
  });


/** Write a tsconfig for `files` and run the pinned tsc on it. `paths` maps package names to SDK sources. */
async function tsc(tmp, name, fileList, paths, extra = {}) {
  const modules = join(EXAMPLES, 'node_modules');
  const config = {
    compilerOptions: {
      strict: true,
      noEmit: true,
      module: 'esnext',
      moduleResolution: 'bundler',
      target: 'es2024',
      types: ['node'],
      typeRoots: [join(modules, '@types')],
      skipLibCheck: true,
      paths,
      ...extra,
    },
    files: fileList,
  };
  const file = join(tmp, `tsconfig.${name}.json`);
  await writeFile(file, JSON.stringify(config, null, 2));
  await tool(join(modules, '.bin', 'tsc'), ['-p', file]);
}

// The Go SDK's module path (MR-SDK-031); the examples import it, the temp module replaces it with the unpacked sdk/go.
const GO_MODULE = 'github.com/d-bryan/vulnfeed/sdk/go';

const GROUPS = [
  {
    id: 'typescript-fetch',
    files: async () => [
      ...(await files('examples/sdk/typescript-fetch', ['.ts'])),
      ...(await files('examples/setup/typescript-fetch', ['.ts'])),
      ...(await patternFiles('typescript-fetch', ['.ts'])),
    ],
    check: ({ tmp, fileList }) =>
      tsc(tmp, 'fetch', fileList, { '@d-bryan/vulnfeed-sdk-fetch': [join(tmp, 'sdk/typescript-fetch/src/index.ts')] }),
  },
  {
    id: 'typescript-angular',
    files: async () => [
      ...(await files('examples/sdk/typescript-angular', ['.ts'])),
      ...(await files('examples/setup/typescript-angular', ['.ts'])),
    ],
    check: ({ tmp, fileList }) =>
      tsc(tmp, 'angular', fileList, { '@d-bryan/vulnfeed-sdk-angular': [join(tmp, 'sdk/typescript-angular/index.ts')] }, { experimentalDecorators: true }),
  },
  {
    id: 'react',
    files: () => files('examples/patterns/ui-component', ['.tsx']),
    check: ({ tmp, fileList }) =>
      tsc(tmp, 'react', fileList, { '@d-bryan/vulnfeed-sdk-fetch': [join(tmp, 'sdk/typescript-fetch/src/index.ts')] }, { jsx: 'react-jsx' }),
  },
  {
    id: 'go',
    files: async () => [
      ...(await files('examples/sdk/go', ['.go'])),
      ...(await files('examples/setup/go', ['.go'])),
      ...(await patternFiles('go', ['.go'])),
    ],
    check: async ({ tmp, fileList }) => {
      const dir = join(tmp, 'gocheck');
      for (const f of fileList) {
        // One directory per file, named for its group and base name: each snippet is its own package main.
        const group = basename(dirname(f)) === 'go' ? basename(dirname(dirname(f))) : basename(dirname(f));
        const target = join(dir, `${group}-${basename(f, '.go')}`);
        await mkdir(target, { recursive: true });
        await copyFile(f, join(target, 'main.go'));
      }
      await writeFile(
        join(dir, 'go.mod'),
        [
          'module vulnfeed-docs/examples',
          '',
          'go 1.27',
          '',
          `require ${GO_MODULE} v0.0.0`,
          '',
          `replace ${GO_MODULE} => ${join(tmp, 'sdk/go')}`,
          '',
        ].join('\n'),
      );
      await tool('go', ['mod', 'tidy'], { cwd: dir });
      await tool('go', ['vet', './...'], { cwd: dir });
      await tool('go', ['build', './...'], { cwd: dir });
    },
  },
  {
    id: 'java',
    files: async () => [...(await files('examples/sdk/java', ['.java'])), ...(await files('examples/setup/java', ['.java']))],
    check: async ({ tmp, fileList }) => {
      const pom = join(tmp, 'sdk/java/pom.xml');
      const cpFile = join(tmp, 'cp.txt');
      await tool('mvn', ['-B', '-q', '-f', pom, 'package', '-DskipTests']);
      await tool('mvn', ['-B', '-q', '-f', pom, 'dependency:build-classpath', `-Dmdep.outputFile=${cpFile}`]);
      const deps = (await readFile(cpFile, 'utf8')).trim();
      const out = join(tmp, 'javaout');
      await mkdir(out, { recursive: true });
      await tool('javac', ['-d', out, '-cp', `${join(tmp, 'sdk/java/target/classes')}:${deps}`, ...fileList]);
    },
  },
  {
    id: 'python',
    files: async () => [...(await files('examples/sdk/python', ['.py'])), ...(await files('examples/setup/python', ['.py']))],
    check: async ({ tmp, fileList }) => {
      const venv = join(tmp, 'venv');
      await tool('python', ['-m', 'venv', venv]);
      await tool(join(venv, 'bin/pip'), [
        'install',
        '--quiet',
        join(tmp, 'sdk/python'),
        'mypy==2.4.1',
        'types-python-dateutil==2.9.0.20261122',
      ]);
      await tool(join(venv, 'bin/mypy'), ['--cache-dir', join(tmp, 'mypy'), ...fileList]);
    },
  },
];

function parseArgs(argv) {
  let lang = null;
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === '--lang') lang = argv[++i];
    else if (a.startsWith('--lang=')) lang = a.slice('--lang='.length);
    else throw usage(`unknown argument ${a}`);
  }
  if (lang !== null && !GROUPS.some((g) => g.id === lang)) {
    throw usage(`unknown group "${lang}"; groups are ${GROUPS.map((g) => g.id).join(', ')}`);
  }
  return { lang };
}

async function main() {
  const { lang } = parseArgs(process.argv.slice(2));
  const groups = GROUPS.filter((g) => !lang || g.id === lang);
  const plan = [];
  for (const g of groups) plan.push({ g, fileList: await g.files() });
  if (plan.every((p) => p.fileList.length === 0)) {
    for (const { g } of plan) console.log(`examples-check: ${g.id} skipped (no files)`);
    return;
  }

  const repo = await findRepoRoot();
  const head = (await tool('git', ['-C', repo, 'rev-parse', '--short=12', 'HEAD'])).stdout.trim();
  const dirty = (await tool('git', ['-C', repo, 'status', '--porcelain', '--', ...SDK_DIRS])).stdout.trim();
  const tmp = await mkdtemp(join(tmpdir(), 'vulnfeed-examples-'));
  try {
    await unpackSdk(repo, 'HEAD', tmp);
    await stat(join(tmp, 'sdk'));
    // The SDK sources sit outside examples/, so their own imports (rxjs, @angular/*) resolve through this link.
    await symlink(join(EXAMPLES, 'node_modules'), join(tmp, 'node_modules'), 'dir');
    console.log(`examples-check: SDK at ${head}${dirty ? ' (uncommitted changes under sdk/ are not checked: commit them first)' : ''}`);
    // docs/examples is not a workspace member: its own lockfile, so the root workspace must not adopt it (MR-ROOT-030).
    await tool('pnpm', ['-C', EXAMPLES, 'install', '--frozen-lockfile', '--ignore-workspace']);
    for (const { g, fileList } of plan) {
      if (fileList.length === 0) {
        console.log(`examples-check: ${g.id} skipped (no files)`);
        continue;
      }
      await g.check({ tmp, fileList });
      console.log(`examples-check: ${g.id} ok (${fileList.length} files)`);
    }
  } finally {
    await rm(tmp, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error(err.reported ? err.message : (err.stack ?? err.message));
  process.exit(1);
});
