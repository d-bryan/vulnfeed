import { screen } from '@testing-library/react';
import { GENERATOR_VERSION, SDK_VERSION, SERVER_TAG, SPEC_SHA256 } from '../sdk/versions';
import { renderWithProviders } from '../test/render';
import { VersionFooter } from './VersionFooter';

describe('VersionFooter', () => {
  it('shows the contract the SDK was generated from', () => {
    renderWithProviders(<VersionFooter />);
    const footer = screen.getByRole('contentinfo');
    expect(footer).toHaveTextContent(`SDK ${SDK_VERSION}`);
    expect(footer).toHaveTextContent(`server ${SERVER_TAG}`);
    expect(footer).toHaveTextContent(`spec ${SPEC_SHA256.slice(0, 8)}…`);
    expect(footer).toHaveTextContent(`openapi-generator ${GENERATOR_VERSION}`);
  });
});
