import {
  Box,
  Button,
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
import { useState, type FormEvent } from 'react';
import { useNavigate, useSearchParams } from 'react-router';
import { CveLink } from '../../components/EntityLinks';
import { Page } from '../../components/Page';
import { QueryState } from '../../components/QueryState';
import { RawJson } from '../../components/RawJson';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkQuery } from '../../query/useSdkQuery';
import { useApis } from '../../sdk/client';
import { MAX_BATCH, parseCveIdList } from './batch';
import { summarizeCve } from './summarizeCve';

function problemText(p: ReturnType<typeof parseCveIdList>) {
  if (p.invalid.length) return `Not CVE IDs: ${p.invalid.join(', ')}`;
  if (p.tooMany) return `At most ${MAX_BATCH} IDs.`;
  return ' ';
}

/**
 * The ID list, seeded from the URL as typed (invalid tokens included, so they
 * show), and keyed on it by the page so it follows Try chips and Back.
 */
function BatchForm({ initial }: { initial: string }) {
  const navigate = useNavigate();
  const [text, setText] = useState(initial);
  const typed = parseCveIdList(text);
  const canSubmit = typed.ids.length > 0 && !typed.invalid.length && !typed.tooMany;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (canSubmit) navigate(paths.cveBatch(typed.ids));
  };
  return (
    <Box component="form" onSubmit={submit} sx={{ mb: 1 }}>
      <TextField
        label="CVE IDs"
        multiline
        minRows={3}
        maxRows={10}
        fullWidth
        value={text}
        onChange={(e) => setText(e.target.value)}
        error={typed.invalid.length > 0 || typed.tooMany}
        helperText={problemText(typed)}
        placeholder="CVE-2024-3400, CVE-2024-38063"
      />
      <Stack direction="row" spacing={1} sx={{ mt: 1, alignItems: 'center' }}>
        <Button type="submit" variant="contained" disabled={!canSubmit}>
          Look up
        </Button>
        <TryChip label={examples.batch.join(', ')} to={paths.cveBatch(examples.batch)} />
      </Stack>
    </Box>
  );
}

export function CveBatchPage() {
  const [search] = useSearchParams();
  const raw = search.get('ids') ?? '';
  const fromUrl = parseCveIdList(raw);
  const ids = fromUrl.invalid.length || fromUrl.tooMany ? [] : fromUrl.ids;
  const { cveApi } = useApis();
  const params = { cveBatchRequest: { cveIds: ids } };
  const query = useSdkQuery(
    { api: cveApi, label: 'CveApi.getCvesBatch', params, run: (api) => api.getCvesBatch(params) },
    { enabled: ids.length > 0 },
  );

  return (
    <Page
      title="CVE batch"
      subtitle={`Up to ${MAX_BATCH} CVEs in one POST. The server answers the ones it knows and leaves the rest out.`}
    >
      <BatchForm key={raw} initial={raw.split(',').filter(Boolean).join('\n')} />
      {ids.length > 0 && (
        <>
          <SdkCallCard label="CveApi.getCvesBatch" params={params} />
          <QueryState query={query}>
            {(batch) => {
              const found = new Map((batch.cves ?? []).map((c) => [c.cveId, c]));
              return (
                <>
                  <Typography color="text.secondary" sx={{ mb: 1 }}>
                    {found.size} of {ids.length} found.
                  </Typography>
                  <TableContainer component={Paper} variant="outlined">
                    <Table size="small">
                      <TableHead>
                        <TableRow>
                          <TableCell>CVE</TableCell>
                          <TableCell>Summary</TableCell>
                        </TableRow>
                      </TableHead>
                      <TableBody>
                        {ids.map((id) => {
                          const cve = found.get(id);
                          return (
                            <TableRow key={id}>
                              <TableCell sx={{ whiteSpace: 'nowrap' }}>
                                {cve ? <CveLink cveId={id} /> : id}
                              </TableCell>
                              <TableCell sx={{ color: cve ? undefined : 'text.secondary' }}>
                                {cve
                                  ? (summarizeCve(cve).description ?? '—')
                                  : 'Not in the loaded feeds'}
                              </TableCell>
                            </TableRow>
                          );
                        })}
                      </TableBody>
                    </Table>
                  </TableContainer>
                  <RawJson value={batch} />
                </>
              );
            }}
          </QueryState>
        </>
      )}
    </Page>
  );
}
