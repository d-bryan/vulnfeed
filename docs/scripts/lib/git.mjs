import { execFile } from 'node:child_process';
import { readFile as readDisk, stat } from 'node:fs/promises';
import { join } from 'node:path';
import { promisify } from 'node:util';

const run = promisify(execFile);
const MAX_BUFFER = 64 * 1024 * 1024;

const git = (repoDir, ...args) => run('git', ['-C', repoDir, ...args], { maxBuffer: MAX_BUFFER, encoding: 'utf8' });

/** Full 40-hex SHA of `ref`, or a "ref not found" error. */
export async function resolveCommit(repoDir, ref) {
  try {
    const { stdout } = await git(repoDir, 'rev-parse', '--verify', '--quiet', `${ref}^{commit}`);
    return stdout.trim();
  } catch {
    throw new Error(`${repoDir}: ref ${ref} not found`);
  }
}

/** Whether commit `sha` is in the repo's object database (`git cat-file -e <sha>^{commit}`). */
export async function hasCommit(repoDir, sha) {
  try {
    await git(repoDir, 'cat-file', '-e', `${sha}^{commit}`);
    return true;
  } catch {
    return false;
  }
}

/** `dir` without trailing slashes, as the prefix of every path inside it. */
const prefixOf = (dir) => `${dir.replace(/\/+$/, '')}/`;

/**
 * The files of the checkout: what git tracks plus what it does not track and does not ignore (the answer to "which
 * files exist"), minus what is gone from the disk. Sorted, relative to `repoDir`, directories left out.
 * `ls-files` answers with the case of the index, so a path in another case is not found even on a case-insensitive disk.
 */
async function checkoutFiles(repoDir, ...pathspec) {
  const { stdout } = await git(repoDir, '--literal-pathspecs', 'ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', ...pathspec);
  const listed = [...new Set(stdout.split('\0').filter(Boolean))].sort();
  const present = await Promise.all(listed.map((path) => stat(join(repoDir, path)).then((s) => s.isFile(), () => false)));
  return listed.filter((_, i) => present[i]);
}

/** Sorted root-relative paths of every file under `dir` in the checkout, at any depth. */
export async function listTree(repoDir, dir) {
  const prefix = prefixOf(dir);
  // The pathspec only narrows the listing; the prefix test keeps the case exact where git's pathspec ignores case.
  return (await checkoutFiles(repoDir, prefix)).filter((path) => path.startsWith(prefix));
}

/** Sorted root-relative paths of the files directly inside `dir` in the checkout. Subdirectories are skipped. */
export async function listFiles(repoDir, dir) {
  const prefix = prefixOf(dir);
  return (await listTree(repoDir, dir)).filter((path) => !path.slice(prefix.length).includes('/'));
}

/** Content of the root-relative `path`, read from the disk. */
export async function readFile(repoDir, path) {
  return readDisk(join(repoDir, path), 'utf8');
}

/** Sorted short names of the tags whose commit is reachable from `sha`. */
export async function tagsMergedInto(repoDir, sha) {
  const { stdout } = await git(repoDir, 'for-each-ref', `--merged=${sha}`, '--format=%(refname:short)', 'refs/tags/');
  return stdout.split('\n').filter(Boolean).sort();
}

/** The root-relative `paths` that are neither a file nor a directory holding a file in the checkout, in input order. */
export async function missingPaths(repoDir, paths) {
  if (paths.length === 0) return [];
  const files = await checkoutFiles(repoDir);
  const wanted = paths.map((p) => p.replace(/\/+$/, ''));
  const found = new Set();
  for (const file of files) {
    // Every directory above the file exists, and so does the file itself.
    found.add(file);
    for (let slash = file.lastIndexOf('/'); slash > 0; slash = file.lastIndexOf('/', slash - 1)) found.add(file.slice(0, slash));
  }
  return paths.filter((_, i) => !found.has(wanted[i]));
}
