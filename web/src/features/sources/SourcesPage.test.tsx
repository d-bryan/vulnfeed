import { screen, within } from '@testing-library/react';
import { json } from '../../test/fixtures';
import { renderWithProviders } from '../../test/render';
import { SourcesPage } from './SourcesPage';

describe('SourcesPage', () => {
  it('lists every source item with its state', async () => {
    const fetchApi = vi.fn<typeof fetch>(async () =>
      json({
        items: [
          { source: 'cve', feed: 'paloalto', status: 'ok', enabled: true, upstreamVersion: 'v1' },
          {
            source: 'oval',
            feed: 'debian',
            release: '12',
            status: 'unavailable',
            enabled: true,
            lastError: 'download stalled',
          },
          { source: 'msrc', status: 'disabled', enabled: false },
        ],
      }),
    );
    renderWithProviders(<SourcesPage />, { fetchApi });
    const table = await screen.findByRole('table');
    expect(within(table).getByText('paloalto')).toBeInTheDocument();
    expect(within(table).getByText('ok')).toBeInTheDocument();
    expect(within(table).getByText('debian 12')).toBeInTheDocument();
    expect(within(table).getByText('unavailable')).toBeInTheDocument();
    expect(within(table).getByText('download stalled')).toBeInTheDocument();
    expect(within(table).getByText('disabled')).toBeInTheDocument();
    expect(screen.getByText('metaApi.listSources()')).toBeInTheDocument();
  });

  it('says so when no sources are configured', async () => {
    renderWithProviders(<SourcesPage />, {
      fetchApi: vi.fn<typeof fetch>(async () => json({ items: null })),
    });
    expect(await screen.findByText(/No sources are configured/)).toBeInTheDocument();
  });
});
