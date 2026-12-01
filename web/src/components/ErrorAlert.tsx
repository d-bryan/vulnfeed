import { Alert, AlertTitle, Box } from '@mui/material';
import { useEffect, useState } from 'react';
import { describeError, type UiError } from '../sdk/errors';
import { monoFont } from '../theme';

/** Shows a failed SDK call: the server's problem document, or why there was none. */
export function ErrorAlert({ error }: { error: unknown }) {
  const [ui, setUi] = useState<UiError | null>(null);
  useEffect(() => {
    let live = true;
    void describeError(error).then((d) => live && setUi(d));
    return () => {
      live = false;
    };
  }, [error]);

  if (!ui) return null;
  if (ui.kind === 'unreachable') {
    return (
      <Alert severity="error" sx={{ mb: 2 }}>
        <AlertTitle>The vulnfeed server could not be reached.</AlertTitle>
        The app proxies /v1 to {__VULNFEED_PROXY_TARGET__}; check that it is running.
        {ui.status !== undefined && ` (The proxy answered ${ui.status}.)`}
      </Alert>
    );
  }
  if (ui.kind === 'unknown') {
    return (
      <Alert severity="error" sx={{ mb: 2 }}>
        {ui.message}
      </Alert>
    );
  }
  const e = ui.error;
  return (
    <Alert severity={ui.status >= 500 ? 'error' : 'warning'} sx={{ mb: 2 }}>
      <AlertTitle>{`${ui.status} ${e?.title ?? ''}`.trim()}</AlertTitle>
      {e?.detail && <div>{e.detail}</div>}
      {e?.errors && e.errors.length > 0 && (
        <Box component="ul" sx={{ my: 0.5, pl: 2.5 }}>
          {e.errors.map((d, i) => (
            <li key={i}>{[d.location, d.message].filter(Boolean).join(': ')}</li>
          ))}
        </Box>
      )}
      {(e?.type || e?.instance) && (
        <Box sx={{ fontFamily: monoFont, fontSize: 12, mt: 0.5, opacity: 0.8 }}>
          {[e.type, e.instance].filter(Boolean).join(' · ')}
        </Box>
      )}
    </Alert>
  );
}
