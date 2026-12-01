/// <reference types="vitest/config" />
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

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
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['src/test/setup.ts'],
    server: { deps: { inline: [/vulnfeed-sdk-fetch/] } },
  },
});
