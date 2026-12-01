import { screen } from '@testing-library/react';
import { problem } from '../test/fixtures';
import { stubApis } from '../test/queryWrapper';
import { renderWithProviders } from '../test/render';
import { ErrorAlert } from './ErrorAlert';

async function failureFrom(response: () => Response | never): Promise<unknown> {
  const { cveApi } = stubApis(async () => response());
  return cveApi.getCve({ cveId: 'CVE-2099-0001' }).catch((e: unknown) => e);
}

describe('ErrorAlert', () => {
  it('shows a problem document', async () => {
    const e = await failureFrom(() =>
      problem(404, { title: 'Not Found', detail: 'no enabled CVE feed has CVE-2099-0001' }),
    );
    renderWithProviders(<ErrorAlert error={e} />);
    expect(await screen.findByText('404 Not Found')).toBeInTheDocument();
    expect(screen.getByText('no enabled CVE feed has CVE-2099-0001')).toBeInTheDocument();
  });

  it('lists the field errors', async () => {
    const e = await failureFrom(() =>
      problem(400, {
        title: 'Bad Request',
        errors: [{ location: 'body.cveIds[0]', message: 'expected pattern' }],
      }),
    );
    renderWithProviders(<ErrorAlert error={e} />);
    expect(await screen.findByText('body.cveIds[0]: expected pattern')).toBeInTheDocument();
  });

  it('says the server could not be reached for a proxy 502', async () => {
    const e = await failureFrom(
      () => new Response('<html>Bad Gateway</html>', { status: 502 }),
    );
    renderWithProviders(<ErrorAlert error={e} />);
    expect(
      await screen.findByText('The vulnfeed server could not be reached.'),
    ).toBeInTheDocument();
  });
});
