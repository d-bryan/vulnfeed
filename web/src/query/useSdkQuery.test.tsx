import { renderHook, waitFor } from '@testing-library/react';
import { cveDetail, json, problem } from '../test/fixtures';
import { queryWrapper, stubApis } from '../test/queryWrapper';
import { useSdkQuery } from './useSdkQuery';
import { latestCall, callKey } from '../sdk/callLog';

function getCve(fetchApi: typeof fetch, options?: Parameters<typeof useSdkQuery>[1]) {
  const { cveApi } = stubApis(fetchApi);
  return renderHook(
    () =>
      useSdkQuery(
        {
          api: cveApi,
          label: 'CveApi.getCve',
          params: { cveId: 'CVE-2024-3400' },
          run: (api) => api.getCve({ cveId: 'CVE-2024-3400' }),
        },
        options,
      ),
    { wrapper: queryWrapper() },
  );
}

describe('useSdkQuery', () => {
  it('returns the SDK result and records the call', async () => {
    const { result } = getCve(async () => json(cveDetail('CVE-2024-3400')));
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toMatchObject({ cveId: 'CVE-2024-3400' });
    expect(latestCall(callKey('CveApi.getCve', { cveId: 'CVE-2024-3400' }))?.status).toBe(200);
  });

  it('resolves a 404 to null when notFoundAsEmpty', async () => {
    const { result } = getCve(async () => problem(404, { title: 'Not Found' }), {
      notFoundAsEmpty: true,
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toBeNull();
    expect(result.current.isError).toBe(false);
  });

  it('reports a 404 as an error without notFoundAsEmpty', async () => {
    const { result } = getCve(async () => problem(404, { title: 'Not Found' }));
    await waitFor(() => expect(result.current.isError).toBe(true));
  });

  it('does not call when enabled is false', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () => json(cveDetail('CVE-2024-3400')));
    const { result } = getCve(fetchApi, { enabled: false });
    await new Promise((r) => setTimeout(r, 20));
    expect(fetchApi).not.toHaveBeenCalled();
    expect(result.current.isPending).toBe(true);
  });
});
