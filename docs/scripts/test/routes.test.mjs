import test from 'node:test';
import assert from 'node:assert/strict';
import { destPathFor, slugFor, relativeHref } from '../lib/routes.mjs';

test('destPathFor', () => {
  assert.equal(destPathFor('server/adr', 'ADR-001-embed-upstream-libraries.md'), 'server/adr/adr-001-embed-upstream-libraries.md');
  assert.equal(destPathFor('server/architecture', 'README.md'), 'server/architecture/index.md');
  assert.equal(destPathFor('server/diagrams', 'container.mmd'), 'server/diagrams/container.md');
});

test('slugFor', () => {
  assert.equal(slugFor('reference', 'server/adr/adr-001-x.md'), 'reference/server/adr/adr-001-x');
  assert.equal(slugFor('reference', 'server/architecture/index.md'), 'reference/server/architecture');
});

test('relativeHref', () => {
  assert.equal(relativeHref('reference/server/adr/adr-001-x', 'reference/server/adr/adr-004-y'), '../adr-004-y/');
  assert.equal(relativeHref('reference/server/adr/adr-001-x', 'reference/server/architecture', '#context'), '../../architecture/#context');
  assert.equal(relativeHref('a/b', 'a/b'), './');
});
