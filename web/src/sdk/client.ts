import {
  Configuration,
  CpeApi,
  CveApi,
  MetaApi,
  MsrcApi,
  OvalApi,
} from '@d-bryan/vulnfeed-sdk-fetch';
import { createContext, useContext } from 'react';

/** One instance of each SDK API class. Every request the app makes goes through these. */
export interface Apis {
  metaApi: MetaApi;
  cveApi: CveApi;
  cpeApi: CpeApi;
  ovalApi: OvalApi;
  msrcApi: MsrcApi;
}

/**
 * basePath '' makes every request same-origin (/v1/...): vulnfeed has no CORS,
 * so whatever serves the app proxies /v1 to it.
 */
export function createApis(config = new Configuration({ basePath: '' })): Apis {
  return {
    metaApi: new MetaApi(config),
    cveApi: new CveApi(config),
    cpeApi: new CpeApi(config),
    ovalApi: new OvalApi(config),
    msrcApi: new MsrcApi(config),
  };
}

export const ApisContext = createContext<Apis>(createApis());

export function useApis(): Apis {
  return useContext(ApisContext);
}
