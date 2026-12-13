// Prints each CVE that matches a CPE name, with its NVD CVSS v3
// base score. Usage: node main.ts <cpe name> (Node 24 runs
// TypeScript).
import {
  Configuration,
  CveApi,
  ResponseError,
} from '@d-bryan/vulnfeed-sdk-fetch';
import type { CveDetail } from '@d-bryan/vulnfeed-sdk-fetch';

/** A CVE ID, then its first NVD CVSS v3 score if it has one. */
function line(cve: CveDetail): string {
  const base = cve.nvd?.[0]?.cvss3?.[0]?.baseScore;
  return base === undefined ? cve.cveId : `${cve.cveId} ${base}`;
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

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
let cursor: string | undefined;
try {
  do {
    // Each page gets 10 seconds.
    const page = await api.listCvesByCpe(
      { cpe, cursor },
      { signal: AbortSignal.timeout(10_000) },
    );
    for (const cve of page.items ?? []) {
      console.log(line(cve));
    }
    cursor = page.nextCursor;
  } while (cursor);
} catch (e) {
  const why =
    e instanceof ResponseError ? e.response.status : String(e);
  console.error(`lookup failed: ${why}`);
  process.exit(1);
}
