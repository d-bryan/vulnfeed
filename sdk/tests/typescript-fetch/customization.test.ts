// Capability sdk-customization in the typescript-fetch SDK (add-sdk-customization design D4, D5).
import { createServer } from 'node:http';
import type { AddressInfo } from 'node:net';
import { expect, it } from 'vitest';
import { Configuration, MetaApi } from '@d-bryan/vulnfeed-sdk-fetch';
import { GENERATOR_VERSION, SDK_VERSION, SERVER_TAG, SPEC_SHA256 } from '@d-bryan/vulnfeed-sdk-fetch/dist/specVersion.js';

// sdk-customization: New source status
it('decodes a source status the pinned spec does not list', async () => {
  const server = createServer((_req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end('{"items":[{"source":"cve","feed":"nvd","enabled":true,"status":"paused"}]}');
  });
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  try {
    const api = new MetaApi(new Configuration({ basePath: `http://127.0.0.1:${(server.address() as AddressInfo).port}` }));
    const list = await api.listSources();
    expect(list.items).toHaveLength(1);
    expect(list.items?.[0]?.source).toBe('cve');
  } finally {
    await new Promise<void>((resolve) => server.close(() => resolve()));
  }
});

// sdk-customization: Constants after a pin
it('exposes the spec version constants', () => {
  for (const value of [SERVER_TAG, SPEC_SHA256, SDK_VERSION, GENERATOR_VERSION]) expect(value).toBeTruthy();
});
