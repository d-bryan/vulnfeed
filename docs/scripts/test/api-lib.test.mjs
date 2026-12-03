import test from 'node:test';
import assert from 'node:assert/strict';
import { anchorFor, operation, operationsFor, routeHref, schemaHref, sdkHref } from '../../src/lib/api.mjs';

test('operationsFor lists a tag’s operations in api.tags order', () => {
  assert.deepEqual(operationsFor('meta').map((o) => o.id), ['health', 'listSources', 'ready']);
});

test('anchorFor lowercases the operation id', () => {
  assert.equal(anchorFor('getCve'), 'getcve');
});

test('routeHref, sdkHref and schemaHref build site-absolute URLs', () => {
  assert.equal(routeHref('/vulnfeed-docs', 'getCve'), '/vulnfeed-docs/server/routes/cve/#getcve');
  assert.equal(sdkHref('/vulnfeed-docs/', 'listOvalByCve'), '/vulnfeed-docs/sdk/operations/oval/#listovalbycve');
  assert.equal(schemaHref('/vulnfeed-docs', 'CveDetail'), '/vulnfeed-docs/server/schemas/#schema-cvedetail');
});

test('operation throws for an unknown id', () => {
  assert.throws(() => operation('nope'), /unknown operation nope/);
  assert.equal(operation('getCve').tag, 'cve');
});
