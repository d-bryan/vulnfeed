import { Tab, Tabs } from '@mui/material';
import { useNavigate, useSearchParams } from 'react-router';
import { Page } from '../../components/Page';
import { paths, type CpeTab } from '../../paths';
import { CpeBrowse } from './CpeBrowse';
import { CpeCves } from './CpeCves';
import { CpeSearch } from './CpeSearch';

const TABS: CpeTab[] = ['browse', 'search', 'cves'];

export function CpePage() {
  const [search] = useSearchParams();
  const navigate = useNavigate();
  const raw = search.get('tab') as CpeTab | null;
  const tab: CpeTab = raw && TABS.includes(raw) ? raw : 'browse';
  const q = search.get('q') || undefined;
  const cpe = search.get('cpe') || undefined;
  const go = (t: CpeTab) =>
    navigate(
      t === 'browse'
        ? paths.cpeBrowse()
        : t === 'search'
          ? paths.cpeSearch(q ?? '')
          : paths.cpeCves(cpe ?? ''),
    );

  return (
    <Page
      title="CPE"
      subtitle="The CPE dictionaries: browse vendors and products, search titles, and find the CVEs for a CPE."
    >
      <Tabs
        value={tab}
        onChange={(_, t: CpeTab) => go(t)}
        sx={{ mb: 2, borderBottom: 1, borderColor: 'divider' }}
      >
        <Tab value="browse" label="Browse" />
        <Tab value="search" label="Search" />
        <Tab value="cves" label="CVEs by CPE" />
      </Tabs>
      {tab === 'browse' && (
        <CpeBrowse
          vendor={search.get('vendor') || undefined}
          product={search.get('product') || undefined}
        />
      )}
      {tab === 'search' && <CpeSearch key={q} q={q} />}
      {tab === 'cves' && <CpeCves key={cpe} cpe={cpe} />}
    </Page>
  );
}
