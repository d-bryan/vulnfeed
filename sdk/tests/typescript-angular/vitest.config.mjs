import { defineConfig } from 'vitest/config';

// The SDK is linked from its build folder, which has its own node_modules; resolve
// Angular and rxjs once, from this project, or two Angular copies give NG0203
// (docs/m0-findings.md section 8a).
export default defineConfig({
  resolve: {
    dedupe: ['@angular/core', '@angular/common', '@angular/platform-browser', 'rxjs'],
  },
  test: {
    environment: 'node',
    server: { deps: { inline: [/@d-bryan\/vulnfeed-sdk-angular/] } },
  },
});
