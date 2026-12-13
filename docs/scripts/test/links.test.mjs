import test from 'node:test';
import assert from 'node:assert/strict';
import { rewriteLinks } from '../lib/links.mjs';

const SHA = '0123456789abcdef0123456789abcdef01234567';

function entry(repoPath, destPath, slug, repo = 'vulnfeed', kind = 'md') {
  return { repo, repoPath, destPath, slug, kind };
}

const adr1 = entry('docs/architecture/adr/ADR-001-a.md', 'server/adr/adr-001-a.md', 'reference/server/adr/adr-001-a');
const adr4 = entry('docs/architecture/adr/ADR-004-b.md', 'server/adr/adr-004-b.md', 'reference/server/adr/adr-004-b');
const arch = entry('docs/architecture/06-ARCHITECTURE.md', 'server/architecture/06-architecture.md', 'reference/server/architecture/06-architecture');
const files = [adr1, adr4, arch];

const BASE = '/vulnfeed-docs';
const GH = `https://github.com/d-bryan/vulnfeed/blob/${SHA}`;

function rw(body, file = adr1, entries = files) {
  return rewriteLinks(body, { file, sha: SHA, files: entries, base: BASE });
}

test('a link to a synced sibling becomes a site-absolute route', () => {
  assert.equal(rw('[x](ADR-004-b.md)'), '[x](/vulnfeed-docs/reference/server/adr/adr-004-b/)');
});

test('a synced target keeps its anchor on the route', () => {
  assert.equal(rw('[x](../06-ARCHITECTURE.md#container-view)'), '[x](/vulnfeed-docs/reference/server/architecture/06-architecture/#container-view)');
});

test('an unsynced file becomes a pinned GitHub blob link', () => {
  assert.equal(rw('[x](../../../internal/source/README.md)'), `[x](${GH}/internal/source/README.md)`);
});

test('an unsynced target keeps its anchor on the GitHub link', () => {
  assert.equal(rw('[x](../../../README.md#usage)'), `[x](${GH}/README.md#usage)`);
});

test('a directory target loses its trailing slash', () => {
  assert.equal(rw('[x](../diagrams/)'), `[x](${GH}/docs/architecture/diagrams)`);
});

test('an unsynced image becomes a raw.githubusercontent URL', () => {
  assert.equal(
    rw('![s](../../screenshot.png)'),
    `![s](https://raw.githubusercontent.com/d-bryan/vulnfeed/${SHA}/docs/screenshot.png)`,
  );
});

test('absolute URLs, fragments and root-relative paths are unchanged', () => {
  const body = '[a](https://example.com) [b](#local) [c](/abs/path) [d](mailto:a@b.c) [e](//cdn.example/x)';
  assert.equal(rw(body), body);
});

test('a fenced block is byte-for-byte unchanged', () => {
  const body = 'before\n```md\n[x](ADR-004-b.md)\n```\nafter [y](ADR-004-b.md)\n';
  assert.equal(rw(body), 'before\n```md\n[x](ADR-004-b.md)\n```\nafter [y](/vulnfeed-docs/reference/server/adr/adr-004-b/)\n');
});

test('a tilde fence is only closed by a tilde fence', () => {
  const body = '~~~\n```\n[x](ADR-004-b.md)\n~~~\n[y](ADR-004-b.md)';
  assert.equal(rw(body), '~~~\n```\n[x](ADR-004-b.md)\n~~~\n[y](/vulnfeed-docs/reference/server/adr/adr-004-b/)');
});

test('inline code is unchanged and surrounding links are still rewritten', () => {
  const body = 'use `[x](ADR-004-b.md)` or [y](ADR-004-b.md) and ``[z](ADR-004-b.md)``';
  assert.equal(rw(body), 'use `[x](ADR-004-b.md)` or [y](/vulnfeed-docs/reference/server/adr/adr-004-b/) and ``[z](ADR-004-b.md)``');
});

test('a reference definition is rewritten', () => {
  assert.equal(rw('[ref]: ADR-004-b.md'), '[ref]: /vulnfeed-docs/reference/server/adr/adr-004-b/');
});

test('a reference definition keeps its title and anchor', () => {
  assert.equal(rw('[ref]: ../06-ARCHITECTURE.md#c "Arch"'), '[ref]: /vulnfeed-docs/reference/server/architecture/06-architecture/#c "Arch"');
});

test('a footnote definition is not treated as a reference definition', () => {
  assert.equal(rw('[^1]: see ADR-004-b.md'), '[^1]: see ADR-004-b.md');
});

test('a link title is kept', () => {
  assert.equal(rw('[x](ADR-004-b.md "The title")'), '[x](/vulnfeed-docs/reference/server/adr/adr-004-b/ "The title")');
});

test('a linked image rewrites both the image and the link', () => {
  assert.equal(
    rw('[![b](../../b.svg)](ADR-004-b.md)'),
    `[![b](https://raw.githubusercontent.com/d-bryan/vulnfeed/${SHA}/docs/b.svg)](/vulnfeed-docs/reference/server/adr/adr-004-b/)`,
  );
});

test('several links on one line are all rewritten', () => {
  assert.equal(
    rw('[a](ADR-004-b.md) and [b](https://x.test) and [c](ADR-001-a.md)'),
    '[a](/vulnfeed-docs/reference/server/adr/adr-004-b/) and [b](https://x.test) and [c](/vulnfeed-docs/reference/server/adr/adr-001-a/)',
  );
});

test('the same repoPath in another repo is not a match', () => {
  const other = entry('docs/architecture/adr/ADR-004-b.md', 'sdk/adr/adr-004-b.md', 'reference/sdk/adr/adr-004-b', 'vulnfeed-sdk');
  assert.equal(rw('[x](ADR-004-b.md)', adr1, [adr1, other]), `[x](${GH}/docs/architecture/adr/ADR-004-b.md)`);
});

test('repoPath matching is case-sensitive', () => {
  assert.equal(rw('[x](adr-004-b.md)'), `[x](${GH}/docs/architecture/adr/adr-004-b.md)`);
});

test('a target that escapes the repo root is left unchanged', () => {
  assert.equal(rw('[x](../../../../outside.md)'), '[x](../../../../outside.md)');
});

test('GitHub links use the page repo', () => {
  const sdk = entry('docs/adr/0001-a.md', 'sdk/adr/0001-a.md', 'reference/sdk/adr/0001-a', 'vulnfeed-sdk');
  assert.equal(
    rw('[x](../../Makefile)', sdk, [sdk]),
    `[x](https://github.com/d-bryan/vulnfeed-sdk/blob/${SHA}/Makefile)`,
  );
});
