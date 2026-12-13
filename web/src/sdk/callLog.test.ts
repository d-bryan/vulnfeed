import { Configuration, CveApi } from '@d-bryan/vulnfeed-sdk-fetch';
import { cveDetail, json, problem } from '../test/fixtures';
import { callKey, clearCallLog, latestCall, recordCall } from './callLog';

const params = { cveId: 'CVE-2024-3400' };
const key = callKey('CveApi.getCve', params);

function apiWith(fetchApi: typeof fetch) {
  return new CveApi(new Configuration({ basePath: '', fetchApi })).withMiddleware(
    recordCall(key, 'CveApi.getCve'),
  );
}

describe('call log', () => {
  beforeEach(() => clearCallLog());

  it('records method, url, status and duration', async () => {
    await apiWith(async () => json(cveDetail('CVE-2024-3400'))).getCve(params);
    const rec = latestCall(key);
    expect(rec).toMatchObject({
      label: 'CveApi.getCve',
      method: 'GET',
      url: '/v1/cves/CVE-2024-3400',
      status: 200,
    });
    expect(rec!.durationMs).toBeGreaterThanOrEqual(0);
  });

  it('records the status of a failed response', async () => {
    await expect(
      apiWith(async () => problem(404, { title: 'Not Found' })).getCve(params),
    ).rejects.toThrow();
    expect(latestCall(key)?.status).toBe(404);
  });

  it('records status null when the network fails', async () => {
    await expect(
      apiWith(async () => {
        throw new TypeError('Failed to fetch');
      }).getCve(params),
    ).rejects.toThrow();
    expect(latestCall(key)?.status).toBeNull();
  });

  it('keeps only the latest record per key', async () => {
    const api = apiWith(async () => json(cveDetail('CVE-2024-3400')));
    await api.getCve(params);
    const first = latestCall(key)!.id;
    await api.getCve(params);
    expect(latestCall(key)!.id).toBeGreaterThan(first);
  });

  it('builds the key from label and params', () => {
    expect(key).toBe('CveApi.getCve({"cveId":"CVE-2024-3400"})');
  });
});
