// Prints how many of two CVE IDs the server knows.
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
const batch = await api.getCvesBatch({
  cveBatchRequest: { cveIds: ['CVE-2024-3400', 'CVE-2024-3094'] },
});
console.log(batch.cves?.length ?? 0);
