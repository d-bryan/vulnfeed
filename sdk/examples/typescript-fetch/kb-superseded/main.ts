// Prints whether a Microsoft KB is superseded and, if so, the newest KB that
// supersedes it. Usage: node main.ts <KB number> (Node 24 runs TypeScript).
import { Configuration, MsrcApi } from '@d-bryan/vulnfeed-sdk-fetch';

const kb = process.argv[2];
if (process.argv.length !== 3) {
  console.error('usage: node main.ts <KB number, digits only>');
  process.exit(2);
}
if (!/^[0-9]+$/.test(kb)) {
  console.log(`invalid KB: ${kb}`);
  process.exit(1);
}
const api = new MsrcApi(new Configuration({ basePath: process.env.VULNFEED_URL || 'http://127.0.0.1:8080' }));
let ids: string[] = [];
try {
  ids = (await api.getKbSupersedence({ kbId: kb })).supersededBy.kbIds ?? [];
} catch (e) {
  const status = (e as { response?: Response }).response?.status;
  if (status !== 404) {
    // 404: nothing supersedes it
    console.error(`lookup failed: ${status ?? e}`);
    process.exit(1);
  }
}
const newest = ids.reduce((a, b) => (Number(b) > Number(a) ? b : a), '');
console.log(newest ? `KB${kb} is superseded; newest replacement: KB${newest}` : `KB${kb} is current`);
