// Prints each CVE that matches a CPE name, with its NVD CVSS v3 base score.
// Usage: node main.ts <cpe name> (Node 24 runs TypeScript).
import {
  Configuration,
  CveApi,
  ResponseError,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { CveDetail } from '@d-bryan/vulnfeed-sdk-fetch';

/** The first CVSS v3 base score of the first NVD record, when there is one. */
function score(cve: CveDetail): number | undefined {
  return cve.nvd?.[0]?.cvss3?.[0]?.baseScore;
}

const cpe = process.argv[2];
if (process.argv.length !== 3) {
  console.error('usage: node main.ts <cpe name>');
  process.exit(2);
}
if (!cpe.startsWith('cpe:')) {
  console.log(`invalid CPE name: ${cpe}`);
  process.exit(1);
}

const basePath = process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
let cursor: string | undefined;
try {
  do {
    const page = await api.listCvesByCpe({ cpe, cursor });
    for (const cve of page.items ?? []) {
      const base = score(cve);
      console.log(base === undefined ? cve.cveId : `${cve.cveId} ${base}`);
    }
    cursor = page.nextCursor;
  } while (cursor);
} catch (e) {
  const status = e instanceof ResponseError ? e.response.status : e;
  console.error(`lookup failed: ${status}`);
  process.exit(1);
}
