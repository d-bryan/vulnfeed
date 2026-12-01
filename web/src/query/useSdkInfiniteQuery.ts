import type { BaseAPI } from '@d-bryan/vulnfeed-sdk-fetch';
import { useInfiniteQuery, type InfiniteData } from '@tanstack/react-query';
import { callKey, recordCall } from '../sdk/callLog';

/** One cursor-paged SDK call. `params` leaves out the cursor. */
export interface SdkPageSpec<TApi extends BaseAPI, TItem> {
  api: TApi;
  label: string;
  params: Record<string, unknown>;
  run: (
    api: TApi,
    cursor: string | undefined,
  ) => Promise<Page<TItem>>;
}

type Page<TItem> = { items: TItem[] | null; nextCursor?: string };

/** Every page loaded so far, flattened, and how to load the next. */
export interface SdkPaged<TItem> {
  items: TItem[];
  /** The pages exactly as the SDK returned them, for Raw JSON. */
  pages: Page<TItem>[];
  hasNextPage: boolean;
  fetchNextPage: () => void;
  isFetchingNextPage: boolean;
  isPending: boolean;
  error: unknown;
}

export function useSdkInfiniteQuery<TApi extends BaseAPI, TItem>(
  spec: SdkPageSpec<TApi, TItem>,
  options: { enabled?: boolean } = {},
): SdkPaged<TItem> {
  const { api, label, params, run } = spec;
  const query = useInfiniteQuery<
    Page<TItem>,
    Error,
    InfiniteData<Page<TItem>, string | undefined>,
    unknown[],
    string | undefined
  >({
    queryKey: [label, params, 'paged'],
    enabled: options.enabled ?? true,
    initialPageParam: undefined as string | undefined,
    // vulnfeed pages: follow nextCursor until it is absent.
    getNextPageParam: (last) => last.nextCursor ?? undefined,
    queryFn: ({ pageParam }) =>
      run(api.withMiddleware(recordCall(callKey(label, params), label)), pageParam),
  });
  return {
    items: query.data?.pages.flatMap((p) => p.items ?? []) ?? [],
    pages: query.data?.pages ?? [],
    hasNextPage: query.hasNextPage,
    fetchNextPage: () => void query.fetchNextPage(),
    isFetchingNextPage: query.isFetchingNextPage,
    isPending: query.isPending,
    error: query.error,
  };
}
