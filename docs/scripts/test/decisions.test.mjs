import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { plainTitle, prepareDecision, slugForDecision, withoutCode } from '../../src/lib/decisions.mjs';

const DECISIONS = join(dirname(fileURLToPath(import.meta.url)), '..', '..', 'decisions');

test('slugForDecision lowercases an ADR and turns the README into the index', () => {
  assert.equal(slugForDecision('ADR-M001-monorepo.md'), 'adr-m001-monorepo');
  assert.equal(slugForDecision('README.md'), 'index');
});

test('prepareDecision takes the title from the first heading and drops it from the body', () => {
  const out = prepareDecision('ADR-M009-x.md', '# ADR-M009: A title\n\n- Status: Accepted\n\n## Context\n\ntext\n');
  assert.equal(out.id, 'decisions/adr-m009-x');
  assert.equal(out.data.title, 'ADR-M009: A title');
  assert.equal(out.body, '- Status: Accepted\n\n## Context\n\ntext\n');
});

test('prepareDecision refuses a file that does not start with a heading', () => {
  assert.throws(() => prepareDecision('ADR-M009-x.md', 'no heading\n# Late\n'), /first line must be a "# Title"/);
  assert.throws(() => prepareDecision('ADR-M009-x.md', ''), /first line must be a "# Title"/);
});

test('the README is the section index and labelled Overview', () => {
  const out = prepareDecision('README.md', '# Monorepo decisions\n\ntext\n');
  assert.equal(out.id, 'decisions/index');
  assert.deepEqual(out.data.sidebar, { label: 'Overview' });
});

test('links to a sibling file become site-absolute links under the base', () => {
  const text = [
    '# T',
    '',
    '| [M001](ADR-M001-monorepo.md) | x |',
    'see [the matrix](ADR-M005-propagation-matrix.md) and [up](README.md)',
    'and [elsewhere](../other.md) and [web](https://example.com/ADR-M001-monorepo.md)',
  ].join('\n');
  const { body } = prepareDecision('README.md', text, '/vulnfeed');
  assert.match(body, /\[M001\]\(\/vulnfeed\/decisions\/adr-m001-monorepo\/\)/);
  assert.match(body, /\(\/vulnfeed\/decisions\/adr-m005-propagation-matrix\/\)/);
  assert.match(body, /\[up\]\(\/vulnfeed\/decisions\/\)/);
  assert.match(body, /\(\.\.\/other\.md\)/, 'a link out of the folder stays as written');
  assert.match(body, /\(https:\/\/example\.com\/ADR-M001-monorepo\.md\)/, 'an external link stays as written');
});

// starlight-links-validator sees no heading ids on a loader-rendered page, so it rejects every #anchor into
// one (verified on Astro 7.4.14 with validator 0.27.1). The loader fails first and names the line.
test('an #anchor link to a sibling page or to the same page is refused, with the line', () => {
  const sibling = '# T\n\n## A\n\nsee [x](ADR-M005-propagation-matrix.md#decision)\n';
  assert.throws(() => prepareDecision('ADR-M009-x.md', sibling, '/vulnfeed'), /ADR-M009-x\.md:5: .*ADR-M005-propagation-matrix\.md#decision.*without the #anchor/);
  const same = '\n# T\n\ntext\n[up](#context)\n';
  assert.throws(() => prepareDecision('ADR-M009-x.md', same), /ADR-M009-x\.md:5: .*#context/);
});

test('an #anchor inside a code span, a code fence or an external link is not a link into a decisions page', () => {
  const text = '# T\n\nWrite `[x](#anchor)` like this, or [web](https://example.com/p#frag).\n\n```md\n[x](#anchor)\n```\n';
  assert.doesNotThrow(() => prepareDecision('ADR-M009-x.md', text, '/vulnfeed'));
});

test('plainTitle strips inline code, links and emphasis from a heading', () => {
  assert.equal(plainTitle('ADR-M004: No committed Go workspace (`go.work`)'), 'ADR-M004: No committed Go workspace (go.work)');
  assert.equal(plainTitle('A **bold**, an *italic* and a [link](https://example.com/x) with snake_case_name'), 'A bold, an italic and a link with snake_case_name');
  assert.equal(plainTitle('``a`b`` and `c`'), 'a`b and c');
  assert.equal(plainTitle('Plain title'), 'Plain title');
});

test('the title of a heading with inline code comes out as plain text', () => {
  const { data } = prepareDecision('ADR-M004-x.md', '# ADR-M004: No committed Go workspace (`go.work`)\n\ntext\n');
  assert.equal(data.title, 'ADR-M004: No committed Go workspace (go.work)');
  assert.throws(() => prepareDecision('ADR-M009-x.md', '# [](x)\n'), /heading is empty/);
});

test('withoutCode drops fences and inline code, so a code-span example is not a leftover link', () => {
  const text = 'a `[x](ADR-M005-propagation-matrix.md#decision)` b\n```md\n[y](README.md)\n```\nreal [z](README.md)\n';
  const prose = withoutCode(text);
  assert.doesNotMatch(prose, /ADR-M005|\[y\]/);
  assert.match(prose, /real \[z\]\(README\.md\)/);
});

test('links inside inline code are not rewritten, the links beside them are', () => {
  // The example sentence from docs/decisions/README.md, which contains an #anchor link in a code span.
  const readme = 'Do not link with an `#anchor`, as in `[x](ADR-M005-propagation-matrix.md#decision)`: see [M005](ADR-M005-propagation-matrix.md).';
  const { body } = prepareDecision('README.md', `# T\n\n${readme}\n`, '/vulnfeed');
  assert.ok(body.includes('`[x](ADR-M005-propagation-matrix.md#decision)`'), body);
  assert.ok(body.includes('[M005](/vulnfeed/decisions/adr-m005-propagation-matrix/)'), body);
  const double = '# T\n\n``[a](README.md)`` then [b](README.md) and `[c](README.md)`\n';
  assert.equal(prepareDecision('README.md', double, '/vulnfeed').body, '``[a](README.md)`` then [b](/vulnfeed/decisions/) and `[c](README.md)`\n');
});

test('links inside a code fence are not rewritten', () => {
  const text = '# T\n\n```md\n[M001](ADR-M001-monorepo.md)\n```\n';
  assert.match(prepareDecision('README.md', text, '/vulnfeed').body, /\]\(ADR-M001-monorepo\.md\)/);
});

test('every real source file prepares: a title, no relative .md link left', async () => {
  const names = (await readdir(DECISIONS)).filter((n) => n.endsWith('.md'));
  assert.ok(names.includes('README.md') && names.filter((n) => n.startsWith('ADR-M')).length >= 5);
  for (const name of names) {
    const { data, body } = prepareDecision(name, await readFile(join(DECISIONS, name), 'utf8'), '/vulnfeed');
    assert.ok(data.title && !/[`*]/.test(data.title), `${name}: ${data.title}`);
    assert.doesNotMatch(withoutCode(body), /\]\((?:ADR-M|README)[^)]*\.md/, `${name} keeps a sibling .md link`);
  }
});
