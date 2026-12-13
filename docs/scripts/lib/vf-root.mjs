import { execFile } from 'node:child_process';
import { realpath } from 'node:fs/promises';
import { dirname } from 'node:path';
import { promisify } from 'node:util';

const execFileP = promisify(execFile);

/**
 * Locate the `vf/` directory that holds the sibling repos.
 * Uses `VF_ROOT` when set; otherwise two levels above the git common dir, which
 * resolves correctly from the main checkout and from any worktree of it.
 */
export async function findVfRoot({ env = process.env, cwd = process.cwd() } = {}) {
  if (env.VF_ROOT) return env.VF_ROOT;
  const { stdout } = await execFileP(
    'git',
    ['rev-parse', '--path-format=absolute', '--git-common-dir'],
    { cwd },
  );
  return realpath(dirname(dirname(stdout.trim())));
}
