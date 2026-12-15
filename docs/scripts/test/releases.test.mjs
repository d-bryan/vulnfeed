import test from 'node:test';
import assert from 'node:assert/strict';
import { latestRelease } from '../lib/releases.mjs';

// One version series since 0.4.0: only a plain vX.Y.Z tag is a release. The older per-component tags stay
// in the repository, and the server's v0.1.x ones are plain tags too, so they count until v0.4.0 exists.
test('latestRelease picks the highest plain vX.Y.Z tag by number, not by text', () => {
  assert.equal(latestRelease(['server/v9.0.0', 'sdk/go/v0.5.0', 'v0.4.0', 'v0.10.0', 'v0.11.0-rc1']), 'v0.10.0');
  assert.equal(latestRelease(['v0.9.0', 'v0.10.0', 'v0.2.1']), 'v0.10.0');
});

test('latestRelease ignores component tags, pre-releases and tags that are not versions', () => {
  const tags = ['sdk/v0.1.4', 'web/v0.1.0', 'charts/v0.3.0', 'v0.2.0-rc.1', 'release-9', '0.5.0', 'v1.2', 'v1.2.3.4', 'v0.1.3'];
  assert.equal(latestRelease(tags), 'v0.1.3');
});

test('latestRelease is null when no tag is a release', () => {
  assert.equal(latestRelease([]), null);
  assert.equal(latestRelease(['sdk/v0.1.4', 'nightly', 'sdk/go/v0.4.0']), null);
});

test('before v0.4.0 the highest plain tag is the server\'s v0.1.3', () => {
  const tags = ['v0.1.0', 'v0.1.1', 'v0.1.2', 'v0.1.3', 'sdk/v0.1.4', 'web/v0.1.0', 'charts/v0.3.0'];
  assert.equal(latestRelease(tags), 'v0.1.3');
  assert.equal(latestRelease([...tags, 'v0.4.0', 'sdk/go/v0.4.0']), 'v0.4.0');
});
