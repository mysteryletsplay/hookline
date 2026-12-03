/** A server timestamp for display; Go's zero time and missing values show as a dash. */
export function formatDate(value: string | undefined): string {
  if (!value || value.startsWith('0001-')) return '—'
  return new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}

export function escapeHtml(text: string): string {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}
