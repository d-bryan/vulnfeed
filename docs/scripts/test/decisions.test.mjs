import test from 'node:test';
import assert from 'node:assert/strict';
import { readdir, readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { prepareDecision, slugForDecision } from '../../src/lib/decisions.mjs';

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
    'see [the matrix](ADR-M005-propagation-matrix.md#decision) and [up](README.md)',
    'and [elsewhere](../other.md) and [web](https://example.com/ADR-M001-monorepo.md)',
  ].join('\n');
  const { body } = prepareDecision('README.md', text, '/vulnfeed');
  assert.match(body, /\[M001\]\(\/vulnfeed\/decisions\/adr-m001-monorepo\/\)/);
  assert.match(body, /\(\/vulnfeed\/decisions\/adr-m005-propagation-matrix\/#decision\)/);
  assert.match(body, /\[up\]\(\/vulnfeed\/decisions\/\)/);
  assert.match(body, /\(\.\.\/other\.md\)/, 'a link out of the folder stays as written');
  assert.match(body, /\(https:\/\/example\.com\/ADR-M001-monorepo\.md\)/, 'an external link stays as written');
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
    assert.ok(data.title, name);
    assert.doesNotMatch(body, /\]\((?:ADR-M|README)[^)]*\.md/, `${name} keeps a sibling .md link`);
  }
});
