import { execFile } from 'node:child_process';
import { promisify } from 'node:util';

const execFileP = promisify(execFile);

/**
 * The root of the repository the sync reads: `REPO_ROOT` when set, otherwise the top level of the
 * working tree that holds `cwd` (`git rev-parse --show-toplevel`, so a worktree resolves to itself).
 */
export async function findRepoRoot({ env = process.env, cwd = process.cwd() } = {}) {
  if (env.REPO_ROOT) return env.REPO_ROOT;
  try {
    const { stdout } = await execFileP('git', ['rev-parse', '--show-toplevel'], { cwd });
    return stdout.trim();
  } catch (err) {
    throw new Error(`not inside a git repository (${cwd}); run from the checkout or set REPO_ROOT`, { cause: err });
  }
}
