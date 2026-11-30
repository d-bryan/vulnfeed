// Contract tests of the typescript-fetch SDK against the Prism mock of the pinned
// 3.1 spec (capability contract-testing; add-contract-testing design D4 to D6).
// Run with make test-contract LANG=typescript-fetch.
import { readFileSync } from 'node:fs';
import { createServer, type Server } from 'node:http';
import type { AddressInfo } from 'node:net';
import { fileURLToPath } from 'node:url';
import { afterAll, describe, expect, it } from 'vitest';
import {
  Configuration,
  CpeApi,
  CveApi,
  MetaApi,
  MsrcApi,
  OvalApi,
  instanceOfCpeSearchResult,
  instanceOfCveBatch,
  instanceOfCveDetail,
  instanceOfHealthStatus,
  instanceOfKbSupersedence,
  instanceOfMsrcVulnerability,
  instanceOfOvalDefinitions,
  instanceOfPageAdvisoryCves,
  instanceOfPageCpeEntry,
  instanceOfPageCpeVendorProduct,
  instanceOfPageCveDetail,
  instanceOfPageOvalAdvisoryCves,
  instanceOfPageOvalDefinition,
  instanceOfPageString,
  instanceOfReadyStatus,
  instanceOfSourceList,
} from '@d-bryan/vulnfeed-sdk-fetch';
import { toProblem } from '@d-bryan/vulnfeed-sdk-fetch/dist/problem.js';

const mockUrl = process.env.VULNFEED_MOCK_URL ?? 'http://127.0.0.1:4010';
const addedFields = fileURLToPath(new URL('../../../test/contract/added-fields/', import.meta.url));

const config = (basePath: string) => new Configuration({ basePath });
const cpe = new CpeApi(config(mockUrl));
const cve = new CveApi(config(mockUrl));
const meta = new MetaApi(config(mockUrl));
const msrc = new MsrcApi(config(mockUrl));
const oval = new OvalApi(config(mockUrl));

// ok fails naming the operation unless the call returned the documented type.
async function ok<T extends object>(op: string, call: Promise<T>, documented: (v: object) => boolean): Promise<T> {
  let value: T;
  try {
    value = await call;
  } catch (e) {
    throw new Error(`${op}: ${String(e)}`);
  }
  expect(documented(value), `${op}: response is not the documented type`).toBe(true);
  return value;
}

describe('contract', () => {
  // op: health
  it('health', () => ok('health', meta.health(), instanceOfHealthStatus));

  // op: ready
  it('ready', () => ok('ready', meta.ready(), instanceOfReadyStatus));

  // op: listSources
  it('listSources', () => ok('listSources', meta.listSources(), instanceOfSourceList));

  // op: searchCpes
  // A seeded dynamic body (tests/README.md, "searchCpes uses a dynamic mock body").
  it('searchCpes', () =>
    ok(
      'searchCpes',
      cpe.searchCpes({ title: 'Go Programming Language', limit: 5 }, { headers: { Prefer: 'dynamic=true' } }),
      instanceOfCpeSearchResult,
    ));

  // op: listCpeVendorProducts
  it('listCpeVendorProducts', () =>
    ok('listCpeVendorProducts', cpe.listCpeVendorProducts({ limit: 5 }), instanceOfPageCpeVendorProduct));

  // op: listCpes
  it('listCpes', () => ok('listCpes', cpe.listCpes({ vendor: 'golang', product: 'go', limit: 5 }), instanceOfPageCpeEntry));

  // op: listCveAdvisories
  it('listCveAdvisories', () =>
    ok('listCveAdvisories', cve.listCveAdvisories({ feed: 'cisco', limit: 5 }), instanceOfPageAdvisoryCves));

  // op: getCvesBatch
  it('getCvesBatch', () =>
    ok(
      'getCvesBatch',
      cve.getCvesBatch({ cveBatchRequest: { cveIds: ['CVE-2024-3400', 'CVE-2024-3094'] } }),
      instanceOfCveBatch,
    ));

  // op: listCvesByCpe
  it('listCvesByCpe', () =>
    ok('listCvesByCpe', cve.listCvesByCpe({ cpe: 'cpe:/a:paloaltonetworks:pan-os', limit: 5 }), instanceOfPageCveDetail));

  // op: listCveIds
  // One call; the static nextCursor is a placeholder and is never followed.
  it('listCveIds', () => ok('listCveIds', cve.listCveIds({ limit: 5 }), instanceOfPageString));

  // op: getCve
  it('getCve', () => ok('getCve', cve.getCve({ cveId: 'CVE-2024-3400' }), instanceOfCveDetail));

  // op: getKbSupersedence
  it('getKbSupersedence', () =>
    ok('getKbSupersedence', msrc.getKbSupersedence({ kbId: '4503327' }), instanceOfKbSupersedence));

  // op: getMsrcVulnerability
  it('getMsrcVulnerability', () =>
    ok('getMsrcVulnerability', msrc.getMsrcVulnerability({ cveId: 'CVE-2024-38063' }), instanceOfMsrcVulnerability));

  // op: listOvalAdvisories
  it('listOvalAdvisories', () =>
    ok('listOvalAdvisories', oval.listOvalAdvisories({ family: 'debian', release: '12', limit: 5 }), instanceOfPageOvalAdvisoryCves));

  // op: listOvalByCve
  it('listOvalByCve', () =>
    ok(
      'listOvalByCve',
      oval.listOvalByCve({ family: 'debian', release: '12', cveId: 'CVE-2024-6387', arch: 'x86_64' }),
      instanceOfOvalDefinitions,
    ));

  // op: listOvalByPackage
  it('listOvalByPackage', () =>
    ok(
      'listOvalByPackage',
      oval.listOvalByPackage({ family: 'debian', release: '12', name: 'openssl', arch: 'x86_64', limit: 5 }),
      instanceOfPageOvalDefinition,
    ));

  // op: getCve
  // scenario of contract-testing: Documented not found response
  it('getCve documented not found', async () => {
    let failure: unknown;
    try {
      await cve.getCve({ cveId: 'CVE-2024-3400' }, { headers: { Prefer: 'code=404' } });
    } catch (e) {
      failure = e;
    }
    expect(failure, 'getCve with Prefer: code=404 succeeded').toBeDefined();
    const p = await toProblem(failure);
    expect(p.status).toBe(404);
    expect(p.error?.title).toBeTruthy();
  });
});

// Serves one recorded body from test/contract/added-fields (design D6).
const stubs: Server[] = [];
async function stub(name: string): Promise<CveApi> {
  const body = readFileSync(addedFields + name);
  const server = createServer((_req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(body);
  });
  stubs.push(server);
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  return new CveApi(config(`http://127.0.0.1:${(server.address() as AddressInfo).port}`));
}
afterAll(() => Promise.all(stubs.map((s) => new Promise<void>((resolve) => s.close(() => resolve())))));

describe('added fields', () => {
  // op: listCveIds
  // scenario of contract-testing: Added page-level field is ignored
  it('Added page-level field is ignored', async () => {
    const page = await ok('listCveIds', (await stub('list-cve-ids.json')).listCveIds(), instanceOfPageString);
    expect(page.items).toEqual(['CVE-2024-3094', 'CVE-2024-3400']);
    expect(page.nextCursor).toBe('Q1ZFLTIwMjQtMzQwMA');
  });

  // op: getCve
  // scenario of contract-testing: Added item-level field is ignored
  it('Added item-level field is ignored', async () => {
    const record = await ok('getCve', (await stub('get-cve.json')).getCve({ cveId: 'CVE-2024-3400' }), instanceOfCveDetail);
    expect(record.cveId).toBe('CVE-2024-3400');
    expect(record.nvd).toHaveLength(1);
    expect(record.nvd?.[0]?.cveId).toBe('CVE-2024-3400');
  });
});
