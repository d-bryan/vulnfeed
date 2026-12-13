import { Configuration, MetaApi } from '@d-bryan/vulnfeed-sdk-fetch';
import { SDK_VERSION } from '@d-bryan/vulnfeed-sdk-fetch/dist/esm/specVersion.js';

it('calls the API through the linked SDK with a same-origin base path', async () => {
  const fetchApi = vi.fn<typeof fetch>(
    async () =>
      new Response(JSON.stringify({ items: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
  );
  const api = new MetaApi(new Configuration({ basePath: '', fetchApi }));
  await expect(api.listSources()).resolves.toEqual({ items: [] });
  expect(fetchApi.mock.calls[0][0]).toBe('/v1/sources');
  expect(SDK_VERSION).toMatch(/^\d+\.\d+\.\d+$/);
});
