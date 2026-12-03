// Prints the first CVE ID matching PAN-OS, and the next cursor.
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
const page = await api.listCvesByCpe({
  cpe: 'cpe:/a:paloaltonetworks:pan-os',
  limit: 1,
});
console.log(page.items?.[0]?.cveId, page.nextCursor);
