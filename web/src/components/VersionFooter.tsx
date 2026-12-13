import { Box, Link, Tooltip } from '@mui/material';
import { serverTagTarget } from '../sdk/serverTagTarget';
import { GENERATOR_VERSION, SDK_VERSION, SERVER_TAG, SPEC_SHA256 } from '../sdk/versions';
import { monoFont } from '../theme';

/** The server version, linked to its release or commit when the text says which. */
export function ServerTag({ tag }: { tag: string }) {
  const target = serverTagTarget(tag);
  if (!target) return <>{tag}</>;
  return (
    // title, not a Tooltip: MUI's Tooltip replaces the link's accessible name
    // with its text, and the name should stay the version the page shows.
    <Link href={target.url} target="_blank" rel="noreferrer" color="inherit" title={target.title}>
      {tag}
    </Link>
  );
}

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
      SDK {SDK_VERSION} · server <ServerTag tag={SERVER_TAG} /> ·{' '}
      <Tooltip title={`OpenAPI 3.0 SHA-256 ${SPEC_SHA256}`}>
        <span>spec {SPEC_SHA256.slice(0, 8)}…</span>
      </Tooltip>{' '}
      · openapi-generator {GENERATOR_VERSION}
    </Box>
  );
}
