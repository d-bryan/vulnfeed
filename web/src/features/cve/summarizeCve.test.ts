import { CveDetailFromJSON } from '@d-bryan/vulnfeed-sdk-fetch';
import { cveDetail } from '../../test/fixtures';
import { summarizeCve } from './summarizeCve';

const cvss = (baseScore: number, source?: string) => ({
  baseScore,
  baseSeverity: baseScore >= 9 ? 'CRITICAL' : 'HIGH',
  vectorString: 'CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H',
  exploitabilityScore: 3.9,
  impactScore: 5.9,
  source,
});

const nvd = {
  cveId: 'CVE-2024-3400',
  certs: [],
  cpes: [],
  cvss2: [],
  cvss3: [cvss(9.8)],
  cvss40: [],
  cwes: [{ cweId: 'CWE-77' }],
  descriptions: [
    { lang: 'es', value: 'Una inyección de comandos' },
    { lang: 'en', value: 'A command injection in GlobalProtect.' },
  ],
  references: [],
  publishedDate: '2024-04-12T08:15:06Z',
};

const paloalto = {
  advisoryId: 'PAN-SA-2024-0015',
  cveId: 'CVE-2024-3400',
  title: 'PAN-OS: Arbitrary File Creation Leads to OS Command Injection',
  affected: [],
  configurations: [],
  cvss3: [cvss(10)],
  cvss40: [],
  descriptions: [],
  exploits: [],
  impacts: [],
  problemTypes: [],
  references: [],
  solutions: [],
  workarounds: [],
};

const mitre = {
  cveId: 'CVE-2024-3400',
  datePublished: '2024-04-12T07:30:00Z',
  containers: [
    {
      containerType: 'cna',
      affected: [],
      descriptions: [{ lang: 'en', value: 'MITRE: a command injection.' }],
      metrics: [{ cvssV31: cvss(10), kev: { dateAdded: '2024-04-12' } }],
      problemTypes: [{ descriptions: [{ cweId: 'CWE-77', description: 'CWE-77' }] }],
      providerMetadata: { orgId: 'x' },
      references: [],
    },
  ],
};

const detail = (over: Record<string, unknown>) =>
  CveDetailFromJSON(cveDetail('CVE-2024-3400', over));

describe('summarizeCve', () => {
  it('prefers NVD: English description, CVSS, CWEs and published date', () => {
    const s = summarizeCve(detail({ nvd: [nvd], paloalto: [paloalto] }));
    expect(s.description).toBe('A command injection in GlobalProtect.');
    expect(s.cvss).toMatchObject({ score: 9.8, severity: 'CRITICAL', source: 'nvd' });
    expect(s.cwes).toEqual(['CWE-77']);
    expect(s.published?.toISOString()).toBe('2024-04-12T08:15:06.000Z');
  });

  it('falls back to MITRE when NVD is not loaded', () => {
    const s = summarizeCve(detail({ mitre: [mitre] }));
    expect(s.description).toBe('MITRE: a command injection.');
    expect(s.cvss).toMatchObject({ score: 10, source: 'mitre' });
    expect(s.cwes).toEqual(['CWE-77']);
    expect(s.knownExploited).toBe(true);
  });

  it('uses a Palo Alto CVSS and title when that is all there is', () => {
    const s = summarizeCve(detail({ paloalto: [paloalto] }));
    expect(s.cvss?.source).toBe('paloalto');
    expect(s.description).toBe('PAN-OS: Arbitrary File Creation Leads to OS Command Injection');
  });

  it('survives every source array being null', () => {
    const all = Object.fromEntries(
      ['nvd', 'mitre', 'vulncheck', 'euvd', 'cisco', 'paloalto', 'fortinet', 'jvn'].map((s) => [
        s,
        null,
      ]),
    );
    const s = summarizeCve(detail(all));
    expect(s).toEqual({ cwes: [], knownExploited: false });
  });
});
