import test, { before, after } from 'node:test';
import assert from 'node:assert/strict';
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { hasCommit, missingPaths, resolveCommit, listFiles, listTree, readFile, tagsMergedInto } from '../lib/git.mjs';
import { makeRepo } from './helpers.mjs';

let root;
let repo;

before(async () => {
  root = await mkdtemp(join(tmpdir(), 'vfdocs-git-'));
  repo = await makeRepo(root, 'fixture', {
    'docs/adr/b.md': 'bravo\n',
    'docs/adr/a.md': 'alpha\n',
    'docs/adr/nested/c.md': 'charlie\n',
    'docs/other.md': 'other\n',
  });
});

after(() => rm(root, { recursive: true, force: true }));

test('resolveCommit returns the full SHA of HEAD', async () => {
  const sha = await resolveCommit(repo.dir, 'HEAD');
  assert.match(sha, /^[0-9a-f]{40}$/);
  assert.equal(sha, repo.sha);
});

test('resolveCommit rejects a missing ref', async () => {
  await assert.rejects(resolveCommit(repo.dir, 'nope'), /ref nope not found/);
});

test('hasCommit is true for a commit in the repo and false for one that is not', async () => {
  assert.equal(await hasCommit(repo.dir, repo.sha), true);
  assert.equal(await hasCommit(repo.dir, '0'.repeat(40)), false);
});

test('listFiles returns only direct child files, sorted', async () => {
  assert.deepEqual(await listFiles(repo.dir, 'docs/adr'), ['docs/adr/a.md', 'docs/adr/b.md']);
});

test('listTree lists nested files', async () => {
  assert.deepEqual(await listTree(repo.dir, 'docs/adr'), ['docs/adr/a.md', 'docs/adr/b.md', 'docs/adr/nested/c.md']);
});

test('readFile returns what is on disk, not the committed content', async () => {
  await writeFile(join(repo.dir, 'docs/adr/a.md'), 'overwritten in the working tree\n');
  assert.equal(await readFile(repo.dir, 'docs/adr/a.md'), 'overwritten in the working tree\n');
  await writeFile(join(repo.dir, 'docs/adr/a.md'), 'alpha\n');
});

test('listTree includes an untracked file, and leaves out a deleted one and an ignored one', async () => {
  const mono = await makeRepo(root, 'live', { 'c/kept.md': 'k\n', 'c/gone.md': 'g\n', 'c/sub/deep.md': 'd\n', '.gitignore': '*.log\n' });
  await writeFile(join(mono.dir, 'c/new.md'), 'untracked\n');
  await writeFile(join(mono.dir, 'c/build.log'), 'ignored\n');
  await mkdir(join(mono.dir, 'c/new dir'), { recursive: true });
  await writeFile(join(mono.dir, 'c/new dir/\u00e9t\u00e9 x.md'), 'spaces and non-ASCII\n');
  await rm(join(mono.dir, 'c/gone.md'));
  assert.deepEqual(await listTree(mono.dir, 'c'), ['c/kept.md', 'c/new dir/\u00e9t\u00e9 x.md', 'c/new.md', 'c/sub/deep.md']);
  assert.deepEqual(await listFiles(mono.dir, 'c/'), ['c/kept.md', 'c/new.md']);
  assert.deepEqual(await listTree(mono.dir, 'nope'), []);
});

test('tagsMergedInto lists the tags reachable from a commit, and only those', async () => {
  const { execFile } = await import('node:child_process');
  const { promisify } = await import('node:util');
  const run = promisify(execFile);
  const g = (...args) => run('git', ['-C', repo.dir, ...args]);
  const id = ['-c', 'user.name=t', '-c', 'user.email=t@example.invalid'];
  await g('tag', 'v0.1.0', repo.sha);
  await g(...id, 'commit', '--quiet', '--no-gpg-sign', '--allow-empty', '-m', 'later');
  await g(...id, 'tag', '-a', '-m', 'annotated', 'v0.2.0');
  const { stdout } = await g('rev-parse', 'HEAD');
  assert.deepEqual(await tagsMergedInto(repo.dir, repo.sha), ['v0.1.0']);
  assert.deepEqual(await tagsMergedInto(repo.dir, stdout.trim()), ['v0.1.0', 'v0.2.0']);
});

test('missingPaths lists the paths that are not a file or directory in the checkout, in input order', async () => {
  const mono = await makeRepo(root, 'missing', { 'a/one.txt': '1\n', 'a/sub/two.txt': '2\n', 'with space/x y.md': 'x\n', 'a/empty/gone.txt': 'g\n' });
  await rm(join(mono.dir, 'a/one.txt'));
  await rm(join(mono.dir, 'a/empty/gone.txt'));
  await writeFile(join(mono.dir, 'a/new.txt'), 'untracked\n');
  assert.deepEqual(
    await missingPaths(mono.dir, ['a/sub', 'a/one.txt', 'a/sub/two.txt', 'nope', 'with space/x y.md', 'a/new.txt', 'a/empty']),
    ['a/one.txt', 'nope', 'a/empty'],
  );
  assert.deepEqual(await missingPaths(mono.dir, []), []);
  assert.deepEqual(await missingPaths(mono.dir, ['a/sub']), []);
});

test('missingPaths reports Server/README.md when only server/README.md exists', async () => {
  // Case matters even on a case-insensitive file system such as macOS: git's answer decides, not the disk's.
  const mono = await makeRepo(root, 'case', { 'server/README.md': 'x\n' });
  assert.deepEqual(await missingPaths(mono.dir, ['Server/README.md', 'server/readme.md', 'server/README.md', 'Server']), ['Server/README.md', 'server/readme.md', 'Server']);
});

test('missingPaths accepts a directory that holds a file', async () => {
  const mono = await makeRepo(root, 'dirs', { 'sdk/docs/a.md': 'a\n' });
  assert.deepEqual(await missingPaths(mono.dir, ['sdk', 'sdk/docs', 'sdk/docs/']), []);
  await rm(join(mono.dir, 'sdk/docs/a.md'));
  assert.deepEqual(await missingPaths(mono.dir, ['sdk/docs']), ['sdk/docs']);
});
