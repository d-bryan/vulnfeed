import { Box, Button, Collapse } from '@mui/material';
import { useState } from 'react';
import { monoFont } from '../theme';

/** The typed model the SDK returned, as JSON, behind a toggle. */
export function RawJson({ value }: { value: unknown }) {
  const [open, setOpen] = useState(false);
  return (
    <Box sx={{ mt: 1 }}>
      <Button size="small" onClick={() => setOpen((o) => !o)} aria-expanded={open}>
        Raw JSON
      </Button>
      <Collapse in={open} unmountOnExit>
        <Box
          component="pre"
          sx={{
            fontFamily: monoFont,
            fontSize: 12,
            p: 1.5,
            m: 0,
            mt: 0.5,
            borderRadius: 1,
            bgcolor: 'action.hover',
            overflow: 'auto',
            maxHeight: 480,
          }}
        >
          {JSON.stringify(value, null, 2)}
        </Box>
      </Collapse>
    </Box>
  );
}
