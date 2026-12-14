/**
 * Known-good values for the "Try" chips. Each resolves in the vulnfeed export
 * the README describes, including its minimal six-feed set (Palo Alto and
 * MITRE CVEs, Debian 12 and Alpine 3.24 OVAL, MSRC, the NVD CPE dictionary).
 */
export const examples = {
  cveId: 'CVE-2024-3400',
  batch: ['CVE-2024-3400', 'CVE-2024-38063', 'CVE-2099-0001'],
  advisoryFeed: 'paloalto',
  cpeSearch: 'Palo Alto Networks PAN-OS',
  /** As the dictionary stores it: WFN form, punctuation backslash-escaped. */
  cpeVendor: 'paloaltonetworks',
  cpeProduct: 'pan\\-os',
  /** Palo Alto's records name PAN-OS as an operating system (part o). */
  cpeUri: 'cpe:/o:paloaltonetworks:pan-os',
  oval: { family: 'debian', release: '12', package: 'openssl' },
  msrcCveId: 'CVE-2024-38063',
  kbId: '5034441',
  /**
   * A CVE with CVE, Debian 12 OVAL and MSRC data: the start of the tour
   * (curl's SOCKS5 heap overflow, fixed in Debian and shipped in Windows).
   */
  tourCveId: 'CVE-2023-38545',
};
