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
  return html.replace(/\{\{\s*\.(\w+)\s*\}\}/g, (whole, key: string) => SAMPLE[key] ?? whole)
}

/**
 * Renders template HTML in a sandboxed frame: no scripts, no forms, no
 * navigation, and no access to the dashboard's origin.
 */
export default function HtmlPreview({ html, title }: { html: string; title: string }) {
  return (
    <iframe
      title={title}
      sandbox=""
      srcDoc={fillPlaceholders(html)}
      className="h-[30rem] w-full rounded-b-md bg-white"
    />
  )
}
