import { Box, Tooltip } from '@mui/material';
import { GENERATOR_VERSION, SDK_VERSION, SERVER_TAG, SPEC_SHA256 } from '../sdk/versions';
import { monoFont } from '../theme';

/** The contract the SDK was generated from, from the SDK's own constants. */
export function VersionFooter() {
  return (
    <Box
      component="footer"
      sx={{
        px: 2,
        py: 1,
        borderTop: 1,
        borderColor: 'divider',
        color: 'text.secondary',
        fontFamily: monoFont,
        fontSize: 12,
      }}
    >
      SDK {SDK_VERSION} · server {SERVER_TAG} ·{' '}
      <Tooltip title={`OpenAPI 3.0 SHA-256 ${SPEC_SHA256}`}>
        <span>spec {SPEC_SHA256.slice(0, 8)}…</span>
      </Tooltip>{' '}
      · openapi-generator {GENERATOR_VERSION}
    </Box>
  );
}
