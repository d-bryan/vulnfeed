// Prints the first CPE vendor on a page of five, and the next cursor.
import { Configuration, CpeApi } from '@d-bryan/vulnfeed-sdk-fetch';

const basePath = process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CpeApi(new Configuration({ basePath }));
const page = await api.listCpeVendorProducts({ limit: 5 });
console.log(page.items?.[0]?.vendor, page.nextCursor);
