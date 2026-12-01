import { Box, Paper, Typography } from '@mui/material';
import { callKey, useLatestCall } from '../sdk/callLog';
import { formatCall } from '../sdk/formatCall';
import { monoFont } from '../theme';

/**
 * The SDK call a screen makes, written as code, with the request it last made:
 * `GET /v1/cves/CVE-2024-3400 → 200 · 41 ms`.
 */
export function SdkCallCard({ label, params }: { label: string; params: Record<string, unknown> }) {
  const record = useLatestCall(callKey(label, params));
  const outcome = record
    ? `${record.method} ${record.url} → ${record.status ?? 'network error'} · ${record.durationMs} ms`
    : 'not called yet';
  return (
    <Paper variant="outlined" sx={{ p: 1.5, mb: 2 }} aria-label="SDK call">
      <Typography
        variant="overline"
        color="text.secondary"
        sx={{ display: 'block', lineHeight: 1.5 }}
      >
        SDK call
      </Typography>
      <Box
        component="code"
        sx={{ display: 'block', fontFamily: monoFont, fontSize: 14, overflowWrap: 'anywhere' }}
      >
        {formatCall(label, params)}
      </Box>
      <Box
        component="div"
        sx={{
          fontFamily: monoFont,
          fontSize: 13,
          mt: 0.5,
          color: record?.status && record.status < 400 ? 'success.main' : 'text.secondary',
          overflowWrap: 'anywhere',
        }}
      >
        {outcome}
      </Box>
    </Paper>
  );
}
