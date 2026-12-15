import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { clearCallLog } from '../src/sdk/callLog';
import { clientUrl, requestFailures } from './stack';

// Fails every test file at once, with the reason, when there is no stack.
clientUrl();

afterEach(() => {
  cleanup();
  clearCallLog();
  expect(requestFailures(), 'requests that failed').toEqual([]);
});
