import { Paper, Typography } from '@mui/material';

/** A result that is genuinely empty: not an error, just nothing in the loaded data. */
export function EmptyState({ message }: { message: string }) {
  return (
    <Paper variant="outlined" sx={{ p: 2, mb: 2, borderStyle: 'dashed' }}>
      <Typography color="text.secondary">{message}</Typography>
    </Paper>
  );
}
