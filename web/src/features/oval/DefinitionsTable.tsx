import type { OvalDefinition } from '@d-bryan/vulnfeed-sdk-fetch';
import {
  Box,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from '@mui/material';
import { CveLink } from '../../components/EntityLinks';
import { monoFont } from '../../theme';

/**
 * OVAL definitions: what each fixes, in which package versions, for which CVEs.
 * With `packageName`, only that package's rows are shown (version comparison
 * is left to the client, as the API says).
 */
export function DefinitionsTable({
  defs,
  packageName,
}: {
  defs: OvalDefinition[];
  packageName?: string;
}) {
  return (
    <TableContainer component={Paper} variant="outlined">
      <Table size="small">
        <TableHead>
          <TableRow>
            <TableCell>Definition</TableCell>
            <TableCell>Fixed in</TableCell>
            <TableCell>Severity</TableCell>
            <TableCell>CVEs</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {defs.map((d) => {
            const pkgs = (d.affectedPackages ?? []).filter(
              (p) => !packageName || p.name === packageName,
            );
            return (
              <TableRow key={d.definitionId} sx={{ verticalAlign: 'top' }}>
                <TableCell>
                  <Typography variant="body2">{d.title ?? d.definitionId}</Typography>
                  <Typography
                    variant="caption"
                    color="text.secondary"
                    sx={{ fontFamily: monoFont }}
                  >
                    {d.definitionId}
                  </Typography>
                </TableCell>
                <TableCell sx={{ fontFamily: monoFont, fontSize: 13 }}>
                  {pkgs.slice(0, 12).map((p, i) => (
                    <Box key={i}>
                      {p.notFixedYet
                        ? `${p.name} not fixed yet`
                        : `${p.name} ${p.version ?? ''}`.trim()}
                      {p.arch ? ` (${p.arch})` : ''}
                    </Box>
                  ))}
                  {pkgs.length > 12 && <Box>…and {pkgs.length - 12} more</Box>}
                </TableCell>
                <TableCell>{d.advisory?.severity ?? '—'}</TableCell>
                <TableCell>
                  <Stack direction="row" spacing={1.5} useFlexGap sx={{ flexWrap: 'wrap' }}>
                    {(d.advisory?.cves ?? []).map((c) => (
                      <CveLink key={c.cveId} cveId={c.cveId} />
                    ))}
                  </Stack>
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
