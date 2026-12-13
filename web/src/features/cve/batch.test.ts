import { parseCveIdList } from './batch';

describe('parseCveIdList', () => {
  it('normalizes, de-duplicates and collects invalid tokens', () => {
    expect(parseCveIdList('cve-2024-3400, CVE-2024-3400\nbad')).toEqual({
      ids: ['CVE-2024-3400'],
      invalid: ['bad'],
      tooMany: false,
    });
  });

  it('keeps the order IDs were first given', () => {
    expect(parseCveIdList('CVE-2024-38063 CVE-2024-3400 cve-2024-38063').ids).toEqual([
      'CVE-2024-38063',
      'CVE-2024-3400',
    ]);
  });

  it('flags more than 50 IDs', () => {
    const ids = Array.from({ length: 51 }, (_, i) => `CVE-2024-${String(1000 + i)}`);
    expect(parseCveIdList(ids.join(' ')).tooMany).toBe(true);
    expect(parseCveIdList(ids.slice(0, 50).join(' ')).tooMany).toBe(false);
  });

  it('gives nothing for blank input', () => {
    expect(parseCveIdList('  \n ,')).toEqual({ ids: [], invalid: [], tooMany: false });
  });
});
