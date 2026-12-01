import { newestKb, normalizeKbId } from './kb';

describe('normalizeKbId', () => {
  it('strips a KB prefix and spaces', () => {
    expect(normalizeKbId('KB5034441')).toBe('5034441');
    expect(normalizeKbId(' kb 5034441 ')).toBe('5034441');
    expect(normalizeKbId('5034441')).toBe('5034441');
  });

  it('rejects anything that is not digits', () => {
    expect(normalizeKbId('abc')).toBeNull();
    expect(normalizeKbId('KB')).toBeNull();
    expect(normalizeKbId('50344-41')).toBeNull();
  });
});

describe('newestKb', () => {
  it('picks the numerically highest KB', () => {
    expect(newestKb(['5034441', '5040442', '503'])).toBe('5040442');
  });

  it('gives null for none', () => {
    expect(newestKb(null)).toBeNull();
    expect(newestKb([])).toBeNull();
  });
});
