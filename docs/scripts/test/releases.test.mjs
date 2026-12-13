import test from 'node:test';
import assert from 'node:assert/strict';
import { latestRelease } from '../lib/releases.mjs';

test('latestRelease picks the highest vX.Y.Z tag by number, not by text', () => {
  assert.equal(latestRelease(['sdk/v0.9.0', 'sdk/v0.10.0', 'sdk/v0.2.1'], 'sdk'), 'v0.10.0');
  assert.equal(latestRelease(['web/v1.0.0', 'web/v0.99.99'], 'web'), 'v1.0.0');
});

test('latestRelease ignores pre-releases and tags that are not versions', () => {
  const tags = ['sdk/v0.1.4', 'sdk/v0.2.0-rc.1', 'sdk/release-9', 'sdk/0.5.0', 'sdk/v1.2', 'sdk/v1.2.3.4'];
  assert.equal(latestRelease(tags, 'sdk'), 'v0.1.4');
});

test('latestRelease is null when no tag is a release', () => {
  assert.equal(latestRelease([], 'sdk'), null);
  assert.equal(latestRelease(['sdk/nightly'], 'sdk'), null);
});

// The imported history: the server keeps its unprefixed tags, the others were renamed to `<component>/v*`.
const MONOREPO_TAGS = ['v0.1.0', 'v0.1.1', 'v0.1.2', 'v0.1.3', 'sdk/v0.1.0', 'sdk/v0.1.4', 'web/v0.1.0', 'charts/v0.1.0', 'charts/v0.3.0'];

test('another component\'s tags are never reported, so v0.1.3 is not the sdk\'s release', () => {
  assert.equal(latestRelease(MONOREPO_TAGS, 'sdk'), 'v0.1.4');
  assert.equal(latestRelease(MONOREPO_TAGS, 'web'), 'v0.1.0');
  assert.equal(latestRelease(MONOREPO_TAGS, 'charts'), 'v0.3.0');
  assert.equal(latestRelease(['v0.1.3'], 'sdk'), null);
  assert.equal(latestRelease(['v0.1.3', 'web/v0.1.0'], 'sdk'), null);
  assert.equal(latestRelease(['server/v0.1.3'], 'web'), null);
});

test('a component name is matched as a whole prefix', () => {
  assert.equal(latestRelease(['sdk-extra/v9.0.0', 'xsdk/v9.0.0', 'sdk/v0.1.4'], 'sdk'), 'v0.1.4');
  assert.equal(latestRelease(['sdk-extra/v9.0.0'], 'sdk'), null);
});

test('only a legacy component falls back to the unprefixed tags', () => {
  assert.equal(latestRelease(MONOREPO_TAGS, 'server', { legacy: true }), 'v0.1.3');
  assert.equal(latestRelease(MONOREPO_TAGS, 'server'), null);
  assert.equal(latestRelease(MONOREPO_TAGS, 'sdk', { legacy: false }), 'v0.1.4');
});

test('a prefixed server release wins over the legacy tags, even a numerically higher legacy one', () => {
  assert.equal(latestRelease(['v0.1.3', 'server/v0.2.0'], 'server', { legacy: true }), 'v0.2.0');
  assert.equal(latestRelease(['v9.0.0', 'server/v0.2.0'], 'server', { legacy: true }), 'v0.2.0');
});

test('the legacy fallback does not take another component\'s prefixed tag', () => {
  assert.equal(latestRelease(['sdk/v0.1.4'], 'server', { legacy: true }), null);
});
