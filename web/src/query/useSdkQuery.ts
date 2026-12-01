import type { BaseAPI } from '@d-bryan/vulnfeed-sdk-fetch';
import { useQuery, type UseQueryResult } from '@tanstack/react-query';
import { callKey, recordCall } from '../sdk/callLog';
import { isNotFound } from '../sdk/errors';
import { retryUnlessClientError } from './retry';

/** One SDK call: which API, how to label it on screen, and how to make it. */
export interface SdkCallSpec<TApi extends BaseAPI, TResult> {
  api: TApi;
  /** `Class.method`, e.g. `CveApi.getCve`; shown in the SDK call card. */
  label: string;
  /** The call's parameters; shown in the SDK call card and used as the query key. */
  params: Record<string, unknown>;
  /** Makes the call on the API it is given (the spec's API with call recording added). */
  run: (api: TApi) => Promise<TResult>;
}

export function useSdkQuery<TApi extends BaseAPI, TResult>(
  spec: SdkCallSpec<TApi, TResult>,
  options: { enabled?: boolean; notFoundAsEmpty?: boolean } = {},
): UseQueryResult<TResult | null> {
  const { api, label, params, run } = spec;
  return useQuery<TResult | null, Error>({
    queryKey: [label, params],
    enabled: options.enabled ?? true,
    retry: retryUnlessClientError,
    queryFn: async () => {
      try {
        return await run(api.withMiddleware(recordCall(callKey(label, params), label)));
      } catch (e) {
        // A 404 that means "nothing found" is an empty result, not a failure.
        if (options.notFoundAsEmpty && (await isNotFound(e))) return null;
        throw e;
      }
    },
  });
}
