import { normalizeCveId } from './cveId';

/** getCvesBatch takes 1 to 50 IDs. */
export const MAX_BATCH = 50;

/**
 * Reads a pasted list of CVE IDs (whitespace or comma separated): normalized,
 * de-duplicated in first-seen order, with the tokens that aren't CVE IDs.
 */
export function parseCveIdList(text: string): {
  ids: string[];
  invalid: string[];
  tooMany: boolean;
} {
  const ids: string[] = [];
  const invalid: string[] = [];
  for (const token of text.split(/[\s,]+/).filter(Boolean)) {
    const id = normalizeCveId(token);
    if (!id) invalid.push(token);
    else if (!ids.includes(id)) ids.push(id);
  }
  return { ids, invalid, tooMany: ids.length > MAX_BATCH };
}
