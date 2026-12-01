import {
  MenuItem,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material';
import { useNavigate, useParams } from 'react-router';
import { EmptyState } from '../../components/EmptyState';
import { CveLink } from '../../components/EntityLinks';
import { Page } from '../../components/Page';
import { PagedResults } from '../../components/PagedResults';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkInfiniteQuery } from '../../query/useSdkInfiniteQuery';
import { useApis } from '../../sdk/client';

/** The feeds listCveAdvisories serves; any other value is 404. */
const ADVISORY_FEEDS = ['euvd', 'fortinet', 'paloalto', 'cisco'] as const;

export function CveAdvisoriesPage() {
  const { feed } = useParams();
  const navigate = useNavigate();
  const { cveApi } = useApis();
  const params = { feed: feed ?? '', limit: 25 };
  const paged = useSdkInfiniteQuery(
    {
      api: cveApi,
      label: 'CveApi.listCveAdvisories',
      params,
      run: (api, cursor) => api.listCveAdvisories({ ...params, cursor }),
    },
    { enabled: !!feed },
  );

  return (
    <Page
      title="CVE advisories"
      subtitle="A vendor feed's advisories and the CVEs each one covers, 25 at a time."
    >
      <Stack direction="row" spacing={1} sx={{ mb: 2, alignItems: 'center', flexWrap: 'wrap' }}>
        <TextField
          select
          label="Feed"
          size="small"
          value={feed ?? ''}
          onChange={(e) => navigate(paths.cveAdvisories(e.target.value))}
          sx={{ minWidth: 180 }}
        >
          {ADVISORY_FEEDS.map((f) => (
            <MenuItem key={f} value={f}>
              {f}
            </MenuItem>
          ))}
        </TextField>
        <TryChip label={examples.advisoryFeed} to={paths.cveAdvisories(examples.advisoryFeed)} />
      </Stack>
      {!feed ? (
        <EmptyState message="Pick a feed to list its advisories." />
      ) : (
        <>
          <SdkCallCard label="CveApi.listCveAdvisories" params={params} />
          <PagedResults paged={paged} empty={`The ${feed} feed has no advisories loaded.`}>
            {(rows) => (
              <>
                <Typography color="text.secondary" sx={{ mb: 1 }}>
                  {rows.length} advisories shown{paged.hasNextPage ? ', more available' : ''}.
                </Typography>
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
                            <Stack
                              direction="row"
                              spacing={1.5}
                              useFlexGap
                              sx={{ flexWrap: 'wrap' }}
                            >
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
              </>
            )}
          </PagedResults>
        </>
      )}
    </Page>
  );
}
