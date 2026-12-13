import { screen } from '@testing-library/react';
import App from './App';
import { renderWithProviders } from './test/render';

// A separate file because a React.lazy screen suspends only until its chunk
// first resolves: after App.test.tsx's route tests it would never show the
// fallback again. Each test file gets a fresh module graph.
describe('App code splitting', () => {
  it('keeps the shell up while a lazily loaded screen loads', async () => {
    renderWithProviders(<App />, { route: '/cpes' });
    expect(screen.getAllByRole('navigation')[0]).toHaveTextContent('CPE');
    expect(screen.getByRole('progressbar', { name: 'Loading screen' })).toBeInTheDocument();
    expect(await screen.findByRole('heading', { level: 1, name: 'CPE' })).toBeInTheDocument();
    expect(screen.queryByRole('progressbar', { name: 'Loading screen' })).not.toBeInTheDocument();
  });

  it('renders the landing screen without a loading state', () => {
    renderWithProviders(<App />, { route: '/' });
    expect(screen.getByRole('heading', { level: 1, name: 'Sources' })).toBeInTheDocument();
    expect(screen.queryByRole('progressbar', { name: 'Loading screen' })).not.toBeInTheDocument();
  });
});
