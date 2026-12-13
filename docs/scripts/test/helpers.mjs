import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdir, rm, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';

const run = promisify(execFile);

/** Throwaway committer identity, so fixture repos commit on runners that configure none. */
const IDENTITY = ['-c', 'user.name=vulnfeed-docs-test', '-c', 'user.email=test@example.invalid'];

/**
 * Create a git repo `root/name` containing `files` ({ repoPath: text }) and commit them. The fixtures build one
 * fake monorepo, with a directory per component. Returns the repo dir and the full SHA of the commit.
 */
export async function makeRepo(root, name, files) {
  const dir = join(root, name);
  await mkdir(dir, { recursive: true });
  await run('git', ['-C', dir, 'init', '--quiet']);
  const repo = { dir, sha: '' };
  await commitFiles(repo, files, 'fixture');
  return repo;
}

/** Write `files` ({ repoPath: text | null }; null deletes), commit them and move `repo.sha` to the new commit. */
export async function commitFiles(repo, files, message = 'change') {
  const git = (...args) => run('git', ['-C', repo.dir, ...args]);
  for (const [path, text] of Object.entries(files)) {
    if (text === null) {
      await rm(join(repo.dir, path), { force: true });
    } else {
      await mkdir(dirname(join(repo.dir, path)), { recursive: true });
      await writeFile(join(repo.dir, path), text);
    }
  }
  await git('add', '-A');
  await git(...IDENTITY, 'commit', '--quiet', '--no-gpg-sign', '--allow-empty', '-m', message);
  repo.sha = (await git('rev-parse', 'HEAD')).stdout.trim();
  return repo.sha;
}

/** Tag the current commit of `repo`, with an annotated tag when `message` is given. */
export async function tagCommit(repo, name, message) {
  const git = (...args) => run('git', ['-C', repo.dir, ...args]);
  await git(...IDENTITY, 'tag', ...(message ? ['-a', '-m', message] : []), name);
}
