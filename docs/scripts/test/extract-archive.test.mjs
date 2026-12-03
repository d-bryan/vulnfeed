import test from 'node:test';
import assert from 'node:assert/strict';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { extractArchive } from '../lib/extract-archive.mjs';

async function inTmp(fn) {
  const dir = await mkdtemp(join(tmpdir(), 'extract-archive-'));
  try {
    return await fn(dir);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
}

test('extractArchive pipes the archiver into the extractor, run in dir', () =>
  inTmp(async (dir) => {
    await extractArchive({ archiveCmd: ['printf', 'hello'], extractCmd: ['sh', '-c', 'cat > out.txt'], dir });
    assert.equal(await readFile(join(dir, 'out.txt'), 'utf8'), 'hello');
  }));

// The archiver writes 20 MB, far more than an OS pipe holds, so it blocks forever once the extractor has gone
// unless the early exit stops it.
test('an extractor that exits early rejects promptly with its own failure', { timeout: 5000 }, () =>
  inTmp(async (dir) => {
    await assert.rejects(
      extractArchive({
        archiveCmd: ['sh', '-c', 'yes | head -c 20000000'],
        extractCmd: ['sh', '-c', 'echo bad tar >&2; exit 2'],
        dir,
      }),
      /sh failed: bad tar/,
    );
  }));

test('an archiver failure is reported when the extractor succeeds', { timeout: 5000 }, () =>
  inTmp(async (dir) => {
    await assert.rejects(
      extractArchive({ archiveCmd: ['sh', '-c', 'echo no such commit >&2; exit 128'], extractCmd: ['cat'], dir }),
      /failed: no such commit/,
    );
  }));
