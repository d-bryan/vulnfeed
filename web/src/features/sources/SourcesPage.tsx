import type { SourceStatus } from '@d-bryan/vulnfeed-sdk-fetch';
import {
  Chip,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  type ChipProps,
} from '@mui/material';
import { formatDateTime } from '../../components/dates';
import { EmptyState } from '../../components/EmptyState';
import { Page } from '../../components/Page';
import { QueryState } from '../../components/QueryState';
import { RawJson } from '../../components/RawJson';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { LIST_SOURCES, useSources } from './useSources';

const STATUS_COLOR: Record<string, ChipProps['color']> = {
  ok: 'success',
  stale: 'warning',
  unavailable: 'error',
  'never-loaded': 'default',
  disabled: 'default',
};

const SOURCE_ORDER = ['cve', 'cpe', 'oval', 'msrc'];

function order(a: SourceStatus, b: SourceStatus) {
  const rank = (s: string) => SOURCE_ORDER.indexOf(s) + 1 || 99;
  return (
    rank(a.source) - rank(b.source) ||
    (a.feed ?? '').localeCompare(b.feed ?? '') ||
    (a.release ?? '').localeCompare(b.release ?? '', undefined, { numeric: true })
  );
}

export function SourcesPage() {
  const sources = useSources();
  return (
    <Page
      title="Sources"
      subtitle="Every feed the server is configured with, and whether its data is fit to use. Data changes only when ingest runs."
    >
      <Stack direction="row" spacing={1} sx={{ mb: 2 }}>
        <TryChip
          label={`start the tour at ${examples.tourCveId}`}
          to={paths.cve(examples.tourCveId)}
        />
      </Stack>
      <SdkCallCard {...LIST_SOURCES} />
      <QueryState query={sources}>
        {(list) => {
          const items = [...(list.items ?? [])].sort(order);
          if (items.length === 0) {
            return <EmptyState message="No sources are configured on this server." />;
          }
          return (
            <>
              <TableContainer component={Paper} variant="outlined">
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Source</TableCell>
                      <TableCell>Feed / release</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell>Last success</TableCell>
                      <TableCell>Last attempt</TableCell>
                      <TableCell>Upstream version</TableCell>
                      <TableCell>Last error</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {items.map((s, i) => (
                      <TableRow key={`${s.source}-${s.feed}-${s.release}-${i}`}>
                        <TableCell>{s.source}</TableCell>
                        <TableCell>
                          {[s.feed, s.release].filter(Boolean).join(' ') || '—'}
                        </TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            label={s.status}
                            color={STATUS_COLOR[s.status] ?? 'default'}
                            variant={
                              s.status === 'ok' ||
                              s.status === 'stale' ||
                              s.status === 'unavailable'
                                ? 'filled'
                                : 'outlined'
                            }
                          />
                        </TableCell>
                        <TableCell>{formatDateTime(s.lastSuccessAt)}</TableCell>
                        <TableCell>{formatDateTime(s.lastAttemptAt)}</TableCell>
                        <TableCell sx={{ overflowWrap: 'anywhere' }}>
                          {s.upstreamVersion ?? '—'}
                        </TableCell>
                        <TableCell sx={{ color: 'error.main', overflowWrap: 'anywhere' }}>
                          {s.lastError ?? ''}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
              <RawJson value={list} />
            </>
          );
        }}
      </QueryState>
    </Page>
  );
}
