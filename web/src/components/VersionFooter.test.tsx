import { screen } from '@testing-library/react';
import { GENERATOR_VERSION, SDK_VERSION, SERVER_TAG, SPEC_SHA256 } from '../sdk/versions';
import { serverTagTarget } from '../sdk/serverTagTarget';
import { renderWithProviders } from '../test/render';
import { ServerTag, VersionFooter } from './VersionFooter';

describe('VersionFooter', () => {
  it('shows the contract the SDK was generated from', () => {
    renderWithProviders(<VersionFooter />);
    const footer = screen.getByRole('contentinfo');
    expect(footer).toHaveTextContent(`SDK ${SDK_VERSION}`);
    expect(footer).toHaveTextContent(`server ${SERVER_TAG}`);
    expect(footer).toHaveTextContent(`spec ${SPEC_SHA256.slice(0, 8)}…`);
    expect(footer).toHaveTextContent(`openapi-generator ${GENERATOR_VERSION}`);
  });

  it("links the SDK's server version to its release or commit", () => {
    renderWithProviders(<VersionFooter />);
    expect(screen.getByRole('link', { name: SERVER_TAG })).toHaveAttribute(
      'href',
      serverTagTarget(SERVER_TAG)?.url,
    );
  });
});

describe('ServerTag', () => {
  it('links a release version to the server/vX.Y.Z release', () => {
    renderWithProviders(<ServerTag tag="v0.1.3" />);
    const link = screen.getByRole('link', { name: 'v0.1.3' });
    expect(link).toHaveAttribute(
      'href',
      'https://github.com/d-bryan/vulnfeed/releases/tag/server/v0.1.3',
    );
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', expect.stringContaining('noreferrer'));
  });

  it('links a version with a commit to the commit', () => {
    renderWithProviders(<ServerTag tag="v0.1.3+0a3515d" />);
    expect(screen.getByRole('link', { name: 'v0.1.3+0a3515d' })).toHaveAttribute(
      'href',
      'https://github.com/d-bryan/vulnfeed/commit/0a3515d',
    );
  });

  it('shows -dirty in the text and links the commit', () => {
    renderWithProviders(<ServerTag tag="v0.1.3+0a3515d-dirty" />);
    expect(screen.getByRole('link', { name: 'v0.1.3+0a3515d-dirty' })).toHaveAttribute(
      'href',
      'https://github.com/d-bryan/vulnfeed/commit/0a3515d',
    );
  });

  it('shows text it cannot read as plain text', () => {
    renderWithProviders(<ServerTag tag="local" />);
    expect(screen.getByText('local')).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });
});
