// Prints the first Cisco advisory ID on a page of five, and the next cursor.
import { Configuration, CveApi } from '@d-bryan/vulnfeed-sdk-fetch';

const basePath = process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CveApi(new Configuration({ basePath }));
const page = await api.listCveAdvisories({ feed: 'cisco', limit: 5 });
console.log(page.items?.[0]?.advisoryId, page.nextCursor);
