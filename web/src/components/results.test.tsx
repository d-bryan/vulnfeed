import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { UseQueryResult } from '@tanstack/react-query';
import type { SdkPaged } from '../query/useSdkInfiniteQuery';
import { problem } from '../test/fixtures';
import { stubApis } from '../test/queryWrapper';
import { renderWithProviders } from '../test/render';
import { CpeLink, CveLink, KbLink } from './EntityLinks';
import { LoadMore } from './LoadMore';
import { QueryState } from './QueryState';
import { RawJson } from './RawJson';
import { TryChip } from './TryChip';

function paged(over: Partial<SdkPaged<unknown>>): SdkPaged<unknown> {
  return {
    items: [],
    pages: [],
    hasNextPage: false,
    fetchNextPage: vi.fn(),
    isFetchingNextPage: false,
    isPending: false,
    error: null,
    ...over,
  };
}

function query<T>(over: Partial<UseQueryResult<T | null>>) {
  return {
    isPending: false,
    isError: false,
    data: undefined,
    error: null,
    ...over,
  } as UseQueryResult<T | null>;
}

describe('RawJson', () => {
  it('reveals the value as formatted JSON on demand', async () => {
    renderWithProviders(<RawJson value={{ cveId: 'CVE-2024-3400' }} />);
    expect(screen.queryByText(/"cveId"/)).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Raw JSON' }));
    expect(screen.getByText(/"cveId": "CVE-2024-3400"/)).toBeInTheDocument();
  });
});

describe('LoadMore', () => {
  it('loads the next page while one exists', async () => {
    const p = paged({ hasNextPage: true });
    renderWithProviders(<LoadMore paged={p} />);
    await userEvent.click(screen.getByRole('button', { name: 'Load more' }));
    expect(p.fetchNextPage).toHaveBeenCalled();
  });

  it('shows nothing on the last page', () => {
    renderWithProviders(<LoadMore paged={paged({ hasNextPage: false })} />);
    expect(screen.queryByRole('button', { name: 'Load more' })).not.toBeInTheDocument();
  });
});

describe('QueryState', () => {
  it('shows a spinner while pending', () => {
    renderWithProviders(
      <QueryState query={query<string>({ isPending: true })}>{(d) => d}</QueryState>,
    );
    expect(screen.getByRole('progressbar')).toBeInTheDocument();
  });

  it('shows the empty message for a null result', () => {
    renderWithProviders(
      <QueryState query={query<string>({ data: null })} empty="Nothing here.">
        {(d) => d}
      </QueryState>,
    );
    expect(screen.getByText('Nothing here.')).toBeInTheDocument();
  });

  it('shows the error for a failed call', async () => {
    const { cveApi } = stubApis(async () => problem(404, { title: 'Not Found' }));
    const error = await cveApi.getCve({ cveId: 'CVE-2099-0001' }).catch((e: Error) => e);
    renderWithProviders(
      <QueryState query={query<string>({ isError: true, error: error as Error })}>
        {(d) => d}
      </QueryState>,
    );
    expect(await screen.findByText('404 Not Found')).toBeInTheDocument();
  });

  it('renders the data', () => {
    renderWithProviders(
      <QueryState query={query<string>({ data: 'loaded' })}>{(d) => <p>{d}</p>}</QueryState>,
    );
    expect(screen.getByText('loaded')).toBeInTheDocument();
  });
});

describe('entity links', () => {
  it('link to the screen for each entity', () => {
    renderWithProviders(
      <>
        <CveLink cveId="CVE-2024-3400" />
        <KbLink kbId="5034441" />
        <CpeLink uri="cpe:/a:paloaltonetworks:pan-os" />
        <TryChip label="CVE-2024-3400" to="/cves/CVE-2024-3400" />
      </>,
    );
    expect(screen.getByRole('link', { name: 'CVE-2024-3400' })).toHaveAttribute(
      'href',
      '/cves/CVE-2024-3400',
    );
    expect(screen.getByRole('link', { name: 'KB5034441' })).toHaveAttribute(
      'href',
      '/msrc?tab=kb&kb=5034441',
    );
    const cpe = screen.getByRole('link', { name: 'cpe:/a:paloaltonetworks:pan-os' });
    expect(new URLSearchParams(cpe.getAttribute('href')!.split('?')[1]).get('cpe')).toBe(
      'cpe:/a:paloaltonetworks:pan-os',
    );
    expect(screen.getByText('Try: CVE-2024-3400').closest('a')).toHaveAttribute(
      'href',
      '/cves/CVE-2024-3400',
    );
  });
});
