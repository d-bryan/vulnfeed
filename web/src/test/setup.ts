import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { clearCallLog } from '../sdk/callLog';

afterEach(() => {
  cleanup();
  clearCallLog();
});
