import test from 'node:test';
import assert from 'node:assert/strict';
import { readTokens } from '../../src/lib/tokens.mjs';

/** WCAG relative luminance of a #rrggbb colour. */
function luminance(hex) {
  const [r, g, b] = hex.match(/[0-9a-f]{2}/gi).map((part) => {
    const c = parseInt(part, 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a, b) {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (light + 0.05) / (dark + 0.05);
}

test('dark canvas is pure black', () => {
  assert.equal(readTokens('dark').canvas, '#000000');
});

test('light canvas is pure white', () => {
  assert.equal(readTokens('light').canvas, '#ffffff');
});

test('code wells keep the same surface in both themes', () => {
  assert.equal(readTokens('dark')['code-bg'], readTokens('light')['code-bg']);
});

test('every code-* token shared by both themes holds one value', () => {
  const dark = readTokens('dark');
  const light = readTokens('light');
  const shared = Object.keys(dark).filter((k) => k.startsWith('code-') && k in light);
  assert.ok(shared.length >= 6, `expected the code-* tokens, got ${shared.join(', ')}`);
  for (const key of shared) assert.equal(dark[key], light[key], key);
});

// ec.config.mjs turns off Expressive Code's contrast correction so the tokens reach the page unaltered.
// Nothing else catches a palette that is too faint.
test('code text is at least 4.5:1 on the code well', () => {
  const dark = readTokens('dark');
  for (const name of ['code-ink', 'code-kw', 'code-fn', 'code-string', 'code-value', 'code-mute', 'code-charcoal']) {
    const ratio = contrast(dark[name], dark['code-bg']);
    assert.ok(ratio >= 4.5, `${name} is ${ratio.toFixed(2)}:1 on code-bg`);
  }
});

test('active tab labels and diagram box text are at least 4.5:1', () => {
  const dark = readTokens('dark');
  const ratio = contrast(dark['code-ink'], dark['code-tab-active']);
  assert.ok(ratio >= 4.5, `code-ink is ${ratio.toFixed(2)}:1 on code-tab-active`);
});

test('diagram lines are at least 3:1 on the well and on boxes', () => {
  const dark = readTokens('dark');
  for (const name of ['code-bg', 'code-tab-active']) {
    const ratio = contrast(dark['code-mute'], dark[name]);
    assert.ok(ratio >= 3, `code-mute is ${ratio.toFixed(2)}:1 on ${name}`);
  }
});

test('values are literals without the leading dashes on names', () => {
  const dark = readTokens('dark');
  assert.equal(dark['hairline-strong'], 'rgba(255,255,255,0.14)');
  assert.ok(!Object.keys(dark).some((k) => k.startsWith('--')));
});

test('an unknown theme is rejected', () => {
  assert.throws(() => readTokens('sepia'), /theme/);
});
