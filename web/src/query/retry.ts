/** Retry server and network failures twice; a 4xx answer won't change on retry. */
export function retryUnlessClientError(failureCount: number, error: unknown): boolean {
  const status =
    error instanceof Error && error.name === 'ResponseError'
      ? (error as Error & { response?: Response }).response?.status
      : undefined;
  if (status !== undefined && status >= 400 && status < 500) return false;
  return failureCount < 2;
}
