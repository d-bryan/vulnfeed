import { act, screen } from '@testing-library/react';
import { callKey, recordCall } from '../sdk/callLog';
import { cveDetail, json } from '../test/fixtures';
import { stubApis } from '../test/queryWrapper';
import { renderWithProviders } from '../test/render';
import { SdkCallCard } from './SdkCallCard';

const params = { cveId: 'CVE-2024-3400' };

describe('SdkCallCard', () => {
  it('shows the call as code before it is made', () => {
    renderWithProviders(<SdkCallCard label="CveApi.getCve" params={params} />);
    expect(screen.getByText('cveApi.getCve({ cveId: "CVE-2024-3400" })')).toBeInTheDocument();
    expect(screen.getByText('not called yet')).toBeInTheDocument();
  });

  it('shows the recorded request once the call is made', async () => {
    renderWithProviders(<SdkCallCard label="CveApi.getCve" params={params} />);
    const { cveApi } = stubApis(async () => json(cveDetail('CVE-2024-3400')));
    await act(() =>
      cveApi
        .withMiddleware(recordCall(callKey('CveApi.getCve', params), 'CveApi.getCve'))
        .getCve(params),
    );
    expect(
      screen.getByText(/GET \/v1\/cves\/CVE-2024-3400 → 200 · \d+ ms/),
    ).toBeInTheDocument();
  });

  it('shows a network error when no response came back', async () => {
    renderWithProviders(<SdkCallCard label="CveApi.getCve" params={params} />);
    const { cveApi } = stubApis(async () => {
      throw new TypeError('Failed to fetch');
    });
    await act(() =>
      cveApi
        .withMiddleware(recordCall(callKey('CveApi.getCve', params), 'CveApi.getCve'))
        .getCve(params)
        .catch(() => undefined),
    );
    expect(screen.getByText(/→ network error/)).toBeInTheDocument();
  });
});
