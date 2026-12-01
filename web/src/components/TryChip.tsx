import { Chip } from '@mui/material';
import { Link as RouterLink } from 'react-router';

/** A one-click example that works with the README's data set. */
export function TryChip({ label, to }: { label: string; to: string }) {
  return (
    <Chip
      component={RouterLink}
      to={to}
      clickable
      size="small"
      variant="outlined"
      color="primary"
      label={`Try: ${label}`}
    />
  );
}
