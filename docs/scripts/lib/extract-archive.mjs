import { spawn } from 'node:child_process';

/**
 * Pipe `archiveCmd` (a command that writes a tar stream) into `extractCmd` (one that reads it), run in `dir`.
 * Both are `[command, ...args]`. Resolves when both exit 0; otherwise rejects with the extractor's failure first,
 * because an early extractor exit makes the archiver die of a broken pipe or be killed here, and that is not the cause.
 */
export function extractArchive({ archiveCmd, extractCmd, dir }) {
  return new Promise((ok, fail) => {
    const archive = spawn(archiveCmd[0], archiveCmd.slice(1), { stdio: ['ignore', 'pipe', 'pipe'] });
    const extract = spawn(extractCmd[0], extractCmd.slice(1), { cwd: dir, stdio: ['pipe', 'ignore', 'pipe'] });
    const errors = { archive: '', extract: '' };
    archive.stderr.on('data', (d) => (errors.archive += d));
    extract.stderr.on('data', (d) => (errors.extract += d));
    archive.stdout.pipe(extract.stdin);
    // An early extractor exit closes the pipe. pipe() then pauses the archiver, which would block on a full OS pipe
    // forever, so stop it and let the extractor's exit code be reported.
    extract.stdin.on('error', () => archive.kill());
    const codes = {};
    const done = (name) => (code) => {
      codes[name] = code;
      if (name === 'extract' && code !== 0) archive.kill();
      if (!('archive' in codes) || !('extract' in codes)) return;
      if (codes.extract !== 0) fail(new Error(`${extractCmd[0]} failed: ${errors.extract.trim()}`));
      else if (codes.archive !== 0) fail(new Error(`${archiveCmd.join(' ')} failed: ${errors.archive.trim()}`));
      else ok();
    };
    archive.on('error', fail);
    extract.on('error', fail);
    archive.on('close', done('archive'));
    extract.on('close', done('extract'));
  });
}
