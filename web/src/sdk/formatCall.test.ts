import { formatCall } from './formatCall';

describe('formatCall', () => {
  it('writes the call as code on the lower-cased API instance', () => {
    expect(formatCall('CveApi.getCve', { cveId: 'CVE-2024-3400' })).toBe(
      'cveApi.getCve({ cveId: "CVE-2024-3400" })',
    );
  });

  it('writes a call without parameters with empty parentheses', () => {
    expect(formatCall('MetaApi.listSources', {})).toBe('metaApi.listSources()');
  });

  it('writes nested parameters as JSON', () => {
    expect(
      formatCall('CveApi.getCvesBatch', { cveBatchRequest: { cveIds: ['CVE-2024-3400'] } }),
    ).toBe('cveApi.getCvesBatch({ cveBatchRequest: {"cveIds":["CVE-2024-3400"]} })');
  });

  it('leaves out parameters that are undefined', () => {
    expect(formatCall('CveApi.listCveIds', { cpe: undefined, limit: 50 })).toBe(
      'cveApi.listCveIds({ limit: 50 })',
    );
  });
});
