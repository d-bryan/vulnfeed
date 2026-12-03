// Prints the first Debian 12 advisory ID, and the next cursor.
import {
  Configuration,
  OvalApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new OvalApi(new Configuration({ basePath }));
const page = await api.listOvalAdvisories({
  family: 'debian',
  release: '12',
  limit: 5,
});
console.log(page.items?.[0]?.advisoryId, page.nextCursor);
