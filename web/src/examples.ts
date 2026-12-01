/**
 * Known-good values for the "Try" chips, for the README's data set (Palo Alto
 * and MITRE CVEs, Debian 12 and Alpine 3.24 OVAL, MSRC, the NVD CPE dictionary).
 */
export const examples = {
  cveId: 'CVE-2024-3400',
  batch: ['CVE-2024-3400', 'CVE-2024-38063', 'CVE-2099-0001'],
  advisoryFeed: 'paloalto',
  cpeSearch: 'pan-os',
  cpeVendor: 'paloaltonetworks',
  cpeProduct: 'pan-os',
  cpeUri: 'cpe:/a:paloaltonetworks:pan-os',
  oval: { family: 'debian', release: '12', package: 'openssl' },
  msrcCveId: 'CVE-2024-38063',
  kbId: '5034441',
  /** A CVE with CVE, Debian OVAL and MSRC data: the start of the tour. */
  tourCveId: 'CVE-2024-3400',
};
