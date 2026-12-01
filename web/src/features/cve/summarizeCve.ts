import type { CveCvss3, CveDescription, CveDetail } from '@d-bryan/vulnfeed-sdk-fetch';

/** The CVE feeds vulnfeed serves, in the order their tabs appear. */
export const CVE_SOURCES = [
  'nvd',
  'mitre',
  'vulncheck',
  'euvd',
  'cisco',
  'paloalto',
  'fortinet',
  'jvn',
] as const;
export type CveSource = (typeof CVE_SOURCES)[number];

export const CVE_SOURCE_NAMES: Record<CveSource, string> = {
  nvd: 'NVD',
  mitre: 'MITRE',
  vulncheck: 'VulnCheck',
  euvd: 'EUVD',
  cisco: 'Cisco',
  paloalto: 'Palo Alto',
  fortinet: 'Fortinet',
  jvn: 'JVN',
};

export interface CveSummary {
  description?: string;
  cvss?: { score: number; severity?: string; vector: string; source: CveSource };
  cwes: string[];
  published?: Date;
  /** MITRE's record carries a CISA KEV entry. */
  knownExploited: boolean;
}

const english = (ds: CveDescription[] | null | undefined) =>
  (ds ?? []).find((d) => !d.lang || d.lang.toLowerCase().startsWith('en'))?.value;

const first = <T,>(xs: T[] | null | undefined): T | undefined => xs?.[0] ?? undefined;

/**
 * One header's worth of a CVE, from whichever feeds have it: NVD first, then
 * MITRE (the README's data set loads MITRE, not NVD), then the vendor feeds.
 */
export function summarizeCve(d: CveDetail): CveSummary {
  const nvd = first(d.nvd);
  const mitre = first(d.mitre);
  const cna = mitre?.containers?.find((c) => c.containerType === 'cna') ?? first(mitre?.containers);
  const metrics = mitre?.containers?.flatMap((c) => c.metrics ?? []) ?? [];

  const description =
    english(nvd?.descriptions) ??
    english(cna?.descriptions) ??
    english(first(d.vulncheck)?.descriptions) ??
    first(d.paloalto)?.title ??
    first(d.fortinet)?.summary ??
    first(d.cisco)?.summary ??
    first(d.euvd)?.description ??
    first(d.jvn)?.summary;

  const candidates: [CveSource, CveCvss3 | undefined][] = [
    ['nvd', first(nvd?.cvss3)],
    ['mitre', metrics.map((m) => m.cvssV31 ?? m.cvssV30).find(Boolean)],
    ['vulncheck', first(first(d.vulncheck)?.cvss3)],
    ['paloalto', first(first(d.paloalto)?.cvss3)],
    ['fortinet', first(d.fortinet)?.cvss3],
    ['jvn', first(d.jvn)?.cvss3],
  ];
  const hit = candidates.find(([, c]) => c !== undefined);

  const nvdCwes = (nvd?.cwes ?? []).map((c) => c.cweId);
  const mitreCwes = (cna?.problemTypes ?? []).flatMap((p) =>
    (p.descriptions ?? []).map((x) => x.cweId).filter((x): x is string => !!x),
  );

  const summary: CveSummary = {
    cwes: [...new Set(nvdCwes.length ? nvdCwes : mitreCwes)],
    knownExploited: metrics.some((m) => m.kev),
  };
  if (description) summary.description = description;
  if (hit?.[1]) {
    summary.cvss = {
      score: hit[1].baseScore,
      severity: hit[1].baseSeverity,
      vector: hit[1].vectorString,
      source: hit[0],
    };
  }
  const published = nvd?.publishedDate ?? mitre?.datePublished ?? first(d.paloalto)?.datePublic;
  if (published) summary.published = published;
  return summary;
}
