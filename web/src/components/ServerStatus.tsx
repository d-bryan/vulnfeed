import { Box, Tooltip } from '@mui/material';
import { useEffect, useState } from 'react';
import { useSources } from '../features/sources/useSources';
import { describeError } from '../sdk/errors';

type State = 'checking' | 'reachable' | 'error' | 'unreachable';

const COLORS: Record<State, string> = {
  checking: 'text.disabled',
  reachable: 'success.main',
  error: 'warning.main',
  unreachable: 'error.main',
};

const TIPS: Record<State, string> = {
  checking: 'Checking the vulnfeed server…',
  reachable: 'vulnfeed answered listSources',
  error: 'vulnfeed answered listSources with an error',
  unreachable: `vulnfeed could not be reached through the /v1 proxy (${__VULNFEED_PROXY_TARGET__})`,
};

/** A dot in the app bar: whether listSources reached the server. */
export function ServerStatus() {
  const sources = useSources();
  const [failure, setFailure] = useState<State | null>(null);
  useEffect(() => {
    if (!sources.isError) return;
    let live = true;
    void describeError(sources.error).then(
      (d) => live && setFailure(d.kind === 'unreachable' ? 'unreachable' : 'error'),
    );
    return () => {
      live = false;
    };
  }, [sources.isError, sources.error]);

  const state: State = sources.isSuccess
    ? 'reachable'
    : sources.isError
      ? (failure ?? 'checking')
      : 'checking';
  return (
    <Tooltip title={TIPS[state]}>
      <Box
        role="status"
        aria-label={`vulnfeed server: ${state}`}
        sx={{ display: 'flex', alignItems: 'center', gap: 1, fontSize: 14 }}
      >
        <Box sx={{ width: 10, height: 10, borderRadius: '50%', bgcolor: COLORS[state] }} />
        <Box sx={{ display: { xs: 'none', sm: 'block' } }}>server</Box>
      </Box>
    </Tooltip>
  );
}
