// Prints whether a Microsoft KB is superseded and, if so, the newest KB that
// supersedes it, with the Angular SDK outside a component tree.
// Usage: node main.ts <KB number> (Node 24 runs TypeScript).
import '@angular/compiler';
import { enableProdMode, provideZonelessChangeDetection } from '@angular/core';
import { HttpErrorResponse, provideHttpClient, withFetch } from '@angular/common/http';
import { createApplication } from '@angular/platform-browser';
import { firstValueFrom } from 'rxjs';
import { BASE_PATH, MsrcService } from '@d-bryan/vulnfeed-sdk-angular';

const kb = process.argv[2];
if (process.argv.length !== 3) {
  console.error('usage: node main.ts <KB number, digits only>');
  process.exit(2);
}
if (!/^[0-9]+$/.test(kb)) {
  console.log(`invalid KB: ${kb}`);
  process.exit(1);
}
enableProdMode(); // no browser here: skip the development-mode checks that read the DOM
const app = await createApplication({
  providers: [provideZonelessChangeDetection(), provideHttpClient(withFetch()), { provide: BASE_PATH, useValue: process.env.VULNFEED_URL || 'http://127.0.0.1:8080' }],
});
let ids: string[] = [];
try {
  ids = (await firstValueFrom(app.injector.get(MsrcService).getKbSupersedence(kb))).supersededBy.kbIds ?? [];
} catch (e) {
  if (!(e instanceof HttpErrorResponse) || e.status !== 404) {
    // 404: nothing supersedes it
    console.error(`lookup failed: ${e instanceof HttpErrorResponse ? e.status : e}`);
    process.exit(1);
  }
}
const newest = ids.reduce((a, b) => (Number(b) > Number(a) ? b : a), '');
console.log(newest ? `KB${kb} is superseded; newest replacement: KB${newest}` : `KB${kb} is current`);
app.destroy();
