import { execFile } from 'node:child_process';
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

/** Sorted paths (relative to the repository root, like every path here) of the blobs directly inside `dir` at commit `sha`. Subdirectories are skipped. */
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

/** Sorted root-relative paths of every blob under `dir` at commit `sha`, at any depth. */
export async function listTree(repoDir, sha, dir) {
  const { stdout } = await git(repoDir, 'ls-tree', '-r', '-z', '--name-only', sha, '--', `${dir.replace(/\/+$/, '')}/`);
  return stdout.split('\0').filter(Boolean).sort();
}

/** File content of the root-relative `path` at commit `sha`, read from the object database (never the working tree). */
export async function readFile(repoDir, sha, path) {
  const { stdout } = await git(repoDir, 'show', `${sha}:${path}`);
  return stdout;
}

/** Sorted short names of the tags whose commit is reachable from `sha`. */
export async function tagsMergedInto(repoDir, sha) {
  const { stdout } = await git(repoDir, 'for-each-ref', `--merged=${sha}`, '--format=%(refname:short)', 'refs/tags/');
  return stdout.split('\n').filter(Boolean).sort();
}

/**
 * The newest commit reachable from `ref` that changed any of the root-relative `paths` (a path may be a
 * directory), or null when none did. Paths are literal, never globs. A committed file cannot name its own
 * commit, so the sync records this commit instead of `ref`: it stays put while unrelated commits land.
 */
export async function lastCommitTouching(repoDir, ref, paths) {
  if (paths.length === 0) return null;
  const { stdout } = await git(repoDir, '--literal-pathspecs', 'log', '-1', '--format=%H', ref, '--', ...paths);
  return stdout.trim() || null;
}

/** The root-relative `paths` that do not exist (as a file or a directory) at commit `sha`, in input order. */
export async function missingPaths(repoDir, sha, paths) {
  if (paths.length === 0) return [];
  const child = run('git', ['-C', repoDir, 'cat-file', '--batch-check'], { maxBuffer: MAX_BUFFER, encoding: 'utf8' });
  child.child.stdin.end(paths.map((p) => `${sha}:${p}\n`).join(''));
  const { stdout } = await child;
  const lines = stdout.split('\n');
  return paths.filter((_, i) => lines[i].endsWith(' missing'));
}
