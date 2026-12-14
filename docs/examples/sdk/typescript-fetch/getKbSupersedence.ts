// Prints how many updates supersede one KB.
import {
  Configuration,
  MsrcApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new MsrcApi(new Configuration({ basePath }));
const kb = await api.getKbSupersedence({ kbId: '4503327' });
console.log(kb.supersededBy.kbIds?.length ?? 0);
