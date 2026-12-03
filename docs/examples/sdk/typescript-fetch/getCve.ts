// Prints how many NVD records the server holds for one CVE.
import {
  Configuration,
  CveApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
const cve = await api.getCve({ cveId: 'CVE-2024-3400' });
console.log(cve.nvd?.length ?? 0);
