import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdir, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';

const run = promisify(execFile);

/** Throwaway committer identity, so fixture repos commit on runners that configure none. */
const IDENTITY = ['-c', 'user.name=vulnfeed-docs-test', '-c', 'user.email=test@example.invalid'];

/**
 * Create a git repo `root/name` containing `files` ({ repoPath: text }), commit them,
 * and point refs/remotes/origin/master at the commit. Returns the repo dir and full SHA.
 */
export async function makeRepo(root, name, files) {
  const dir = join(root, name);
  const git = (...args) => run('git', ['-C', dir, ...args]);
  await mkdir(dir, { recursive: true });
  await git('init', '--quiet');
  for (const [path, text] of Object.entries(files)) {
    await mkdir(dirname(join(dir, path)), { recursive: true });
    await writeFile(join(dir, path), text);
  }
  await git('add', '-A');
  await git(...IDENTITY, 'commit', '--quiet', '--no-gpg-sign', '-m', 'fixture');
  const { stdout } = await git('rev-parse', 'HEAD');
  const sha = stdout.trim();
  await git('update-ref', 'refs/remotes/origin/master', 'HEAD');
  return { dir, sha };
}
