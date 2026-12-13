import { Box, CircularProgress } from '@mui/material';
import type { ReactNode } from 'react';
import type { SdkPaged } from '../query/useSdkInfiniteQuery';
import { EmptyState } from './EmptyState';
import { ErrorAlert } from './ErrorAlert';
import { LoadMore } from './LoadMore';
import { RawJson } from './RawJson';

/** The states of a cursor-paged call, its items, and "Load more". */
export function PagedResults<T>({
  paged,
  empty,
  children,
}: {
  paged: SdkPaged<T>;
  empty: string;
  children: (items: T[]) => ReactNode;
}) {
  if (paged.error && paged.items.length === 0) return <ErrorAlert error={paged.error} />;
  if (paged.isPending) {
    return (
      <Box sx={{ py: 3, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress size={28} />
      </Box>
    );
  }
  if (paged.items.length === 0) return <EmptyState message={empty} />;
  return (
    <>
      {children(paged.items)}
      {paged.error ? <ErrorAlert error={paged.error} /> : null}
      <LoadMore paged={paged as SdkPaged<unknown>} />
      <RawJson value={paged.pages} />
    </>
  );
}
