import { Configuration, CveApi } from '@d-bryan/vulnfeed-sdk-fetch';
import { problem } from '../test/fixtures';
import { retryUnlessClientError } from './retry';

async function errorFor(status: number) {
  const api = new CveApi(
    new Configuration({ basePath: '', fetchApi: async () => problem(status, {}) }),
  );
  return api.getCve({ cveId: 'CVE-2024-3400' }).catch((e: unknown) => e);
}

describe('retryUnlessClientError', () => {
  it('never retries a 4xx answer', async () => {
    expect(retryUnlessClientError(0, await errorFor(404))).toBe(false);
  });

  it('retries a 5xx answer twice', async () => {
    const e = await errorFor(502);
    expect(retryUnlessClientError(0, e)).toBe(true);
    expect(retryUnlessClientError(1, e)).toBe(true);
    expect(retryUnlessClientError(2, e)).toBe(false);
  });
});
