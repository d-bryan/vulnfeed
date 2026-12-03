// Prints the URI of the best match for a title.
import {
  Configuration,
  CpeApi,
} from '@d-bryan/vulnfeed-sdk-fetch';

const basePath =
  process.env.VULNFEED_URL || 'http://127.0.0.1:8080';
const api = new CpeApi(new Configuration({ basePath }));
const result = await api.searchCpes({
  title: 'Go Programming Language',
  limit: 3,
});
console.log(result.matches?.[0]?.uri);
