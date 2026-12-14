import { unescapeWfn } from './wfn';

describe('unescapeWfn', () => {
  it('drops the backslashes the CPE dictionary escapes punctuation with', () => {
    expect(unescapeWfn('pan\\-os')).toBe('pan-os');
    expect(unescapeWfn('00\\.02\\.43')).toBe('00.02.43');
    expect(unescapeWfn('a\\\\b')).toBe('a\\b');
  });

  it('leaves plain names alone', () => {
    expect(unescapeWfn('paloaltonetworks')).toBe('paloaltonetworks');
  });
});
