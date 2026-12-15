import { Configuration } from '@d-bryan/vulnfeed-sdk-fetch';
import { CssBaseline, ThemeProvider } from '@mui/material';
import { QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import App from '../src/App';
import { createApis } from '../src/sdk/client';
import { SdkProvider } from '../src/sdk/SdkProvider';
import { testQueryClient } from '../src/test/queryWrapper';
import { theme } from '../src/theme';

/** The client's nginx, which test/stack.sh publishes and exports. */
export function clientUrl(): string {
  const url = import.meta.env.VULNFEED_CLIENT_URL;
  if (!url) {
    throw new Error(
      'VULNFEED_CLIENT_URL is not set: the integration suite needs the stack. Run `make -C web test-integration`, or run the suite inside web/test/stack.sh.',
    );
  }
  return String(url).replace(/\/+$/, '');
}

// One line for each request that did not succeed; the setup file fails the
// test when there is any. A page can turn a failed request into a message that
// still holds the text a test looks for, so the test checks this record too.
const failures: string[] = [];
let allowed: number[] = [];

export function requestFailures(): string[] {
  return failures;
}

/** The real fetch, recording every request that fails. */
const checkedFetch: typeof fetch = async (input, init) => {
  const what = `${init?.method ?? 'GET'} ${String(input)}`;
  let response: Response;
  try {
    response = await fetch(input, init);
  } catch (e) {
    failures.push(`${what} failed: ${String(e)}`);
    throw e;
  }
  if (!response.ok && !allowed.includes(response.status)) {
    failures.push(`${what} answered ${response.status}`);
  }
  return response;
};

/**
 * Renders the whole app at `route` with the providers of src/test/render.tsx,
 * on real SDK APIs whose requests go to the stack's nginx. `allow` lists the
 * non-2xx statuses the test expects, such as the 404 of a CVE that is not there.
 */
export function renderAt(route: string, { allow = [] }: { allow?: number[] } = {}) {
  failures.length = 0;
  allowed = allow;
  const apis = createApis(new Configuration({ basePath: clientUrl(), fetchApi: checkedFetch }));
  return render(
    <QueryClientProvider client={testQueryClient()}>
      <SdkProvider apis={apis}>
        <ThemeProvider theme={theme}>
          <CssBaseline />
          <MemoryRouter initialEntries={[route]}>
            <App />
          </MemoryRouter>
        </ThemeProvider>
      </SdkProvider>
    </QueryClientProvider>,
  );
}
