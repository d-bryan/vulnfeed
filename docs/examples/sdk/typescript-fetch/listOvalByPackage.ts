// Prints the first Debian 12 definition for openssl, and the next cursor.
import { Configuration, OvalApi } from '@d-bryan/vulnfeed-sdk-fetch';

const basePath = process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new OvalApi(new Configuration({ basePath }));
const page = await api.listOvalByPackage({
  family: 'debian',
  release: '12',
  name: 'openssl',
  limit: 5,
});
console.log(page.items?.[0]?.definitionId, page.nextCursor);
