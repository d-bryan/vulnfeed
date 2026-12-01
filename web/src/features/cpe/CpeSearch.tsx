import {
  Box,
  Button,
  Chip,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
} from '@mui/material';
import { useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router';
import { CpeLink } from '../../components/EntityLinks';
import { QueryState } from '../../components/QueryState';
import { RawJson } from '../../components/RawJson';
import { SdkCallCard } from '../../components/SdkCallCard';
import { TryChip } from '../../components/TryChip';
import { examples } from '../../examples';
import { paths } from '../../paths';
import { useSdkQuery } from '../../query/useSdkQuery';
import { useApis } from '../../sdk/client';

/** Title search over the CPE dictionary, best matches first. */
export function CpeSearch({ q }: { q?: string }) {
  const navigate = useNavigate();
  const [text, setText] = useState(q ?? '');
  const { cpeApi } = useApis();
  const params = { title: q ?? '', limit: 50 };
  const query = useSdkQuery(
    { api: cpeApi, label: 'CpeApi.searchCpes', params, run: (api) => api.searchCpes(params) },
    { enabled: !!q },
  );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (text.trim()) navigate(paths.cpeSearch(text.trim()));
  };
  return (
    <>
      <Box
        component="form"
        onSubmit={submit}
        sx={{ display: 'flex', gap: 1, mb: 1, flexWrap: 'wrap' }}
      >
        <TextField
          label="CPE title"
          size="small"
          value={text}
          onChange={(e) => setText(e.target.value)}
          sx={{ flex: '1 1 260px', maxWidth: 420 }}
        />
        <Button type="submit" variant="contained">
          Search
        </Button>
        <TryChip label={examples.cpeSearch} to={paths.cpeSearch(examples.cpeSearch)} />
      </Box>
      {q && (
        <>
          <SdkCallCard label="CpeApi.searchCpes" params={params} />
          <QueryState query={query}>
            {(result) => (
              <>
                {(result.matches ?? []).length === 0 ? (
                  <Box sx={{ color: 'text.secondary' }}>No CPE titles match “{q}”.</Box>
                ) : (
                  <TableContainer component={Paper} variant="outlined">
                    <Table size="small">
                      <TableHead>
                        <TableRow>
                          <TableCell>Score</TableCell>
                          <TableCell>Title</TableCell>
                          <TableCell>CPE (links to its CVEs)</TableCell>
                        </TableRow>
                      </TableHead>
                      <TableBody>
                        {(result.matches ?? []).map((m) => (
                          <TableRow key={m.uri}>
                            <TableCell>{m.score.toFixed(2)}</TableCell>
                            <TableCell>
                              {m.title}{' '}
                              {m.deprecated && (
                                <Chip size="small" label="deprecated" variant="outlined" />
                              )}
                            </TableCell>
                            <TableCell>
                              <CpeLink uri={m.uri} label={m.formattedString} />
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </TableContainer>
                )}
                <RawJson value={result} />
              </>
            )}
          </QueryState>
        </>
      )}
    </>
  );
}
