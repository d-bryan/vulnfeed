import type { ErrorModel } from '@d-bryan/vulnfeed-sdk-fetch';
import { toProblem } from '@d-bryan/vulnfeed-sdk-fetch/dist/esm/problem.js';

/** What the UI shows for a failed SDK call. */
export type UiError =
  /** The server answered with an error status, with its problem document when it sent one. */
  | { kind: 'problem'; status: number; error?: ErrorModel }
  /**
   * The server could not be reached: the network failed, or a proxy in front of
   * it answered 5xx without a problem document (Vite: empty 500; nginx: HTML 502).
   */
  | { kind: 'unreachable'; status?: number }
  | { kind: 'unknown'; message: string };

export async function describeError(e: unknown): Promise<UiError> {
  if (e instanceof Error && e.name === 'FetchError') return { kind: 'unreachable' };
  let problem;
  try {
    problem = await toProblem(e);
  } catch {
    return { kind: 'unknown', message: e instanceof Error ? e.message : String(e) };
  }
  if (problem.status >= 500 && !problem.error) {
    return { kind: 'unreachable', status: problem.status };
  }
  return problem.error
    ? { kind: 'problem', status: problem.status, error: problem.error }
    : { kind: 'problem', status: problem.status };
}

/** Whether a failed call was a 404. */
export async function isNotFound(e: unknown): Promise<boolean> {
  const ui = await describeError(e);
  return ui.kind === 'problem' && ui.status === 404;
}
