/** URL builders for every screen, so cross-links and "Try" chips agree on one scheme. */

type Query = Record<string, string | undefined>;

function withQuery(path: string, query: Query): string {
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) if (v !== undefined && v !== '') qs.set(k, v);
  const s = qs.toString();
  return s ? `${path}?${s}` : path;
}

export type OvalTab = 'package' | 'cve' | 'advisories';
export type CpeTab = 'browse' | 'search' | 'cves';
export type MsrcTab = 'vuln' | 'kb';

export const paths = {
  sources: () => '/',
  cve: (cveId: string) => `/cves/${encodeURIComponent(cveId)}`,
  cveBatch: (ids: string[]) => withQuery('/cves/batch', { ids: ids.join(',') }),
  cveBrowse: (cpe?: string) => withQuery('/cves/browse', { cpe }),
  cveAdvisories: (feed: string) => `/cves/advisories/${encodeURIComponent(feed)}`,
  cpeBrowse: () => withQuery('/cpes', { tab: 'browse' }),
  cpeProduct: (vendor: string, product: string) =>
    withQuery('/cpes', { tab: 'browse', vendor, product }),
  cpeSearch: (q: string) => withQuery('/cpes', { tab: 'search', q }),
  /** `uri` is a CPE 2.2 URI, the form listCvesByCpe takes. */
  cpeCves: (uri: string) => withQuery('/cpes', { tab: 'cves', cpe: uri }),
  oval: (o: {
    family?: string;
    release?: string;
    tab?: OvalTab;
    name?: string;
    arch?: string;
    cve?: string;
  }) =>
    withQuery('/oval', {
      family: o.family,
      release: o.release,
      tab: o.tab,
      name: o.name,
      arch: o.arch,
      cve: o.cve,
    }),
  msrcVuln: (cveId: string) => withQuery('/msrc', { tab: 'vuln', cve: cveId }),
  kb: (kbId: string) => withQuery('/msrc', { tab: 'kb', kb: kbId }),
};
