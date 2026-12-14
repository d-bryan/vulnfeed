/** A date as the UI shows it: local date and time, or a dash when absent. */
export function formatDateTime(d: Date | undefined | null): string {
  if (!d || Number.isNaN(d.getTime())) return '—';
  return d.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

export function formatDate(d: Date | undefined | null): string {
  if (!d || Number.isNaN(d.getTime())) return '—';
  return d.toLocaleDateString(undefined, { dateStyle: 'medium' });
}
