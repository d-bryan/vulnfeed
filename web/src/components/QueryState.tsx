import { Box, CircularProgress } from '@mui/material';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { EmptyState } from './EmptyState';
import { ErrorAlert } from './ErrorAlert';

/** The four states of one SDK call: loading, failed, empty (null), or its data. */
export function QueryState<T>({
  query,
  empty = 'Nothing found.',
  children,
}: {
  query: UseQueryResult<T | null>;
  empty?: string;
  children: (data: T) => ReactNode;
}) {
  if (query.isError) return <ErrorAlert error={query.error} />;
  if (query.isPending) {
    return (
      <Box sx={{ py: 3, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress size={28} />
      </Box>
    );
  }
  if (query.data === null || query.data === undefined) return <EmptyState message={empty} />;
  return <>{children(query.data)}</>;
}
