import type { SourceList } from '@d-bryan/vulnfeed-sdk-fetch';

export interface OvalRelease {
  family: string;
  release: string;
}

/** The OVAL family/release pairs this server has enabled, from listSources. */
export function ovalReleases(list: SourceList | null | undefined): OvalRelease[] {
  return (list?.items ?? [])
    .filter((s) => s.source === 'oval' && s.enabled && s.feed && s.release)
    .map((s) => ({ family: s.feed!, release: s.release! }))
    .sort(
      (a, b) =>
        a.family.localeCompare(b.family) ||
        a.release.localeCompare(b.release, undefined, { numeric: true }),
    );
}
