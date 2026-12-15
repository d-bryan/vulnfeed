import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// The integration suite: real pages in jsdom, their requests going through the
// client's nginx to a real server. `make test-integration` runs it inside
// test/stack.sh, which exports VULNFEED_CLIENT_URL. The unit run (vite.config.ts)
// excludes integration/.
export default defineConfig({
  plugins: [react()],
  // Shown in the app's "could not be reached" message, which a failed request renders.
  define: { __VULNFEED_PROXY_TARGET__: JSON.stringify(process.env.VULNFEED_CLIENT_URL ?? '') },
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['integration/setup.tsx'],
    include: ['integration/**/*.test.{ts,tsx}'],
    // A page waits up to 10 s for the server's answer (findByText), and a test
    // makes more than one of those waits at most; the default 5 s would cut it.
    testTimeout: 30_000,
    // Same form as vite.config.ts: the SDK is a workspace link.
    server: { deps: { inline: [/vulnfeed-sdk-fetch|[\\/]sdk[\\/]typescript-fetch[\\/]/] } },
  },
});
