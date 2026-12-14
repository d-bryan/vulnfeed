import {
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
} from '@mui/material';
import { CveLink } from '../../components/EntityLinks';
import { PagedResults } from '../../components/PagedResults';
import { SdkCallCard } from '../../components/SdkCallCard';
import { useSdkInfiniteQuery } from '../../query/useSdkInfiniteQuery';
import { useApis } from '../../sdk/client';

/** A release's advisories (DSA, USN, RHSA…) and the CVEs each fixes. */
export function OvalAdvisories({ family, release }: { family: string; release: string }) {
  const { ovalApi } = useApis();
  const params = { family, release, limit: 25 };
  const paged = useSdkInfiniteQuery({
    api: ovalApi,
    label: 'OvalApi.listOvalAdvisories',
    params,
    run: (api, cursor) => api.listOvalAdvisories({ ...params, cursor }),
  });
  const empty =
    family === 'alpine'
      ? 'Alpine names no advisories, so this list is always empty for it.'
      : `No ${family} ${release} advisories are loaded.`;
  return (
    <>
      <SdkCallCard label="OvalApi.listOvalAdvisories" params={params} />
      <PagedResults paged={paged} empty={empty}>
        {(rows) => (
          <TableContainer component={Paper} variant="outlined">
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Advisory</TableCell>
                  <TableCell>CVEs</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {rows.map((a) => (
                  <TableRow key={a.advisoryId}>
                    <TableCell sx={{ whiteSpace: 'nowrap' }}>{a.advisoryId}</TableCell>
                    <TableCell>
                      <Stack direction="row" spacing={1.5} useFlexGap sx={{ flexWrap: 'wrap' }}>
                        {(a.cveIds ?? []).map((id) => (
                          <CveLink key={id} cveId={id} />
                        ))}
                      </Stack>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </PagedResults>
    </>
  );
}
