/**
 * MSRC text fields may hold HTML (as published). The UI shows them as plain
 * text: parsed into an inert document (scripts never run there), with script
 * and style bodies dropped, and only the text kept.
 */
export function htmlToText(html: string): string {
  const doc = new DOMParser().parseFromString(html, 'text/html');
  doc.querySelectorAll('script, style').forEach((el) => el.remove());
  return (doc.body.textContent ?? '').replace(/\s+/g, ' ').trim();
}
