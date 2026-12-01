import { Box, Button, CircularProgress } from '@mui/material';
import type { SdkPaged } from '../query/useSdkInfiniteQuery';

/** Loads the next cursor page while the server says there is one. */
export function LoadMore({ paged }: { paged: SdkPaged<unknown> }) {
  if (!paged.hasNextPage) return null;
  return (
    <Box sx={{ my: 2 }}>
      <Button
        variant="outlined"
        onClick={() => paged.fetchNextPage()}
        disabled={paged.isFetchingNextPage}
        startIcon={paged.isFetchingNextPage ? <CircularProgress size={16} /> : undefined}
      >
        Load more
      </Button>
    </Box>
  );
}
