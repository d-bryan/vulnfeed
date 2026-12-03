// Prints the first vendor and product pair and the next cursor.
import {
  Configuration,
  CpeApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CpeApi(new Configuration({ basePath }));
const page = await api.listCpeVendorProducts({ limit: 5 });
const first = page.items?.[0];
console.log(first?.vendor, first?.product, page.nextCursor);
