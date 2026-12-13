import { CssBaseline, ThemeProvider } from '@mui/material';
import { QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { MemoryRouter } from 'react-router';
import { SdkProvider } from '../sdk/SdkProvider';
import { theme } from '../theme';
import { json } from './fixtures';
import { stubApis, testQueryClient } from './queryWrapper';

type FetchMock = ReturnType<typeof vi.fn<typeof fetch>>;

/**
 * Renders `ui` with every provider the app has: React Query (no retries), the
 * SDK APIs on a stub fetch, the theme and a memory router at `route`. The
 * default stub answers every request with `{ items: [] }`.
 */
export function renderWithProviders(
  ui: ReactElement,
  { route = '/', fetchApi }: { route?: string; fetchApi?: FetchMock } = {},
) {
  const fetchMock: FetchMock = fetchApi ?? vi.fn<typeof fetch>(async () => json({ items: [] }));
  const result = render(
    <QueryClientProvider client={testQueryClient()}>
      <SdkProvider apis={stubApis(fetchMock)}>
        <ThemeProvider theme={theme}>
          <CssBaseline />
          <MemoryRouter initialEntries={[route]}>{ui}</MemoryRouter>
        </ThemeProvider>
      </SdkProvider>
    </QueryClientProvider>,
  );
  return { ...result, fetchApi: fetchMock };
}

/** The URLs the stub fetch was called with, in order. */
export function requestedUrls(fetchApi: FetchMock): string[] {
  return fetchApi.mock.calls.map((c) => String(c[0]));
}
