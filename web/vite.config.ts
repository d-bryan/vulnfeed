import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';
import { configDefaults } from 'vitest/config';

// Where /v1 is proxied to. The browser never talks to vulnfeed directly: the
// server has no CORS, so the app calls same-origin /v1 and this proxy (or nginx
// in the compose stack) forwards it. changeOrigin sets Host to the target's
// 127.0.0.1:<port>, which passes vulnfeed's Host check.
const proxyTarget = process.env.VULNFEED_URL ?? 'http://127.0.0.1:18080';
const proxy = { '/v1': { target: proxyTarget, changeOrigin: true } };

export default defineConfig({
  plugins: [react()],
  define: { __VULNFEED_PROXY_TARGET__: JSON.stringify(proxyTarget) },
  server: { proxy },
  preview: { proxy },
  build: {
    rolldownOptions: {
      output: {
        // Libraries every screen needs get their own chunks, so the entry chunk
        // stays small and a change to the app doesn't re-download them. The MUI
        // group takes only what the entry loads ($initial): components only
        // some screens use (TextField, Tabs) stay in those screens' lazy chunks.
        codeSplitting: {
          groups: [
            {
              name: 'react',
              test: /node_modules[\\/](react|react-dom|scheduler|react-router)[\\/]/,
            },
            { name: 'tanstack-query', test: /node_modules[\\/]@tanstack[\\/]/ },
            {
              name: 'vulnfeed-sdk',
              // The SDK is a workspace link: Vite resolves it to its real path
              // (sdk/typescript-fetch/), so match both that and a node_modules copy.
              test: /node_modules[\\/]@d-bryan[\\/]vulnfeed-sdk-fetch[\\/]|[\\/]sdk[\\/]typescript-fetch[\\/]/,
            },
            {
              name: 'mui',
              test: /node_modules[\\/](@mui|@emotion|@popperjs|stylis|react-is)[\\/]/,
              tags: ['$initial'],
            },
          ],
        },
      },
    },
  },
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['src/test/setup.ts'],
    // Worktrees made under .claude/worktrees/ (and links to sibling repos there)
    // hold their own copy of the tests, or another repo's; vitest 5 excludes only
    // node_modules and .git by default, so it would run them all.
    // integration/ needs a running stack; make test-integration runs it.
    exclude: [...configDefaults.exclude, '.claude/**', 'integration/**'],
    // Same two forms as the vulnfeed-sdk chunk above.
    server: { deps: { inline: [/vulnfeed-sdk-fetch|[\\/]sdk[\\/]typescript-fetch[\\/]/] } },
  },
});
