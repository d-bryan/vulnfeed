import test from 'node:test';
import assert from 'node:assert/strict';
import { destPathFor, slugFor, siteHref } from '../lib/routes.mjs';

test('destPathFor', () => {
  assert.equal(destPathFor('server/adr', 'ADR-001-embed-upstream-libraries.md'), 'server/adr/adr-001-embed-upstream-libraries.md');
  assert.equal(destPathFor('server/architecture', 'README.md'), 'server/architecture/index.md');
  assert.equal(destPathFor('server/diagrams', 'container.mmd'), 'server/diagrams/container.md');
});

test('slugFor', () => {
  assert.equal(slugFor('reference', 'server/adr/adr-001-x.md'), 'reference/server/adr/adr-001-x');
  assert.equal(slugFor('reference', 'server/architecture/index.md'), 'reference/server/architecture');
});

test('siteHref', () => {
  assert.equal(siteHref('/vulnfeed-docs', 'reference/sdk/adr/0015-x'), '/vulnfeed-docs/reference/sdk/adr/0015-x/');
  assert.equal(siteHref('/vulnfeed-docs', 'reference/sdk/adr/0015-x', '#context'), '/vulnfeed-docs/reference/sdk/adr/0015-x/#context');
  assert.equal(siteHref('/vulnfeed-docs', ''), '/vulnfeed-docs/');
  assert.equal(siteHref('/vulnfeed-docs/', 'a/b/'), '/vulnfeed-docs/a/b/');
});
