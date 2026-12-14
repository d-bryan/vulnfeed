import type { CveDetail, CveReference } from '@d-bryan/vulnfeed-sdk-fetch';
import { Box, Link, Paper, Stack, Tab, Tabs, Typography } from '@mui/material';
import { useState } from 'react';
import { formatDate } from '../../components/dates';
import { RawJson } from '../../components/RawJson';
import { CVE_SOURCE_NAMES, CVE_SOURCES, type CveSource } from './summarizeCve';

type AnyRecord = Record<string, unknown> & { references?: CveReference[] | null };

/** The obvious fields of any feed's record; Raw JSON covers the rest. */
function describe(r: AnyRecord): { heading?: string; text?: string; dates: [string, Date][] } {
  const str = (k: string) => (typeof r[k] === 'string' ? (r[k] as string) : undefined);
  const descs = r.descriptions;
  let text: string | undefined;
  if (Array.isArray(descs)) {
    const d = descs.find(
      (x) => typeof x === 'string' || !x?.lang || String(x.lang).startsWith('en'),
    );
    text = typeof d === 'string' ? d : d?.value;
  } else if (typeof descs === 'string') {
    text = descs;
  }
  if (!text && Array.isArray(r.containers)) {
    const c = (r.containers as { descriptions?: { lang?: string; value: string }[] | null }[])[0];
    text = c?.descriptions?.find((x) => !x.lang || x.lang.startsWith('en'))?.value;
  }
  text ??= str('summary') ?? str('description');
  const heading = [str('advisoryId') ?? str('euvdId') ?? str('jvnId'), str('title')]
    .filter(Boolean)
    .join(' · ');
  const dateKeys: [string, string][] = [
    ['publishedDate', 'Published'],
    ['datePublished', 'Published'],
    ['datePublic', 'Public'],
    ['firstPublished', 'Published'],
    ['lastModifiedDate', 'Modified'],
    ['dateUpdated', 'Updated'],
    ['lastUpdated', 'Updated'],
  ];
  const dates = dateKeys
    .filter(([k]) => r[k] instanceof Date)
    .map(([k, label]) => [label, r[k] as Date] as [string, Date]);
  return { heading: heading || undefined, text, dates };
}

function RecordView({ record }: { record: AnyRecord }) {
  const { heading, text, dates } = describe(record);
  const refs = record.references ?? [];
  return (
    <Paper variant="outlined" sx={{ p: 2, mb: 1.5 }}>
      {heading && (
        <Typography variant="h3" sx={{ mb: 0.5 }}>
          {heading}
        </Typography>
      )}
      {dates.length > 0 && (
        <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
          {dates.map(([label, d]) => `${label} ${formatDate(d)}`).join(' · ')}
        </Typography>
      )}
      {text && <Typography sx={{ mb: 1, whiteSpace: 'pre-line' }}>{text}</Typography>}
      {refs.length > 0 && (
        <Box component="ul" sx={{ pl: 2.5, my: 0.5 }}>
          {refs.slice(0, 8).map((ref, i) => (
            <li key={i}>
              <Link
                href={ref.link}
                target="_blank"
                rel="noreferrer"
                sx={{ overflowWrap: 'anywhere' }}
              >
                {ref.name || ref.link}
              </Link>
            </li>
          ))}
          {refs.length > 8 && <li>…and {refs.length - 8} more (see Raw JSON)</li>}
        </Box>
      )}
      <RawJson value={record} />
    </Paper>
  );
}

/** One tab per feed that has a record for the CVE. */
export function CveSourceTabs({ detail }: { detail: CveDetail }) {
  const present = CVE_SOURCES.filter((s) => (detail[s]?.length ?? 0) > 0);
  const [tab, setTab] = useState<CveSource | undefined>(undefined);
  const current = tab && present.includes(tab) ? tab : present[0];
  if (!current) return null;
  const records = (detail[current] ?? []) as unknown as AnyRecord[];
  return (
    <Box>
      <Tabs
        value={current}
        onChange={(_, v: CveSource) => setTab(v)}
        variant="scrollable"
        allowScrollButtonsMobile
        sx={{ mb: 2, borderBottom: 1, borderColor: 'divider' }}
      >
        {present.map((s) => (
          <Tab key={s} value={s} label={CVE_SOURCE_NAMES[s]} />
        ))}
      </Tabs>
      <Stack>
        {records.map((r, i) => (
          <RecordView key={i} record={r} />
        ))}
      </Stack>
    </Box>
  );
}
