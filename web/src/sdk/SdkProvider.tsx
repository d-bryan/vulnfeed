import { useMemo, type ReactNode } from 'react';
import { ApisContext, createApis, type Apis } from './client';

/** Supplies the SDK API instances; tests pass instances built on a stub fetch. */
export function SdkProvider({ apis, children }: { apis?: Apis; children: ReactNode }) {
  const value = useMemo(() => apis ?? createApis(), [apis]);
  return <ApisContext.Provider value={value}>{children}</ApisContext.Provider>;
}
