import { Box, Button, Paper, TextField, Typography } from '@mui/material';
import { useState, type FormEvent } from 'react';
import { useNavigate, useSearchParams } from 'react-router';
import { CveLink } from '../../components/EntityLinks';
import { Page } from '../../components/Page';
import { PagedResults } from '../../components/PagedResults';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkInfiniteQuery } from '../../query/useSdkInfiniteQuery';
import { useApis } from '../../sdk/client';

export function CveBrowsePage() {
  const [search] = useSearchParams();
  const navigate = useNavigate();
  const cpe = search.get('cpe') || undefined;
  const [filter, setFilter] = useState(cpe ?? '');
  const { cveApi } = useApis();
  const params = { cpe, limit: 50 };
  const paged = useSdkInfiniteQuery({
    api: cveApi,
    label: 'CveApi.listCveIds',
    params,
    run: (api, cursor) => api.listCveIds({ ...params, cursor }),
  });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    navigate(paths.cveBrowse(filter.trim() || undefined));
  };

  return (
    <Page
      title="Browse CVE IDs"
      subtitle="Every CVE ID any loaded feed has, 50 at a time, optionally only those matching a CPE 2.2 URI."
    >
      <Box component="form" onSubmit={submit} sx={{ display: 'flex', gap: 1, mb: 1, flexWrap: 'wrap' }}>
        <TextField
          label="CPE filter (optional)"
          size="small"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          placeholder="cpe:/a:paloaltonetworks:pan-os"
          sx={{ flex: '1 1 320px', maxWidth: 520 }}
        />
        <Button type="submit" variant="contained">
          Apply
        </Button>
        <TryChip label={examples.cpeUri} to={paths.cveBrowse(examples.cpeUri)} />
      </Box>
      <SdkCallCard label="CveApi.listCveIds" params={params} />
      <PagedResults paged={paged} empty={cpe ? `No CVE IDs match ${cpe}.` : 'No CVE IDs are loaded.'}>
        {(ids) => (
          <>
            <Typography color="text.secondary" sx={{ mb: 1 }}>
              {ids.length} shown{paged.hasNextPage ? ', more available' : ''}.
            </Typography>
            <Paper
              variant="outlined"
              sx={{
                p: 2,
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fill, minmax(160px, 1fr))',
                gap: 0.75,
              }}
            >
              {ids.map((id) => (
                <CveLink key={id} cveId={id} />
              ))}
            </Paper>
          </>
        )}
      </PagedResults>
    </Page>
  );
}
