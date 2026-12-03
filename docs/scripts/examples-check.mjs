// Checks that every example under examples/ compiles against the SDK at its synced commit.
// Local only: it needs the sibling vulnfeed-sdk checkout and the toolchains in mise.examples.toml
// (run `MISE_ENV=examples mise install` once). Usage: node scripts/examples-check.mjs [--lang=<group>]
//
// The SDK repo is read through `git archive` into a temp dir; its working tree is never touched.
import { execFile, spawn } from 'node:child_process';
import { copyFile, mkdir, mkdtemp, readFile, readdir, rm, stat, symlink, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, dirname, join, resolve } from 'node:path';
import { promisify } from 'node:util';
import { fileURLToPath } from 'node:url';
import { findVfRoot } from './lib/vf-root.mjs';
import { resolveCommit } from './lib/git.mjs';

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

/** Unpack `sdks/` at `sha` into `dir`: `git archive` streams a tar into `tar -x`. Only the object database is read. */
function extractArchive(sdk, sha, dir) {
  return new Promise((ok, fail) => {
    const stdio = ['ignore', 'pipe', 'pipe'];
    const git = spawn('git', ['-C', sdk, 'archive', sha, 'sdks'], { stdio });
    const tar = spawn('tar', ['-x', '-C', dir], { stdio: ['pipe', 'ignore', 'pipe'] });
    const errors = { git: '', tar: '' };
    git.stderr.on('data', (d) => (errors.git += d));
    tar.stderr.on('data', (d) => (errors.tar += d));
    git.stdout.pipe(tar.stdin);
    tar.stdin.on('error', () => {}); // an early tar exit is reported by its close code, not as EPIPE
    const codes = {};
    const done = (name) => (code) => {
      codes[name] = code;
      if (codes.git === undefined || codes.tar === undefined) return;
      if (codes.git !== 0) fail(usage(`git archive ${sha} sdks failed: ${errors.git.trim()}`));
      else if (codes.tar !== 0) fail(usage(`tar failed: ${errors.tar.trim()}`));
      else ok();
    };
    git.on('error', fail);
    tar.on('error', fail);
    git.on('close', done('git'));
    tar.on('close', done('tar'));
  });
}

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

const GROUPS = [
  {
    id: 'typescript-fetch',
    files: async () => [
      ...(await files('examples/sdk/typescript-fetch', ['.ts'])),
      ...(await files('examples/setup/typescript-fetch', ['.ts'])),
      ...(await patternFiles('typescript-fetch', ['.ts'])),
    ],
    check: ({ tmp, fileList }) =>
      tsc(tmp, 'fetch', fileList, { '@d-bryan/vulnfeed-sdk-fetch': [join(tmp, 'sdks/typescript-fetch/src/index.ts')] }),
  },
  {
    id: 'typescript-angular',
    files: async () => [
      ...(await files('examples/sdk/typescript-angular', ['.ts'])),
      ...(await files('examples/setup/typescript-angular', ['.ts'])),
    ],
    check: ({ tmp, fileList }) =>
      tsc(tmp, 'angular', fileList, { '@d-bryan/vulnfeed-sdk-angular': [join(tmp, 'sdks/typescript-angular/index.ts')] }, { experimentalDecorators: true }),
  },
  {
    id: 'react',
    files: () => files('examples/patterns/ui-component', ['.tsx']),
    check: ({ tmp, fileList }) =>
      tsc(tmp, 'react', fileList, { '@d-bryan/vulnfeed-sdk-fetch': [join(tmp, 'sdks/typescript-fetch/src/index.ts')] }, { jsx: 'react-jsx' }),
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
          'require github.com/d-bryan/vulnfeed-sdk/sdks/go v0.0.0',
          '',
          `replace github.com/d-bryan/vulnfeed-sdk/sdks/go => ${join(tmp, 'sdks/go')}`,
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
      const pom = join(tmp, 'sdks/java/pom.xml');
      const cpFile = join(tmp, 'cp.txt');
      await tool('mvn', ['-B', '-q', '-f', pom, 'package', '-DskipTests']);
      await tool('mvn', ['-B', '-q', '-f', pom, 'dependency:build-classpath', `-Dmdep.outputFile=${cpFile}`]);
      const deps = (await readFile(cpFile, 'utf8')).trim();
      const out = join(tmp, 'javaout');
      await mkdir(out, { recursive: true });
      await tool('javac', ['-d', out, '-cp', `${join(tmp, 'sdks/java/target/classes')}:${deps}`, ...fileList]);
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
        join(tmp, 'sdks/python'),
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

  const sdk = join(await findVfRoot(), 'vulnfeed-sdk');
  const sha = await resolveCommit(sdk, 'origin/master');
  const pinned = JSON.parse(await readFile(join(ROOT, 'src/data/provenance.json'), 'utf8'))['vulnfeed-sdk'];
  if (sha !== pinned) throw usage(`vulnfeed-sdk origin/master is ${sha}, docs are pinned to ${pinned}; run make sync`);
  const tmp = await mkdtemp(join(tmpdir(), 'vulnfeed-examples-'));
  try {
    await extractArchive(sdk, sha, tmp);
    await stat(join(tmp, 'sdks'));
    // The SDK sources sit outside examples/, so their own imports (rxjs, @angular/*) resolve through this link.
    await symlink(join(EXAMPLES, 'node_modules'), join(tmp, 'node_modules'), 'dir');
    console.log(`examples-check: SDK at ${sha.slice(0, 12)}`);
    await tool('pnpm', ['-C', EXAMPLES, 'install', '--frozen-lockfile']);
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
