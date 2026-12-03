// Builds the client from VULNFEED_URL (default http://127.0.0.1:8080) and checks the server answers.
import { Configuration, MetaApi } from '@d-bryan/vulnfeed-sdk-fetch';

const basePath = process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
export const meta = new MetaApi(new Configuration({ basePath }));

await meta.listSources();
console.log(`vulnfeed answers at ${basePath}`);
