import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { buildApi, compareOperations, typeOf } from '../lib/openapi.mjs';

const fixture = await readFile(fileURLToPath(new URL('./fixtures/openapi-mini.yaml', import.meta.url)), 'utf8');
const fixtureNoList = await readFile(fileURLToPath(new URL('./fixtures/openapi-mini-no-list.yaml', import.meta.url)), 'utf8');
const api = buildApi(fixture);

test('groups operations by tag, sorted', () => {
  assert.deepEqual(api.tags, [
    { name: 'alpha', operations: ['getThing', 'listThings'] },
    { name: 'beta', operations: ['makeThing'] },
  ]);
  assert.deepEqual(api.info, { title: 'Mini API', version: '1.2.3' });
});

test('reads parameters with type, required and example', () => {
  assert.deepEqual(api.operations.getThing.parameters, [
    { name: 'id', in: 'path', required: true, description: "The thing's ID.", type: 'string', ref: null, example: 't1' },
    { name: 'limit', in: 'query', required: false, description: 'At most this many tags.', type: 'integer<int64>', ref: null, example: null },
  ]);
  const { id, tag, method, path, summary } = api.operations.getThing;
  assert.deepEqual({ id, tag, method, path, summary }, { id: 'getThing', tag: 'alpha', method: 'GET', path: '/v1/things/{id}', summary: 'Get a thing' });
});

test('resolves $ref to names in bodies and responses', () => {
  assert.deepEqual(api.operations.makeThing.requestBody, { type: 'NewThing', ref: 'NewThing', required: true });
  assert.equal(api.operations.getThing.requestBody, null);
  const problem = api.operations.getThing.responses.find((r) => r.status === '404');
  assert.equal(problem.contentType, 'application/problem+json');
  assert.equal(problem.ref, 'ErrorModel');
  assert.deepEqual(
    api.operations.getThing.responses.map((r) => r.status),
    ['200', '404'],
  );
  assert.deepEqual(api.operations.listThings.responses[0], {
    status: '200',
    description: 'OK',
    contentType: 'application/json',
    type: 'Thing[]',
    ref: 'Thing',
  });
});

test('renders 3.1 nullable arrays of refs', () => {
  const props = Object.fromEntries(api.schemas.Thing.properties.map((p) => [p.name, p]));
  assert.deepEqual(
    { type: props.tags.type, ref: props.tags.ref, nullable: props.tags.nullable },
    { type: 'Tag[]', ref: 'Tag', nullable: true },
  );
  assert.equal(props.seen.type, 'string<date-time>');
  assert.equal(props.seen.nullable, false);
  assert.equal(props.id.required, true);
  assert.equal(props.id.description, "The thing's ID.");
  assert.equal(props.tags.required, false);
  assert.equal(props.extra.type, 'map<string, integer>');
  assert.deepEqual(Object.keys(api.schemas), ['ErrorModel', 'NewThing', 'Tag', 'Thing']);
});

test('typeOf handles refs, nullable types, arrays, formats and maps', () => {
  assert.deepEqual(typeOf({ $ref: '#/components/schemas/Tag' }), { type: 'Tag', ref: 'Tag', nullable: false });
  assert.deepEqual(typeOf({ type: ['string', 'null'] }), { type: 'string', nullable: true, ref: null });
  assert.deepEqual(typeOf({ type: ['null', 'integer'], format: 'int64' }), { type: 'integer<int64>', nullable: true, ref: null });
  assert.deepEqual(typeOf({ type: 'array', items: { type: 'string' } }), { type: 'string[]', ref: null, nullable: false });
  assert.deepEqual(typeOf({ additionalProperties: { $ref: '#/components/schemas/Tag' } }), { type: 'map<string, Tag>', ref: 'Tag', nullable: false });
  assert.deepEqual(typeOf({ type: 'object', additionalProperties: true, properties: { a: { type: 'string' } } }), { type: 'object', ref: null, nullable: false });
});

test('typeOf calls an untyped schema any and refuses composition keywords', () => {
  assert.deepEqual(typeOf({ description: 'x' }), { type: 'any', ref: null, nullable: false });
  assert.deepEqual(typeOf({ properties: { a: { type: 'string' } } }), { type: 'object', ref: null, nullable: false });
  assert.deepEqual(typeOf({ additionalProperties: true }), { type: 'object', ref: null, nullable: false });
  for (const keyword of ['allOf', 'oneOf', 'anyOf']) {
    assert.throws(() => typeOf({ [keyword]: [{ type: 'string' }] }), new RegExp(`unsupported schema keyword ${keyword}`));
  }
});

test('an operation without an operationId is refused', () => {
  const missing = fixture.replace('      operationId: listThings\n', '');
  assert.notEqual(missing, fixture);
  const expected = /operation GET \/v1\/things has no operationId/;
  assert.throws(() => buildApi(missing), expected);
  assert.throws(() => compareOperations(missing, fixture), expected);
  assert.throws(() => compareOperations(fixture, missing), expected);
});

test('compareOperations names both sides', () => {
  const without = fixtureNoList;
  assert.deepEqual(compareOperations(fixture, without), { serverOnly: ['listThings'], sdkOnly: [] });
  assert.deepEqual(compareOperations(without, fixture), { serverOnly: [], sdkOnly: ['listThings'] });
  assert.deepEqual(compareOperations(fixture, fixture), { serverOnly: [], sdkOnly: [] });
});

test('api.json from the real spec has 16 operations in 5 tags', async () => {
  const real = JSON.parse(await readFile(fileURLToPath(new URL('../../src/data/api.json', import.meta.url)), 'utf8'));
  assert.equal(Object.keys(real.operations).length, 16);
  assert.deepEqual(real.tags.map((t) => t.name), ['cpe', 'cve', 'meta', 'msrc', 'oval']);
  assert.deepEqual(Object.fromEntries(real.tags.map((t) => [t.name, t.operations])), {
    cpe: ['listCpeVendorProducts', 'listCpes', 'searchCpes'],
    cve: ['getCve', 'getCvesBatch', 'listCveAdvisories', 'listCveIds', 'listCvesByCpe'],
    meta: ['health', 'listSources', 'ready'],
    msrc: ['getKbSupersedence', 'getMsrcVulnerability'],
    oval: ['listOvalAdvisories', 'listOvalByCve', 'listOvalByPackage'],
  });
  assert.equal(Object.keys(real.schemas).length, 65);
  assert.equal(real.schemas.ErrorDetail.properties.find((p) => p.name === 'value').type, 'any');
});
