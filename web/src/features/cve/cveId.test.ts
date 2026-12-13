import { normalizeCveId } from './cveId';

describe('normalizeCveId', () => {
  it('trims and upper-cases', () => {
    expect(normalizeCveId(' cve-2024-3400 ')).toBe('CVE-2024-3400');
  });

  it('accepts more than four sequence digits', () => {
    expect(normalizeCveId('CVE-2024-123456')).toBe('CVE-2024-123456');
  });

  it('rejects anything else', () => {
    expect(normalizeCveId('CVE-24-1')).toBeNull();
    expect(normalizeCveId('CVE-2024-123')).toBeNull();
    expect(normalizeCveId('')).toBeNull();
    expect(normalizeCveId('nope')).toBeNull();
  });
});
