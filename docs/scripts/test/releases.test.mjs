import test from 'node:test';
import assert from 'node:assert/strict';
import { latestRelease } from '../lib/releases.mjs';

test('latestRelease picks the highest vX.Y.Z tag by number, not by text', () => {
  assert.equal(latestRelease(['v0.9.0', 'v0.10.0', 'v0.2.1']), 'v0.10.0');
  assert.equal(latestRelease(['v1.0.0', 'v0.99.99']), 'v1.0.0');
});

test('latestRelease ignores pre-releases and tags that are not versions', () => {
  assert.equal(latestRelease(['v0.1.3', 'v0.2.0-rc.1', 'release-9', '0.5.0', 'v1.2']), 'v0.1.3');
});

test('latestRelease is null when no tag is a release', () => {
  assert.equal(latestRelease([]), null);
  assert.equal(latestRelease(['nightly']), null);
});
