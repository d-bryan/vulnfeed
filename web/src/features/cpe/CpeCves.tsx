import { Alert, Box, Button, Paper, Stack, TextField, Typography } from '@mui/material';
import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { CveLink } from '../../components/EntityLinks';
import { PagedResults } from '../../components/PagedResults';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkInfiniteQuery } from '../../query/useSdkInfiniteQuery';
import { useApis } from '../../sdk/client';
import { summarizeCve } from '../cve/summarizeCve';

/** The CVEs matching a CPE 2.2 URI, 25 at a time. */
export function CpeCves({ cpe }: { cpe?: string }) {
  const navigate = useNavigate();
  const [text, setText] = useState(cpe ?? '');
  const { cveApi } = useApis();
  const params = { cpe: cpe ?? '', limit: 25 };
  const paged = useSdkInfiniteQuery(
    {
      api: cveApi,
      label: 'CveApi.listCvesByCpe',
      params,
      run: (api, cursor) => api.listCvesByCpe({ ...params, cursor }),
    },
    { enabled: !!cpe },
  );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (text.trim()) navigate(paths.cpeCves(text.trim()));
  };
  return (
    <>
      <Box
        component="form"
        onSubmit={submit}
        sx={{ display: 'flex', gap: 1, mb: 1, flexWrap: 'wrap' }}
      >
        <TextField
          label="CPE 2.2 URI"
          size="small"
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="cpe:/a:paloaltonetworks:pan-os"
          sx={{ flex: '1 1 320px', maxWidth: 520 }}
        />
        <Button type="submit" variant="contained">
          Find CVEs
        </Button>
        <TryChip label={examples.cpeUri} to={paths.cpeCves(examples.cpeUri)} />
      </Box>
      <Alert severity="info" sx={{ mb: 2 }}>
        Matches come from the CVE feeds' own CPE rows (part, vendor, product and, when the URI gives
        one, version), not from the CPE dictionary.
      </Alert>
      {cpe && (
        <>
          <SdkCallCard label="CveApi.listCvesByCpe" params={params} />
          <PagedResults paged={paged} empty={`No loaded CVE feed has a record matching ${cpe}.`}>
            {(cves) => (
              <Paper variant="outlined" sx={{ p: 2 }}>
                <Stack spacing={1}>
                  {cves.map((c) => (
                    <Box key={c.cveId}>
                      <CveLink cveId={c.cveId} />
                      <Typography variant="body2" color="text.secondary">
                        {summarizeCve(c).description ?? ''}
                      </Typography>
                    </Box>
                  ))}
                </Stack>
              </Paper>
            )}
          </PagedResults>
        </>
      )}
    </>
  );
}
