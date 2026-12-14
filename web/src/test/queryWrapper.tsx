import { Configuration } from '@d-bryan/vulnfeed-sdk-fetch';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { createApis } from '../sdk/client';

/** A fresh QueryClient with retries off, so failures surface at once in tests. */
export function testQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } });
}

export function queryWrapper(client = testQueryClient()) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  };
}

/** SDK APIs on a stub fetch. */
export function stubApis(fetchApi: typeof fetch) {
  return createApis(new Configuration({ basePath: '', fetchApi }));
}
