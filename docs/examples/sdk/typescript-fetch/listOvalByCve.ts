// Prints how many Debian 12 definitions name one CVE.
import {
  Configuration,
  OvalApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new OvalApi(new Configuration({ basePath }));
const res = await api.listOvalByCve({
  family: 'debian',
  release: '12',
  cveId: 'CVE-2024-6387',
});
console.log(res.definitions?.length ?? 0);
