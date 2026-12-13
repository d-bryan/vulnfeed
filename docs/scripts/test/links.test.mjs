import test from 'node:test';
import assert from 'node:assert/strict';
import { rewriteLinks } from '../lib/links.mjs';

const SHA = '0123456789abcdef0123456789abcdef01234567';

// `repoPath` is relative to the repository root, so it starts with the component's directory.
function entry(repoPath, destPath, slug, component = 'server', type = 'md') {
  return { component, componentDir: component, repoPath, destPath, slug, kind: type };
}

const adr1 = entry('server/docs/architecture/adr/ADR-001-a.md', 'server/adr/adr-001-a.md', 'reference/server/adr/adr-001-a');
const adr4 = entry('server/docs/architecture/adr/ADR-004-b.md', 'server/adr/adr-004-b.md', 'reference/server/adr/adr-004-b');
const arch = entry('server/docs/architecture/06-ARCHITECTURE.md', 'server/architecture/06-architecture.md', 'reference/server/architecture/06-architecture');
const files = [adr1, adr4, arch];

const BASE = '/vulnfeed';
const GH = `https://github.com/d-bryan/vulnfeed/blob/${SHA}`;

function rw(body, file = adr1, entries = files) {
  return rewriteLinks(body, { file, sha: SHA, files: entries, base: BASE });
}

test('a link to a synced sibling becomes a site-absolute route', () => {
  assert.equal(rw('[x](ADR-004-b.md)'), '[x](/vulnfeed/reference/server/adr/adr-004-b/)');
});

test('a synced target keeps its anchor on the route', () => {
  assert.equal(rw('[x](../06-ARCHITECTURE.md#container-view)'), '[x](/vulnfeed/reference/server/architecture/06-architecture/#container-view)');
});

test('an unsynced file becomes a pinned GitHub blob link', () => {
  assert.equal(rw('[x](../../../internal/source/README.md)'), `[x](${GH}/server/internal/source/README.md)`);
});

test('an unsynced target keeps its anchor on the GitHub link', () => {
  assert.equal(rw('[x](../../../README.md#usage)'), `[x](${GH}/server/README.md#usage)`);
});

test('a directory target loses its trailing slash', () => {
  assert.equal(rw('[x](../diagrams/)'), `[x](${GH}/server/docs/architecture/diagrams)`);
});

test('an unsynced image becomes a raw.githubusercontent URL', () => {
  assert.equal(
    rw('![s](../../screenshot.png)'),
    `![s](https://raw.githubusercontent.com/d-bryan/vulnfeed/${SHA}/server/docs/screenshot.png)`,
  );
});

test('absolute URLs, fragments and root-relative paths are unchanged', () => {
  const body = '[a](https://example.com) [b](#local) [c](/abs/path) [d](mailto:a@b.c) [e](//cdn.example/x)';
  assert.equal(rw(body), body);
});

test('a fenced block is byte-for-byte unchanged', () => {
  const body = 'before\n```md\n[x](ADR-004-b.md)\n```\nafter [y](ADR-004-b.md)\n';
  assert.equal(rw(body), 'before\n```md\n[x](ADR-004-b.md)\n```\nafter [y](/vulnfeed/reference/server/adr/adr-004-b/)\n');
});

test('a tilde fence is only closed by a tilde fence', () => {
  const body = '~~~\n```\n[x](ADR-004-b.md)\n~~~\n[y](ADR-004-b.md)';
  assert.equal(rw(body), '~~~\n```\n[x](ADR-004-b.md)\n~~~\n[y](/vulnfeed/reference/server/adr/adr-004-b/)');
});

test('inline code is unchanged and surrounding links are still rewritten', () => {
  const body = 'use `[x](ADR-004-b.md)` or [y](ADR-004-b.md) and ``[z](ADR-004-b.md)``';
  assert.equal(rw(body), 'use `[x](ADR-004-b.md)` or [y](/vulnfeed/reference/server/adr/adr-004-b/) and ``[z](ADR-004-b.md)``');
});

test('a reference definition is rewritten', () => {
  assert.equal(rw('[ref]: ADR-004-b.md'), '[ref]: /vulnfeed/reference/server/adr/adr-004-b/');
});

test('a reference definition keeps its title and anchor', () => {
  assert.equal(rw('[ref]: ../06-ARCHITECTURE.md#c "Arch"'), '[ref]: /vulnfeed/reference/server/architecture/06-architecture/#c "Arch"');
});

test('a footnote definition is not treated as a reference definition', () => {
  assert.equal(rw('[^1]: see ADR-004-b.md'), '[^1]: see ADR-004-b.md');
});

test('a link title is kept', () => {
  assert.equal(rw('[x](ADR-004-b.md "The title")'), '[x](/vulnfeed/reference/server/adr/adr-004-b/ "The title")');
});

test('a linked image rewrites both the image and the link', () => {
  assert.equal(
    rw('[![b](../../b.svg)](ADR-004-b.md)'),
    `[![b](https://raw.githubusercontent.com/d-bryan/vulnfeed/${SHA}/server/docs/b.svg)](/vulnfeed/reference/server/adr/adr-004-b/)`,
  );
});

test('several links on one line are all rewritten', () => {
  assert.equal(
    rw('[a](ADR-004-b.md) and [b](https://x.test) and [c](ADR-001-a.md)'),
    '[a](/vulnfeed/reference/server/adr/adr-004-b/) and [b](https://x.test) and [c](/vulnfeed/reference/server/adr/adr-001-a/)',
  );
});

test('a page of another component is not a match', () => {
  const other = entry('sdk/docs/architecture/adr/ADR-004-b.md', 'sdk/adr/adr-004-b.md', 'reference/sdk/adr/adr-004-b', 'sdk');
  // Another component's page does not satisfy the link, even with the same path (it cannot happen with root-relative
  // paths today; the component check keeps it that way if a path is ever shared).
  assert.equal(rw('[x](ADR-004-b.md)', adr1, [adr1, other]), `[x](${GH}/server/docs/architecture/adr/ADR-004-b.md)`);
  assert.equal(rw('[x](ADR-004-b.md)', adr1, [adr1, { ...other, repoPath: adr4.repoPath }]), `[x](${GH}/server/docs/architecture/adr/ADR-004-b.md)`);
});

test('repoPath matching is case-sensitive', () => {
  assert.equal(rw('[x](adr-004-b.md)'), `[x](${GH}/server/docs/architecture/adr/adr-004-b.md)`);
});

test('a target that leaves the component directory is left unchanged', () => {
  assert.equal(rw('[x](../../../../outside.md)'), '[x](../../../../outside.md)');
  assert.equal(rw('[x](../../../../sdk/README.md)'), '[x](../../../../sdk/README.md)');
});

test('GitHub links name the monorepo and the component directory of the page', () => {
  const sdk = entry('sdk/docs/adr/0001-a.md', 'sdk/adr/0001-a.md', 'reference/sdk/adr/0001-a', 'sdk');
  assert.equal(
    rw('[x](../../Makefile)', sdk, [sdk]),
    `[x](https://github.com/d-bryan/vulnfeed/blob/${SHA}/sdk/Makefile)`,
  );
});
