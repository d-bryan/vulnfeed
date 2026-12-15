// @vitest-environment node
import { clientUrl } from './stack';

// What nginx itself serves: the built app, its assets and the proxy.
const base = clientUrl();

describe('the client image', () => {
  it('serves the app at /', async () => {
    const res = await fetch(`${base}/`);
    expect(res.status).toBe(200);
    expect(await res.text()).toContain('<div id="root">');
  });

  it('serves every asset the page names as immutable', async () => {
    const html = await (await fetch(`${base}/`)).text();
    const assets = [...html.matchAll(/(?:src|href)="(\/assets\/[^"]+)"/g)].map((m) => m[1]);
    expect(assets.length).toBeGreaterThan(0);
    for (const asset of assets) {
      const res = await fetch(`${base}${asset}`);
      expect(res.status, asset).toBe(200);
      expect(res.headers.get('cache-control'), asset).toContain('immutable');
    }
  });

  it('loads the app for a client-side route', async () => {
    const root = await (await fetch(`${base}/`)).text();
    const res = await fetch(`${base}/cves/CVE-2099-1001`);
    expect(res.status).toBe(200);
    expect(await res.text()).toBe(root);
  });

  it('proxies /v1 to the server', async () => {
    const res = await fetch(`${base}/v1/sources`);
    expect(res.status).toBe(200);
    expect(res.headers.get('content-type')).toContain('application/json');
  });
});
