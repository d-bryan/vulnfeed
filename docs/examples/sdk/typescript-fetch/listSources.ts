// Prints how many sources the server reports.
import { Configuration, MetaApi } from '@d-bryan/vulnfeed-sdk-fetch';

const api = new MetaApi(new Configuration({ basePath: process.env.VULNFEED_URL || 'http://127.0.0.1:8080' }));
const sources = await api.listSources();
console.log(sources.items?.length ?? 0);
