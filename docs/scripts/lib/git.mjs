import { execFile } from 'node:child_process';
import { promisify } from 'node:util';

const run = promisify(execFile);
const MAX_BUFFER = 64 * 1024 * 1024;

const git = (repoDir, ...args) => run('git', ['-C', repoDir, ...args], { maxBuffer: MAX_BUFFER, encoding: 'utf8' });

/**
 * Update origin/master and the tags in the source repo (the only network call the sync makes).
 * The tags give the latest release (`releases.json`); a fetch of one branch does not bring them.
 */
export async function fetchMaster(repoDir) {
  await git(repoDir, 'fetch', '--quiet', '--tags', 'origin', 'master');
}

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

/** Sorted repo-relative paths of the blobs directly inside `dir` at commit `sha`. Subdirectories are skipped. */
export async function listFiles(repoDir, sha, dir) {
  const { stdout } = await git(repoDir, 'ls-tree', '-z', sha, '--', `${dir.replace(/\/+$/, '')}/`);
  return stdout
    .split('\0')
    .filter(Boolean)
    .map((entry) => {
      const tab = entry.indexOf('\t');
      return { type: entry.slice(0, tab).split(' ')[1], path: entry.slice(tab + 1) };
    })
    .filter((e) => e.type === 'blob')
    .map((e) => e.path)
    .sort();
}

/** Sorted repo-relative paths of every blob under `dir` at commit `sha`, at any depth. */
export async function listTree(repoDir, sha, dir) {
  const { stdout } = await git(repoDir, 'ls-tree', '-r', '-z', '--name-only', sha, '--', `${dir.replace(/\/+$/, '')}/`);
  return stdout.split('\0').filter(Boolean).sort();
}

/** File content at commit `sha`, read from the object database (never the working tree). */
export async function readFile(repoDir, sha, path) {
  const { stdout } = await git(repoDir, 'show', `${sha}:${path}`);
  return stdout;
}

/** Sorted short names of the tags whose commit is reachable from `sha`. */
export async function tagsMergedInto(repoDir, sha) {
  const { stdout } = await git(repoDir, 'for-each-ref', `--merged=${sha}`, '--format=%(refname:short)', 'refs/tags/');
  return stdout.split('\n').filter(Boolean).sort();
}
