import test from 'node:test';
import assert from 'node:assert/strict';
import { readTokens } from '../../src/lib/tokens.mjs';

test('dark canvas is pure black', () => {
  assert.equal(readTokens('dark').canvas, '#000000');
});

test('light canvas is pure white', () => {
  assert.equal(readTokens('light').canvas, '#ffffff');
});

test('code wells keep the same surface in both themes', () => {
  assert.equal(readTokens('dark')['surface-deep'], readTokens('light')['surface-deep']);
});

test('every code-* token shared by both themes holds one value', () => {
  const dark = readTokens('dark');
  const light = readTokens('light');
  const shared = Object.keys(dark).filter((k) => k.startsWith('code-') && k in light);
  assert.ok(shared.length >= 6, `expected the code-* tokens, got ${shared.join(', ')}`);
  for (const key of shared) assert.equal(dark[key], light[key], key);
});

test('values are literals without the leading dashes on names', () => {
  const dark = readTokens('dark');
  assert.equal(dark['hairline-strong'], 'rgba(255,255,255,0.14)');
  assert.ok(!Object.keys(dark).some((k) => k.startsWith('--')));
});

test('an unknown theme is rejected', () => {
  assert.throws(() => readTokens('sepia'), /theme/);
});
