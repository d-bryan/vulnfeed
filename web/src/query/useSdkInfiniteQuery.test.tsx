import { act, renderHook, waitFor } from '@testing-library/react';
import { json, page } from '../test/fixtures';
import { queryWrapper, stubApis } from '../test/queryWrapper';
import { useSdkInfiniteQuery } from './useSdkInfiniteQuery';

function listIds(fetchApi: typeof fetch) {
  const { cveApi } = stubApis(fetchApi);
  return renderHook(
    () =>
      useSdkInfiniteQuery({
        api: cveApi,
        label: 'CveApi.listCveIds',
        params: { limit: 50 },
        run: (api, cursor) => api.listCveIds({ limit: 50, cursor }),
      }),
    { wrapper: queryWrapper() },
  );
}

describe('useSdkInfiniteQuery', () => {
  it('follows nextCursor and flattens items', async () => {
    const fetchApi = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(json(page(['CVE-1', 'CVE-2'], 'c1')))
      .mockResolvedValueOnce(json(page(['CVE-3'])));
    const { result } = listIds(fetchApi);
    await waitFor(() => expect(result.current.items).toEqual(['CVE-1', 'CVE-2']));
    expect(result.current.hasNextPage).toBe(true);

    act(() => result.current.fetchNextPage());
    await waitFor(() => expect(result.current.items).toEqual(['CVE-1', 'CVE-2', 'CVE-3']));
    expect(result.current.hasNextPage).toBe(false);
    expect(String(fetchApi.mock.calls[1][0])).toContain('cursor=c1');
  });

  it('treats items: null as an empty page', async () => {
    const { result } = listIds(async () => json(page(null)));
    await waitFor(() => expect(result.current.isPending).toBe(false));
    expect(result.current.items).toEqual([]);
    expect(result.current.error).toBeNull();
  });
});
