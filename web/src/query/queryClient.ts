import { QueryClient } from '@tanstack/react-query';
import { retryUnlessClientError } from './retry';

/** The app's QueryClient: retry server and network failures, never a 4xx. */
export function createQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: retryUnlessClientError, refetchOnWindowFocus: false, staleTime: 30_000 },
    },
  });
}
