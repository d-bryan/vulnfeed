import { Alert } from '@mui/material';
import { EmptyState } from '../../components/EmptyState';
import { QueryState } from '../../components/QueryState';
import { RawJson } from '../../components/RawJson';
import { SdkCallCard } from '../../components/SdkCallCard';
import { paths } from '../../paths';
import { useSdkQuery } from '../../query/useSdkQuery';
import { useApis } from '../../sdk/client';
import { normalizeCveId } from '../cve/cveId';
import { CveIdForm } from '../cve/CveLookupPage';
import { DefinitionsTable } from './DefinitionsTable';

/** Every definition of a release whose advisory names the CVE (not paged). */
export function OvalByCve({
  family,
  release,
  cve,
}: {
  family: string;
  release: string;
  cve?: string;
}) {
  const id = cve ? normalizeCveId(cve) : null;
  const { ovalApi } = useApis();
  const params = { family, release, cveId: id ?? '' };
  const query = useSdkQuery(
    {
      api: ovalApi,
      label: 'OvalApi.listOvalByCve',
      params,
      run: (api) => api.listOvalByCve(params),
    },
    { enabled: !!id },
  );
  return (
    <>
      <CveIdForm
        initial={id ?? cve ?? ''}
        to={(cveId) => paths.oval({ family, release, tab: 'cve', cve: cveId })}
      />
      {cve && !id && <Alert severity="warning">Use the form CVE-2024-3400</Alert>}
      {id && (
        <>
          <SdkCallCard label="OvalApi.listOvalByCve" params={params} />
          <QueryState query={query}>
            {(result) => (
              <>
                {(result.definitions ?? []).length === 0 ? (
                  <EmptyState message={`No ${family} ${release} definition names ${id}.`} />
                ) : (
                  <DefinitionsTable defs={result.definitions ?? []} />
                )}
                <RawJson value={result} />
              </>
            )}
          </QueryState>
        </>
      )}
    </>
  );
}
