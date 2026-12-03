// A card for one CVE. useCve is TanStack Query over getCve, with
// a 404 as null.
import { useQuery } from '@tanstack/react-query';
import {
  Configuration,
  CveApi,
  ResponseError,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { CveDetail } from '@d-bryan/vulnfeed-sdk-fetch';

// Same origin: vulnfeed has no CORS, so a proxy in front of the
// app forwards /v1 to it. Render the card inside a
// QueryClientProvider.
const api = new CveApi(new Configuration({ basePath: '' }));

export function useCve(id: string) {
  return useQuery<CveDetail | null, Error>({
    queryKey: ['getCve', id],
    queryFn: async () => {
      try {
        return await api.getCve({ cveId: id });
      } catch (e) {
        // No feed has this CVE: an answer, not a failure, so
        // no retries.
        const is404 =
          e instanceof ResponseError && e.response.status === 404;
        if (is404) return null;
        throw e;
      }
    },
  });
}

export function CveCard({ id }: { id: string }) {
  const { data, error, isPending } = useCve(id);
  if (isPending) return <p>Loading {id}</p>;
  if (error) {
    return (
      <p role="alert">
        Could not load {id}: {error.message}
      </p>
    );
  }
  if (data === null) return <p>{id} is not in vulnfeed.</p>;

  const nvd = data.nvd?.[0];
  const date = nvd?.publishedDate?.toISOString().slice(0, 10);
  return (
    <article>
      <h3>{data.cveId}</h3>
      <p>
        {nvd?.descriptions?.[0]?.value ?? 'No NVD description.'}
      </p>
      {date && <p>Published {date}</p>}
    </article>
  );
}
