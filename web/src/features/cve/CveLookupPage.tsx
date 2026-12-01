import type { CveDetail } from '@d-bryan/vulnfeed-sdk-fetch';
import { Alert, Box, Button, Chip, Link, Paper, Stack, TextField, Typography } from '@mui/material';
import { useState, type FormEvent } from 'react';
import { Link as RouterLink, useNavigate, useParams } from 'react-router';
import { formatDate } from '../../components/dates';
import { Page } from '../../components/Page';
import { QueryState } from '../../components/QueryState';
import { RawJson } from '../../components/RawJson';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkQuery } from '../../query/useSdkQuery';
import { useApis } from '../../sdk/client';
import { ovalReleases, preferredOvalRelease } from '../oval/ovalReleases';
import { useSources } from '../sources/useSources';
import { normalizeCveId } from './cveId';
import { CveSourceTabs } from './CveSourceTabs';
import { CVE_SOURCE_NAMES, summarizeCve } from './summarizeCve';

const FORMAT_HINT = 'Use the form CVE-2024-3400';

/** A form for one CVE ID; navigates to `to(id)` when the ID is well formed. */
export function CveIdForm({
  initial = '',
  to,
  label = 'CVE ID',
  button = 'Look up',
}: {
  initial?: string;
  to: (id: string) => string;
  label?: string;
  button?: string;
}) {
  const navigate = useNavigate();
  const [value, setValue] = useState(initial);
  const [error, setError] = useState(false);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const id = normalizeCveId(value);
    setError(!id);
    if (id) navigate(to(id));
  };
  return (
    <Box
      component="form"
      onSubmit={submit}
      sx={{ display: 'flex', gap: 1, alignItems: 'flex-start', mb: 1 }}
    >
      <TextField
        label={label}
        size="small"
        value={value}
        onChange={(e) => setValue(e.target.value)}
        error={error}
        helperText={error ? FORMAT_HINT : ' '}
        sx={{ width: 260 }}
      />
      <Button type="submit" variant="contained">
        {button}
      </Button>
    </Box>
  );
}

function CveHeader({ detail }: { detail: CveDetail }) {
  const s = summarizeCve(detail);
  return (
    <Paper variant="outlined" sx={{ p: 2, mb: 2 }}>
      <Typography variant="h2" sx={{ mb: 1 }}>
        {detail.cveId}
      </Typography>
      <Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap', mb: 1 }}>
        {s.cvss && (
          <Chip
            label={`${s.cvss.score} ${s.cvss.severity ?? ''}`.trim()}
            color={s.cvss.score >= 9 ? 'error' : s.cvss.score >= 7 ? 'warning' : 'default'}
            title={`${s.cvss.vector} (from ${CVE_SOURCE_NAMES[s.cvss.source]})`}
          />
        )}
        {s.knownExploited && (
          <Chip label="Known exploited (CISA KEV)" color="error" variant="outlined" />
        )}
        {s.cwes.map((c) => (
          <Chip key={c} label={c} variant="outlined" />
        ))}
        {s.published && <Chip label={`Published ${formatDate(s.published)}`} variant="outlined" />}
      </Stack>
      {s.description && <Typography>{s.description}</Typography>}
    </Paper>
  );
}

export function CveLookupPage() {
  const { cveId: raw } = useParams();
  const id = raw ? normalizeCveId(raw) : null;
  const { cveApi } = useApis();
  const sources = useSources();
  const releases = ovalReleases(sources.data);
  const loaded = releases.filter((r) => r.loaded);
  // Every release with data; if none has loaded yet, the one OVAL would open on.
  const ovalLinks = loaded.length ? loaded : [preferredOvalRelease(releases)].filter((r) => !!r);
  const params = { cveId: id ?? '' };
  const query = useSdkQuery(
    { api: cveApi, label: 'CveApi.getCve', params, run: (api) => api.getCve(params) },
    { enabled: !!id, notFoundAsEmpty: true },
  );

  return (
    <Page
      title="CVE lookup"
      subtitle="What every loaded CVE feed says about one CVE, one tab per feed."
    >
      <CveIdForm key={id ?? raw ?? ''} initial={id ?? raw ?? ''} to={paths.cve} />
      <Stack direction="row" spacing={1} sx={{ mb: 2 }}>
        <TryChip label={examples.cveId} to={paths.cve(examples.cveId)} />
      </Stack>
      {raw && !id && <Alert severity="warning">{FORMAT_HINT}</Alert>}
      {id && (
        <>
          <SdkCallCard label="CveApi.getCve" params={params} />
          <QueryState query={query} empty={`No loaded CVE feed has ${id}.`}>
            {(detail) => (
              <>
                <CveHeader detail={detail} />
                <Stack
                  direction="row"
                  spacing={2}
                  useFlexGap
                  sx={{ mb: 2, flexWrap: 'wrap', alignItems: 'baseline' }}
                >
                  <Link component={RouterLink} to={paths.msrcVuln(id)}>
                    MSRC for this CVE →
                  </Link>
                  {ovalLinks.length > 0 && (
                    <Typography component="span" color="text.secondary">
                      OVAL fixes in:
                    </Typography>
                  )}
                  {ovalLinks.map((r) => (
                    <Link
                      key={`${r.family}/${r.release}`}
                      component={RouterLink}
                      to={paths.oval({ family: r.family, release: r.release, tab: 'cve', cve: id })}
                    >
                      {r.family} {r.release}
                    </Link>
                  ))}
                </Stack>
                <CveSourceTabs detail={detail} />
                <RawJson value={detail} />
              </>
            )}
          </QueryState>
        </>
      )}
    </Page>
  );
}
