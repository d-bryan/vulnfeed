// Contract tests of the typescript-angular SDK against the Prism mock of the
// pinned 3.1 spec (capability contract-testing; add-contract-testing design D4
// to D6). Run with make test-contract LANG=typescript-angular.
import '@angular/compiler';
import { readFileSync } from 'node:fs';
import { createServer, type Server } from 'node:http';
import type { AddressInfo } from 'node:net';
import { fileURLToPath } from 'node:url';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { TestBed } from '@angular/core/testing';
import { BrowserTestingModule, platformBrowserTesting } from '@angular/platform-browser/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import {
  HttpContext,
  HttpContextToken,
  HttpErrorResponse,
  type HttpInterceptorFn,
  provideHttpClient,
  withFetch,
  withInterceptors,
} from '@angular/common/http';
import { firstValueFrom, type Observable } from 'rxjs';
import { BASE_PATH, CpeService, CveService, MetaService, MsrcService, OvalService } from '@d-bryan/vulnfeed-sdk-angular';
import { toProblem } from '@d-bryan/vulnfeed-sdk-angular/problem';

TestBed.initTestEnvironment(BrowserTestingModule, platformBrowserTesting(), { teardown: { destroyAfterEach: false } });

const mockUrl = process.env.VULNFEED_MOCK_URL ?? 'http://127.0.0.1:4010';
const addedFields = fileURLToPath(new URL('../../../test/contract/added-fields/', import.meta.url));

// The SDK has no per-call header option; a request carrying PREFER in its
// HttpContext gets that Prefer header from this interceptor.
const PREFER = new HttpContextToken<string | null>(() => null);
const preferInterceptor: HttpInterceptorFn = (req, next) => {
  const prefer = req.context.get(PREFER);
  return next(prefer ? req.clone({ setHeaders: { Prefer: prefer } }) : req);
};
const prefer = (value: string) => ({ context: new HttpContext().set(PREFER, value) });

// Requests go to the mock, or to the stub base path while one is set.
let stubBase: string | null = null;
const stubInterceptor: HttpInterceptorFn = (req, next) =>
  next(stubBase ? req.clone({ url: req.url.replace(mockUrl, stubBase) }) : req);

beforeAll(() => {
  TestBed.configureTestingModule({
    providers: [
      provideZonelessChangeDetection(),
      provideHttpClient(withFetch(), withInterceptors([preferInterceptor, stubInterceptor])),
      { provide: BASE_PATH, useValue: mockUrl },
    ],
  });
});

const cpe = () => TestBed.inject(CpeService);
const cve = () => TestBed.inject(CveService);
const meta = () => TestBed.inject(MetaService);
const msrc = () => TestBed.inject(MsrcService);
const oval = () => TestBed.inject(OvalService);

// ok fails naming the operation unless the call succeeded with an object that
// carries the documented type's first required property. Angular models are
// interfaces, so the body is checked by shape (tests/README.md).
async function ok<T>(op: string, call: Observable<T>, required: string): Promise<T> {
  let value: T;
  try {
    value = await firstValueFrom(call);
  } catch (e) {
    throw new Error(`${op}: ${e instanceof HttpErrorResponse ? `${e.status} ${JSON.stringify(e.error)}` : String(e)}`);
  }
  expect(value, `${op}: no body`).toBeTypeOf('object');
  expect(Object.keys(value as object), `${op}: body lacks ${required}`).toContain(required);
  return value;
}

describe('contract', () => {
  // op: health
  it('health', () => ok('health', meta().health(), 'status'));

  // op: ready
  it('ready', () => ok('ready', meta().ready(), 'status'));

  // op: listSources
  it('listSources', () => ok('listSources', meta().listSources(), 'items'));

  // op: searchCpes
  // A seeded dynamic body (tests/README.md, "searchCpes uses a dynamic mock body").
  it('searchCpes', () =>
    ok('searchCpes', cpe().searchCpes('Go Programming Language', 5, 'body', false, prefer('dynamic=true')), 'matches'));

  // op: listCpeVendorProducts
  it('listCpeVendorProducts', () => ok('listCpeVendorProducts', cpe().listCpeVendorProducts(5), 'items'));

  // op: listCpes
  it('listCpes', () => ok('listCpes', cpe().listCpes('golang', 'go', 5), 'items'));

  // op: listCveAdvisories
  it('listCveAdvisories', () => ok('listCveAdvisories', cve().listCveAdvisories('cisco', 5), 'items'));

  // op: getCvesBatch
  it('getCvesBatch', () =>
    ok('getCvesBatch', cve().getCvesBatch({ cveIds: ['CVE-2024-3400', 'CVE-2024-3094'] }), 'cves'));

  // op: listCvesByCpe
  it('listCvesByCpe', () => ok('listCvesByCpe', cve().listCvesByCpe('cpe:/a:paloaltonetworks:pan-os', 5), 'items'));

  // op: listCveIds
  // One call; the static nextCursor is a placeholder and is never followed.
  it('listCveIds', () => ok('listCveIds', cve().listCveIds(undefined, 5), 'items'));

  // op: getCve
  it('getCve', () => ok('getCve', cve().getCve('CVE-2024-3400'), 'cveId'));

  // op: getKbSupersedence
  it('getKbSupersedence', () => ok('getKbSupersedence', msrc().getKbSupersedence('4503327'), 'kbId'));

  // op: getMsrcVulnerability
  it('getMsrcVulnerability', () => ok('getMsrcVulnerability', msrc().getMsrcVulnerability('CVE-2024-38063'), 'cveId'));

  // op: listOvalAdvisories
  it('listOvalAdvisories', () => ok('listOvalAdvisories', oval().listOvalAdvisories('debian', '12', 5), 'items'));

  // op: listOvalByCve
  it('listOvalByCve', () =>
    ok('listOvalByCve', oval().listOvalByCve('debian', '12', 'CVE-2024-6387', 'x86_64'), 'definitions'));

  // op: listOvalByPackage
  it('listOvalByPackage', () =>
    ok('listOvalByPackage', oval().listOvalByPackage('debian', '12', 'openssl', 'x86_64', 5), 'items'));

  // op: getCve
  // scenario of contract-testing: Documented not found response
  it('getCve documented not found', async () => {
    // The SDK accepts application/json by default; the mock serves the
    // documented 404 as application/problem+json only when the request accepts that.
    const options = { ...prefer('code=404'), httpHeaderAccept: 'application/problem+json' as const };
    let failure: unknown;
    try {
      await firstValueFrom(cve().getCve('CVE-2024-3400', 'body', false, options));
    } catch (e) {
      failure = e;
    }
    expect(failure, 'getCve with Prefer: code=404 succeeded').toBeInstanceOf(HttpErrorResponse);
    const p = toProblem(failure as HttpErrorResponse);
    expect(p.status).toBe(404);
    expect(p.error?.title).toBeTruthy();
  });
});

// Serves one recorded body from test/contract/added-fields (design D6).
const stubs: Server[] = [];
async function stub(name: string): Promise<void> {
  const body = readFileSync(addedFields + name);
  const server = createServer((_req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(body);
  });
  stubs.push(server);
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  stubBase = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
}
afterAll(() => {
  stubBase = null;
  return Promise.all(stubs.map((s) => new Promise<void>((resolve) => s.close(() => resolve()))));
});

describe('added fields', () => {
  // op: listCveIds
  // scenario of contract-testing: Added page-level field is ignored
  it('Added page-level field is ignored', async () => {
    await stub('list-cve-ids.json');
    const page = await ok('listCveIds', cve().listCveIds(), 'items');
    expect(page.items).toEqual(['CVE-2024-3094', 'CVE-2024-3400']);
    expect(page.nextCursor).toBe('Q1ZFLTIwMjQtMzQwMA');
  });

  // op: getCve
  // scenario of contract-testing: Added item-level field is ignored
  it('Added item-level field is ignored', async () => {
    await stub('get-cve.json');
    const record = await ok('getCve', cve().getCve('CVE-2024-3400'), 'cveId');
    expect(record.cveId).toBe('CVE-2024-3400');
    expect(record.nvd).toHaveLength(1);
    expect(record.nvd?.[0]?.cveId).toBe('CVE-2024-3400');
  });
});
