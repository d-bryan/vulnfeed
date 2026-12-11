import test from 'node:test';
import assert from 'node:assert/strict';
import { heroBadges } from '../../src/lib/badges.mjs';
import releases from '../../src/data/releases.json' with { type: 'json' };
import sdk from '../../src/data/sdk.json' with { type: 'json' };

const SDK = (...versions) => ({
  apiVersion: '1',
  sdks: versions.map((version, i) => ({ id: `s${i}`, version })),
});

test('the badges name the server release, the SDK version and the API version', () => {
  const badges = heroBadges({
    releases: { vulnfeed: 'v0.4.0' },
    sdk: { ...SDK('1.2.0', '1.2.0', null, '1.2.0', '1.2.0'), apiVersion: '0.3.1' },
  });
  assert.deepEqual(badges, [
    { label: 'Server v0.4.0 released', status: 'healthy' },
    { label: 'Five SDKs at 1.2.0 (API 0.3.1)' },
    { label: 'Four repos' },
  ]);
});

test('no server badge without a server release', () => {
  const badges = heroBadges({ releases: { vulnfeed: null }, sdk: SDK('1.0.0') });
  assert.deepEqual(badges.map((b) => b.label), ['One SDK at 1.0.0 (API 1)', 'Four repos']);
});

test('SDKs at different versions are refused, so the badge cannot round them off', () => {
  assert.throws(
    () => heroBadges({ releases: {}, sdk: SDK('1.0.0', '1.1.0') }),
    /SDK versions differ: 1\.0\.0, 1\.1\.0/,
  );
});

test('the API version is the one the SDKs pinned, not the server spec\'s', () => {
  // The server spec can move past the SDK's pin; the badge must still name what the SDKs were generated from.
  const labels = heroBadges({ releases: {}, sdk: { ...SDK('1.0.0'), apiVersion: '0.1.1' }, api: { info: { version: '0.2.0' } } });
  assert.equal(labels[0].label, 'One SDK at 1.0.0 (API 0.1.1)');
});

test('SDK data without an apiVersion is refused', () => {
  const { apiVersion, ...sdk } = SDK('1.0.0');
  assert.throws(() => heroBadges({ releases: {}, sdk }), /sdk\.json has no apiVersion/);
});

test('the committed data gives a server release and one SDK version', () => {
  const labels = heroBadges({ releases, sdk }).map((b) => b.label);
  assert.match(labels[0], /^Server v\d+\.\d+\.\d+ released$/);
  assert.match(labels[1], /^Five SDKs at \d+\.\d+\.\d+ \(API \d+\.\d+\.\d+\)$/);
});
