import { paths } from './paths';

const query = (path: string) => new URLSearchParams(path.split('?')[1]);

describe('paths', () => {
  it('round-trips a CPE URI with reserved characters', () => {
    const uri = 'cpe:/a:foo\\/bar:baz*:1.0';
    expect(paths.cpeCves(uri).startsWith('/cpes?')).toBe(true);
    expect(query(paths.cpeCves(uri)).get('cpe')).toBe(uri);
    expect(query(paths.cpeCves(uri)).get('tab')).toBe('cves');
  });

  it('builds an OVAL path', () => {
    expect(paths.oval({ family: 'debian', release: '12', tab: 'package', name: 'openssl' })).toBe(
      '/oval?family=debian&release=12&tab=package&name=openssl',
    );
  });

  it('builds CVE, batch, MSRC and KB paths', () => {
    expect(paths.cve('CVE-2024-3400')).toBe('/cves/CVE-2024-3400');
    expect(query(paths.cveBatch(['CVE-2024-3400', 'CVE-2024-38063'])).get('ids')).toBe(
      'CVE-2024-3400,CVE-2024-38063',
    );
    expect(paths.msrcVuln('CVE-2024-38063')).toBe('/msrc?tab=vuln&cve=CVE-2024-38063');
    expect(paths.kb('5034441')).toBe('/msrc?tab=kb&kb=5034441');
    expect(paths.cveAdvisories('paloalto')).toBe('/cves/advisories/paloalto');
  });

  it('round-trips vendor and product names with reserved characters', () => {
    const p = paths.cpeProduct('a&b', 'c/d');
    expect(query(p).get('vendor')).toBe('a&b');
    expect(query(p).get('product')).toBe('c/d');
  });
});
