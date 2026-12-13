import { useSdkQuery } from '../../query/useSdkQuery';
import { useApis } from '../../sdk/client';

export const LIST_SOURCES = { label: 'MetaApi.listSources', params: {} } as const;

/** Every configured source item and its state. Shared by the status dot, Sources and OVAL. */
export function useSources() {
  const { metaApi } = useApis();
  return useSdkQuery({ api: metaApi, ...LIST_SOURCES, run: (api) => api.listSources() });
}
