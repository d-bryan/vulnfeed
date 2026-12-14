import { Alert, Box, Button, Stack, Tab, Tabs, TextField } from '@mui/material';
import { useState, type FormEvent } from 'react';
import { useNavigate, useSearchParams } from 'react-router';
import { Page } from '../../components/Page';
import { QueryState } from '../../components/QueryState';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths, type MsrcTab } from '../../paths';
import { useSdkQuery } from '../../query/useSdkQuery';
import { useApis } from '../../sdk/client';
import { normalizeCveId } from '../cve/cveId';
import { CveIdForm } from '../cve/CveLookupPage';
import { normalizeKbId } from './kb';
import { KbSupersedenceView } from './KbSupersedenceView';
import { MsrcVulnerabilityView } from './MsrcVulnerabilityView';

function VulnerabilityTab({ cve }: { cve?: string }) {
  const id = cve ? normalizeCveId(cve) : null;
  const { msrcApi } = useApis();
  const params = { cveId: id ?? '' };
  const query = useSdkQuery(
    {
      api: msrcApi,
      label: 'MsrcApi.getMsrcVulnerability',
      params,
      run: (api) => api.getMsrcVulnerability(params),
    },
    { enabled: !!id, notFoundAsEmpty: true },
  );
  return (
    <>
      <CveIdForm initial={id ?? cve ?? ''} to={paths.msrcVuln} />
      <Stack direction="row" sx={{ mb: 2 }}>
        <TryChip label={examples.msrcCveId} to={paths.msrcVuln(examples.msrcCveId)} />
      </Stack>
      {cve && !id && <Alert severity="warning">Use the form CVE-2024-3400</Alert>}
      {id && (
        <>
          <SdkCallCard label="MsrcApi.getMsrcVulnerability" params={params} />
          <QueryState query={query} empty={`Microsoft's data has no record of ${id}.`}>
            {(vuln) => <MsrcVulnerabilityView vuln={vuln} />}
          </QueryState>
        </>
      )}
    </>
  );
}

function KbTab({ kb }: { kb?: string }) {
  const navigate = useNavigate();
  const id = kb ? normalizeKbId(kb) : null;
  const [text, setText] = useState(id ?? kb ?? '');
  const [invalid, setInvalid] = useState(false);
  const { msrcApi } = useApis();
  const params = { kbId: id ?? '' };
  const query = useSdkQuery(
    {
      api: msrcApi,
      label: 'MsrcApi.getKbSupersedence',
      params,
      run: (api) => api.getKbSupersedence(params),
    },
    { enabled: !!id, notFoundAsEmpty: true },
  );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const next = normalizeKbId(text);
    setInvalid(!next);
    if (next) navigate(paths.kb(next));
  };
  return (
    <>
      <Box
        component="form"
        onSubmit={submit}
        sx={{ display: 'flex', gap: 1, alignItems: 'flex-start', mb: 1 }}
      >
        <TextField
          label="KB number"
          size="small"
          value={text}
          onChange={(e) => setText(e.target.value)}
          error={invalid}
          helperText={invalid ? 'Digits, with or without KB: KB5034441' : ' '}
        />
        <Button type="submit" variant="contained">
          Look up
        </Button>
      </Box>
      <Stack direction="row" sx={{ mb: 2 }}>
        <TryChip label={`KB${examples.kbId}`} to={paths.kb(examples.kbId)} />
      </Stack>
      {kb && !id && <Alert severity="warning">Digits, with or without KB: KB5034441</Alert>}
      {id && (
        <>
          <SdkCallCard label="MsrcApi.getKbSupersedence" params={params} />
          <QueryState
            query={query}
            empty={`Nothing supersedes KB${id}: it has no supersedence entry, so it is current or not in the loaded data.`}
          >
            {(data) => <KbSupersedenceView data={data} />}
          </QueryState>
        </>
      )}
    </>
  );
}

export function MsrcPage() {
  const [search] = useSearchParams();
  const navigate = useNavigate();
  const tab: MsrcTab = search.get('tab') === 'kb' ? 'kb' : 'vuln';
  const cve = search.get('cve') || undefined;
  const kb = search.get('kb') || undefined;
  return (
    <Page
      title="MSRC"
      subtitle="Microsoft's Security Update Guide: which products a CVE affects and which KBs fix it, and which updates supersede a KB."
    >
      <Tabs
        value={tab}
        onChange={(_, t: MsrcTab) =>
          navigate(t === 'kb' ? paths.kb(kb ?? '') : paths.msrcVuln(cve ?? ''))
        }
        sx={{ mb: 2, borderBottom: 1, borderColor: 'divider' }}
      >
        <Tab value="vuln" label="Vulnerability" />
        <Tab value="kb" label="KB supersedence" />
      </Tabs>
      {tab === 'vuln' ? <VulnerabilityTab key={cve} cve={cve} /> : <KbTab key={kb} kb={kb} />}
    </Page>
  );
}
