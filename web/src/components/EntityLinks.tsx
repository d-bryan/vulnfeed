import { Link } from '@mui/material';
import { Link as RouterLink } from 'react-router';
import { paths } from '../paths';
import { monoFont } from '../theme';

const mono = { fontFamily: monoFont, fontSize: '0.9em' };

export function CveLink({ cveId }: { cveId: string }) {
  return (
    <Link component={RouterLink} to={paths.cve(cveId)} sx={mono}>
      {cveId}
    </Link>
  );
}

export function KbLink({ kbId }: { kbId: string }) {
  return (
    <Link component={RouterLink} to={paths.kb(kbId)} sx={mono}>
      KB{kbId}
    </Link>
  );
}

/** Links a CPE 2.2 URI to the CVEs matching it. */
export function CpeLink({ uri, label }: { uri: string; label?: string }) {
  return (
    <Link component={RouterLink} to={paths.cpeCves(uri)} sx={{ ...mono, overflowWrap: 'anywhere' }}>
      {label ?? uri}
    </Link>
  );
}
