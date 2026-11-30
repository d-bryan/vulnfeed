// Typed error access in the typescript-angular SDK (capability sdk-generation).
import '@angular/compiler';
import { createServer, type Server } from 'node:http';
import type { AddressInfo } from 'node:net';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { TestBed } from '@angular/core/testing';
import { BrowserTestingModule, platformBrowserTesting } from '@angular/platform-browser/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { HttpErrorResponse, provideHttpClient, withFetch } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
import { BASE_PATH, CveService } from '@d-bryan/vulnfeed-sdk-angular';
import { toProblem } from '@d-bryan/vulnfeed-sdk-angular/problem';

TestBed.initTestEnvironment(BrowserTestingModule, platformBrowserTesting(), { teardown: { destroyAfterEach: false } });

const answers: Record<string, [number, string, string]> = {
  '/v1/cves/CVE-2024-0404': [404, 'application/problem+json', '{"title":"Not Found","status":404,"detail":"no enabled CVE feed has CVE-2024-0404"}'],
  '/v1/cves/CVE-2024-0418': [418, 'application/problem+json', '{"title":"I\'m a teapot","status":418,"detail":"undeclared"}'],
};

let server: Server;
let basePath: string;

beforeAll(async () => {
  server = createServer((req, res) => {
    const [status, type, body] = answers[req.url ?? ''] ?? [502, 'text/plain', 'bad gateway'];
    res.writeHead(status, { 'Content-Type': type });
    res.end(body);
  });
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  basePath = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
  // Configured once: resetting TestBed between tests runs DOM teardown, and Node has no document.
  TestBed.configureTestingModule({
    providers: [
      provideZonelessChangeDetection(),
      provideHttpClient(withFetch()),
      { provide: BASE_PATH, useValue: basePath },
    ],
  });
});

afterAll(() => new Promise<void>((resolve) => server.close(() => resolve())));

async function failure(cveId: string): Promise<HttpErrorResponse> {
  try {
    await firstValueFrom(TestBed.inject(CveService).getCve(cveId));
  } catch (e) {
    return e as HttpErrorResponse;
  }
  throw new Error(`getCve(${cveId}) succeeded`);
}

describe('toProblem', () => {
  // op: getCve
  // sdk-generation: Declared not found
  it('Declared not found', async () => {
    const p = toProblem(await failure('CVE-2024-0404'));
    expect(p.status).toBe(404);
    expect(p.error?.title).toBe('Not Found');
    expect(p.error?.detail).toBe('no enabled CVE feed has CVE-2024-0404');
  });

  // op: getCve
  // sdk-generation: Undeclared status
  it('Undeclared status', async () => {
    const p = toProblem(await failure('CVE-2024-0418'));
    expect(p.status).toBe(418);
    expect(p.error?.title).toBe("I'm a teapot");
  });

  // op: getCve
  // sdk-generation: Body that is not a problem
  it('Body that is not a problem', async () => {
    const p = toProblem(await failure('CVE-2024-0502'));
    expect(p.status).toBe(502);
    expect(p.error).toBeUndefined();
  });
});
