import type { KbSupersedence } from '@d-bryan/vulnfeed-sdk-fetch';
import { Box, Chip, Paper, Typography } from '@mui/material';
import { KbLink } from '../../components/EntityLinks';
import { RawJson } from '../../components/RawJson';
import { newestKb } from './kb';

/** Every KB that supersedes one KB, directly or through others; the newest marked. */
export function KbSupersedenceView({ data }: { data: KbSupersedence }) {
  const ids = data.supersededBy.kbIds ?? [];
  const newest = newestKb(ids);
  return (
    <>
      <Paper variant="outlined" sx={{ p: 2, mb: 1 }}>
        <Typography sx={{ mb: 1 }}>
          KB{data.kbId} is superseded by {ids.length} update{ids.length === 1 ? '' : 's'}.
          {newest && <> The newest is KB{newest}.</>}
        </Typography>
        <Box
          sx={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fill, minmax(150px, 1fr))',
            gap: 0.75,
          }}
        >
          {ids.map((id) => (
            <Box key={id} sx={{ display: 'flex', gap: 1, alignItems: 'center' }}>
              <KbLink kbId={id} />
              {id === newest && <Chip size="small" color="success" label="newest" />}
            </Box>
          ))}
        </Box>
      </Paper>
      <Typography variant="body2" color="text.secondary">
        The server returns every superseding KB, directly or through others. Each link shows that
        KB's own supersedence.
      </Typography>
      <RawJson value={data} />
    </>
  );
}
