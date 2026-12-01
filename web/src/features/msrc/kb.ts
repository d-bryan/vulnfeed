/** A KB number in the digits-only form vulnfeed takes ("KB5034441" → "5034441"), or null. */
export function normalizeKbId(input: string): string | null {
  const digits = input.trim().replace(/^kb/i, '').trim();
  return /^\d+$/.test(digits) ? digits : null;
}

/** The numerically highest KB: the newest update. */
export function newestKb(ids: string[] | null | undefined): string | null {
  if (!ids || ids.length === 0) return null;
  return ids.reduce((a, b) => (Number(b) > Number(a) ? b : a));
}
