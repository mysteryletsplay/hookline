// Stand-ins for the placeholders a template contains, so that a preview
// reads like the email a recipient would get.
const SAMPLE: Record<string, string> = {
  FirstName: 'Anna',
  LastName: 'Beispiel',
  Email: 'anna.beispiel@example.com',
  Position: 'Buchhaltung',
  From: 'service@example.com',
  URL: '#',
  TrackingURL: '',
  Tracker: '',
  RId: 'preview',
  BaseURL: '#',
}

function fillPlaceholders(html: string): string {
  // {{if .Field}}A{{else}}B{{end}}: every sample field has a value, so the
  // first branch is the one a recipient would see.
  html = html.replace(
    /\{\{\s*if\s+\.\w+\s*\}\}([\s\S]*?)(?:\{\{\s*else\s*\}\}[\s\S]*?)?\{\{\s*end\s*\}\}/g,
    (_whole, first: string) => first,
  )
  return html.replace(/\{\{\s*\.(\w+)\s*\}\}/g, (whole, key: string) => SAMPLE[key] ?? whole)
}

/**
 * Renders template HTML in a sandboxed frame: no scripts, no forms, no
 * navigation, and no access to the dashboard's origin.
 */
export default function HtmlPreview({
  html,
  title,
  className = 'h-[30rem] w-full rounded-b-md bg-white',
  decorative = false,
}: {
  html: string
  title: string
  className?: string
  // A thumbnail: kept out of the tab order.
  decorative?: boolean
}) {
  return (
    <iframe
      title={title}
      sandbox=""
      srcDoc={fillPlaceholders(html)}
      tabIndex={decorative ? -1 : undefined}
      className={className}
    />
  )
}
