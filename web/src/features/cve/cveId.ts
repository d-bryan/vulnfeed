const CVE_ID = /^CVE-\d{4}-\d{4,}$/;

/** The CVE ID in the upper-case form vulnfeed requires, or null if it isn't one. */
export function normalizeCveId(input: string): string | null {
  const id = input.trim().toUpperCase();
  return CVE_ID.test(id) ? id : null;
}
