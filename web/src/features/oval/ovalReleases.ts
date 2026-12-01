import type { SourceList } from '@d-bryan/vulnfeed-sdk-fetch';

export interface OvalRelease {
  family: string;
  release: string;
  /** Data has been loaded (status ok or stale); an enabled release may not have been yet. */
  loaded: boolean;
}

/** The OVAL family/release pairs this server has enabled, from listSources. */
export function ovalReleases(list: SourceList | null | undefined): OvalRelease[] {
  return (list?.items ?? [])
    .filter((s) => s.source === 'oval' && s.enabled && s.feed && s.release)
    .map((s) => ({
      family: s.feed!,
      release: s.release!,
      loaded: s.status === 'ok' || s.status === 'stale',
    }))
    .sort(
      (a, b) =>
        a.family.localeCompare(b.family) ||
        a.release.localeCompare(b.release, undefined, { numeric: true }),
    );
}

/** The release to default to: the first with data loaded, else the first enabled. */
export function preferredOvalRelease(releases: OvalRelease[]): OvalRelease | undefined {
  return releases.find((r) => r.loaded) ?? releases[0];
}
