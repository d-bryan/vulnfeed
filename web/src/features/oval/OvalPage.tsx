import { Alert, Box, CircularProgress, MenuItem, Stack, Tab, Tabs, TextField } from '@mui/material';
import { Navigate, useNavigate, useSearchParams } from 'react-router';
import { EmptyState } from '../../components/EmptyState';
import { ErrorAlert } from '../../components/ErrorAlert';
import { Page } from '../../components/Page';
import { paths, type OvalTab } from '../../paths';
import { useSources } from '../sources/useSources';
import { OvalAdvisories } from './OvalAdvisories';
import { OvalByCve } from './OvalByCve';
import { OvalByPackage } from './OvalByPackage';
import { ovalReleases, preferredOvalRelease } from './ovalReleases';

const TABS: OvalTab[] = ['package', 'cve', 'advisories'];

const uniq = (xs: string[]) => [...new Set(xs)];

export function OvalPage() {
  const [search] = useSearchParams();
  const navigate = useNavigate();
  const sources = useSources();
  const releases = ovalReleases(sources.data);

  const family = search.get('family') || undefined;
  const release = search.get('release') || undefined;
  const rawTab = search.get('tab') as OvalTab | null;
  const tab: OvalTab = rawTab && TABS.includes(rawTab) ? rawTab : 'package';
  const subtitle =
    'Distribution advisories from OVAL feeds, by package, by CVE or by advisory, for one release.';

  if (!family || !release) {
    if (sources.isError) {
      return (
        <Page title="OVAL" subtitle={subtitle}>
          <ErrorAlert error={sources.error} />
        </Page>
      );
    }
    if (sources.isPending) {
      return (
        <Page title="OVAL" subtitle={subtitle}>
          <Box sx={{ py: 3, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress size={28} />
          </Box>
        </Page>
      );
    }
    const preferred = preferredOvalRelease(releases);
    if (!preferred) {
      return (
        <Page title="OVAL" subtitle={subtitle}>
          <EmptyState message="No OVAL release is enabled on this server." />
        </Page>
      );
    }
    return (
      <Navigate
        replace
        to={paths.oval({ family: preferred.family, release: preferred.release, tab })}
      />
    );
  }

  // A stale URL may name a release the server doesn't have; keep it selectable
  // so the server's 404 shows and the pickers still work.
  const families = uniq([...releases.map((r) => r.family), family]);
  const familyReleases = uniq([
    ...releases.filter((r) => r.family === family).map((r) => r.release),
    release,
  ]);

  const unknownRelease =
    sources.isSuccess && !releases.some((r) => r.family === family && r.release === release);

  return (
    <Page title="OVAL" subtitle={subtitle}>
      {unknownRelease && (
        <Alert severity="warning" sx={{ mb: 2 }}>
          {`${family} ${release} is not an enabled OVAL release on this server, so its calls answer 404. Enabled: ${
            releases.map((r) => `${r.family} ${r.release}`).join(', ') || 'none'
          }.`}
        </Alert>
      )}
      <Stack direction="row" spacing={1} sx={{ mb: 2 }}>
        <TextField
          select
          label="Family"
          size="small"
          value={family}
          onChange={(e) => {
            const f = e.target.value;
            const r = preferredOvalRelease(releases.filter((x) => x.family === f))?.release ?? '';
            navigate(paths.oval({ family: f, release: r, tab }));
          }}
          sx={{ minWidth: 200 }}
        >
          {families.map((f) => (
            <MenuItem key={f} value={f}>
              {f}
            </MenuItem>
          ))}
        </TextField>
        <TextField
          select
          label="Release"
          size="small"
          value={release}
          onChange={(e) => navigate(paths.oval({ family, release: e.target.value, tab }))}
          sx={{ minWidth: 120 }}
        >
          {familyReleases.map((r) => (
            <MenuItem key={r} value={r}>
              {r}
            </MenuItem>
          ))}
        </TextField>
      </Stack>
      <Tabs
        value={tab}
        onChange={(_, t: OvalTab) => navigate(paths.oval({ family, release, tab: t }))}
        sx={{ mb: 2, borderBottom: 1, borderColor: 'divider' }}
      >
        <Tab value="package" label="By package" />
        <Tab value="cve" label="By CVE" />
        <Tab value="advisories" label="Advisories" />
      </Tabs>
      {tab === 'package' && (
        <OvalByPackage
          key={`${family}/${release}/${search.get('name')}/${search.get('arch')}`}
          family={family}
          release={release}
          name={search.get('name') || undefined}
          arch={search.get('arch') || undefined}
        />
      )}
      {tab === 'cve' && (
        <OvalByCve
          key={`${family}/${release}/${search.get('cve')}`}
          family={family}
          release={release}
          cve={search.get('cve') || undefined}
        />
      )}
      {tab === 'advisories' && <OvalAdvisories family={family} release={release} />}
    </Page>
  );
}
