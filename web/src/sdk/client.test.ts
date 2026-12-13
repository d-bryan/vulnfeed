import { json } from '../test/fixtures';
import { createApis } from './client';

describe('createApis', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('defaults to same-origin requests through the global fetch', async () => {
    const fetchStub = vi.fn<typeof fetch>(async () => json({ items: [] }));
    vi.stubGlobal('fetch', fetchStub);
    await createApis().metaApi.listSources();
    expect(fetchStub.mock.calls[0][0]).toBe('/v1/sources');
  });

  it('builds one instance per API area', () => {
    expect(Object.keys(createApis()).sort()).toEqual([
      'cpeApi',
      'cveApi',
      'metaApi',
      'msrcApi',
      'ovalApi',
    ]);
  });
});
