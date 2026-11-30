// Integration tests of the typescript-fetch SDK against the local fixture stack:
// every scenario of capability sdk-scenarios, and the kb-superseded example
// (capability integration-testing; add-integration-testing design D6, D7).
// Identifiers and values come only from test/fixtures/expected.yaml.
// Run with make test-integration LANG=typescript-fetch.
import { execFileSync, spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { parse } from 'yaml';
import { Configuration, CpeApi, CveApi, MetaApi, MsrcApi, OvalApi, type SourceStatus } from '@d-bryan/vulnfeed-sdk-fetch';
import { toProblem } from '@d-bryan/vulnfeed-sdk-fetch/dist/problem.js';

const repo = fileURLToPath(new URL('../../../', import.meta.url));
const want = parse(readFileSync(repo + 'test/fixtures/expected.yaml', 'utf8'));
const fullUrl = process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const partialUrl = process.env.VULNFEED_PARTIAL_URL || 'http://127.0.0.1:8081';
const full = new Configuration({ basePath: fullUrl });
const partial = new Configuration({ basePath: partialUrl });

// problem fails unless the call rejects with the status and a typed ErrorModel.
async function problem(status: number, call: () => Promise<unknown>) {
  let failure: unknown;
  try {
    await call();
  } catch (e) {
    failure = e;
  }
  expect(failure, 'the call succeeded').toBeDefined();
  const p = await toProblem(failure);
  expect(p.status).toBe(status);
  expect(p.error, 'no ErrorModel').toBeDefined();
  return p.error!;
}

const label = (s: SourceStatus) => [s.source, s.feed, s.release].filter((p) => p).join('/');

async function statuses(config: Configuration) {
  const list = await new MetaApi(config).listSources();
  return Object.fromEntries((list.items ?? []).map((s) => [label(s), s.status]));
}

// pages follows nextCursor until it is absent, collecting every item.
async function pages<T>(fetch: (cursor?: string) => Promise<{ items?: T[] | null; nextCursor?: string }>) {
  const items: T[] = [];
  let cursor: string | undefined;
  for (let i = 0; i < 1000; i++) {
    const page = await fetch(cursor);
    items.push(...(page.items ?? []));
    cursor = page.nextCursor;
    if (!cursor) return items;
  }
  throw new Error('more than 1000 pages');
}

const sorted = (l: string[]) => [...l].sort();

describe('sdk-scenarios', () => {
  // scenario: Every configured source is listed
  it('Every configured source is listed', async () => {
    const got = await statuses(full);
    for (const item of want.sources.enabled) expect(got[item], item).toBe('ok');
    for (const item of want.sources.disabled) expect(got[item], item).toBe('disabled');
  });

  // scenario: Known CVE has records from its feeds
  it('Known CVE has records from its feeds', async () => {
    const cve = (await new CveApi(full).getCve({ cveId: want.cve.known })) as unknown as Record<string, unknown[] | null>;
    for (const feed of want.cve.feeds) expect(cve[feed]?.length, `feed ${feed}`).toBeGreaterThan(0);
    for (const item of want.sources.disabled as string[]) {
      if (item.startsWith('cve/')) expect(cve[item.slice(4)] ?? [], item).toHaveLength(0);
    }
  });

  // scenario: Unknown CVE ID is not found
  it('Unknown CVE ID is not found', () => problem(404, () => new CveApi(full).getCve({ cveId: want.cve.unknown })));

  // scenario: Malformed CVE ID is rejected
  it('Malformed CVE ID is rejected', async () => {
    const model = await problem(422, () => new CveApi(full).getCve({ cveId: 'CVE-12' }));
    expect(model.errors?.length).toBeGreaterThan(0);
  });

  // scenario: Batch leaves out unknown IDs
  it('Batch leaves out unknown IDs', async () => {
    const batch = await new CveApi(full).getCvesBatch({ cveBatchRequest: { cveIds: [want.cve.known, want.cve.unknown] } });
    expect((batch.cves ?? []).map((c) => c.cveId)).toEqual([want.cve.known]);
  });

  // scenario: Batch over the limit
  it('Batch over the limit', () => {
    const cveIds = Array.from({ length: 51 }, (_, i) => `CVE-2000-${1000 + i}`);
    return problem(422, () => new CveApi(full).getCvesBatch({ cveBatchRequest: { cveIds } }));
  });

  // scenario: Paging with a small limit
  it('Paging with a small limit', async () => {
    const api = new CveApi(full);
    const got = await pages<string>(async (cursor) => {
      const page = await api.listCveIds({ cpe: want.cpe.known, limit: 2, cursor });
      expect((page.items ?? []).length).toBeLessThanOrEqual(2);
      return page;
    });
    expect(sorted(got)).toEqual(sorted(want.cpe.cveIds));
  });

  // scenario: Title search finds the known CPE
  it('Title search finds the known CPE', async () => {
    const result = await new CpeApi(full).searchCpes({ title: want.cpe.title });
    expect(result.matches?.[0]?.uri).toBe(want.cpe.firstMatch);
  });

  // scenario: Known CPE lists its CVEs
  it('Known CPE lists its CVEs', async () => {
    const api = new CveApi(full);
    const got = await pages((cursor) => api.listCvesByCpe({ cpe: want.cpe.known, cursor }));
    expect(sorted(got.map((c) => c.cveId))).toEqual(sorted(want.cpe.cveIds));
  });

  const definitions = (config: Configuration, release: string) =>
    pages((cursor) =>
      new OvalApi(config).listOvalByPackage({ family: want.oval.family, release, name: want.oval.package, cursor }),
    );

  // scenario: Known package lists its definitions
  it('Known package lists its definitions', async () => {
    const got = await definitions(full, want.oval.release);
    expect(sorted(got.map((d) => d.definitionId))).toEqual(sorted(want.oval.definitionIds));
  });

  // scenario: Unconfigured release is not found
  it('Unconfigured release is not found', () => problem(404, () => definitions(full, want.oval.unconfiguredRelease)));

  // scenario: Superseding KBs in ascending order
  it('Superseding KBs in ascending order', async () => {
    const s = await new MsrcApi(full).getKbSupersedence({ kbId: want.kb.known });
    expect(s.supersededBy.kbIds).toEqual(want.kb.supersededBy);
  });

  // scenario: KB prefix is rejected
  it('KB prefix is rejected', () => problem(422, () => new MsrcApi(full).getKbSupersedence({ kbId: 'KB' + want.kb.known })));

  // scenario: Current KB has no supersedence
  it('Current KB has no supersedence', () => problem(404, () => new MsrcApi(full).getKbSupersedence({ kbId: want.kb.current })));

  // scenario: Known CVE lists fixing KBs
  it('Known CVE lists fixing KBs', async () => {
    const v = await new MsrcApi(full).getMsrcVulnerability({ cveId: want.msrc.cve });
    const product = (v.products ?? []).find((p) => p.name === want.msrc.product);
    expect(product, `no product ${want.msrc.product}`).toBeDefined();
    expect((product!.kbs ?? []).some((kb) => kb.article === want.msrc.article)).toBe(true);
  });

  // scenario: Raw response exposes status and content type
  it('Raw response exposes status and content type', async () => {
    const raw = await new MetaApi(full).listSourcesRaw();
    expect(raw.raw.status).toBe(200);
    expect((raw.raw.headers.get('content-type') ?? '').split(';')[0].trim()).toBe('application/json');
  });

  // scenario: Partial server reports OVAL never loaded
  it('Partial server reports OVAL never loaded', async () => {
    const got = await statuses(partial);
    expect(got[['oval', want.oval.family, want.oval.release].join('/')]).toBe('never-loaded');
  });

  // scenario: OVAL query before load is empty
  it('OVAL query before load is empty', async () => {
    const page = await new OvalApi(partial).listOvalByPackage({ family: want.oval.family, release: want.oval.release, name: want.oval.package });
    expect(page.items ?? []).toHaveLength(0);
    expect(page.nextCursor).toBeUndefined();
  });
});

const exampleDir = repo + 'examples/typescript-fetch/kb-superseded';
function example(arg: string): [string, number] {
  const run = spawnSync(process.execPath, ['main.ts', arg], { cwd: exampleDir, env: { ...process.env, VULNFEED_URL: fullUrl }, encoding: 'utf8' });
  return [run.stdout.trim(), run.status ?? -1];
}
const newest = (ids: string[]) => ids.reduce((a, b) => (Number(b) > Number(a) ? b : a));

describe('sdk-examples', () => {
  execFileSync('npm', ['install', '--no-audit', '--no-fund', '--silent'], { cwd: exampleDir, stdio: 'inherit' });

  // sdk-examples: Superseded KB
  it('Superseded KB', () => {
    expect(example(want.kb.known)).toEqual([`KB${want.kb.known} is superseded; newest replacement: KB${newest(want.kb.supersededBy)}`, 0]);
  });

  // sdk-examples: Current KB
  it('Current KB', () => {
    expect(example(want.kb.current)).toEqual([`KB${want.kb.current} is current`, 0]);
  });

  // sdk-examples: Invalid KB argument
  it('Invalid KB argument', () => {
    expect(example('KBabc')).toEqual(['invalid KB: KBabc', 1]);
  });
});
