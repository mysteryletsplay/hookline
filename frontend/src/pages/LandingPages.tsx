import { useState } from 'react'
import { libraryApi, pagesApi, type LandingPage, type LibraryImportResult, type LibraryTemplate } from '../lib/api'
import { errorMessage, useLoad } from '../lib/useLoad'
import { Alert, Badge, Button, Dialog, PageHeader, Tabs } from '../components/ui'
import { OwnList, PreviewFrame, Thumbnail } from '../components/libraryParts'
import { PageEditor, type PageSeed } from '../components/TemplateEditors'
import { useAuth } from '../context/useAuth'

type TabId = 'builtin' | 'own'
type Editing = { page: LandingPage | null; seed?: PageSeed }

function seedFrom(entry: LibraryTemplate): PageSeed {
  return {
    name: `${entry.name} (custom)`,
    html: entry.landing_page_html ?? '',
    capture_credentials: entry.capture_credentials,
    capture_passwords: entry.capture_passwords,
    redirect_url: entry.redirect_url ?? '',
    awareness_enabled: Boolean(entry.awareness_page_html),
    awareness_html: entry.awareness_page_html ?? '',
  }
}

function behaviour(p: { capture_credentials: boolean; capture_passwords: boolean; awareness_enabled?: boolean }) {
  return (
    [
      p.capture_credentials && (p.capture_passwords ? 'records submissions incl. passwords' : 'records submissions'),
      p.awareness_enabled && 'shows awareness page',
    ]
      .filter(Boolean)
      .join(' · ') || 'static page'
  )
}

export default function LandingPages() {
  const [tab, setTab] = useState<TabId>('builtin')
  const library = useLoad(libraryApi.list, [] as LibraryTemplate[])
  const own = useLoad(pagesApi.list, [] as LandingPage[])
  const [editing, setEditing] = useState<Editing | null>(null)
  const [open, setOpen] = useState<LibraryTemplate | null>(null)
  const { canEdit } = useAuth()
  const builtin = library.data.filter((e) => e.has_landing_page && e.landing_page_html)

  return (
    <div className="space-y-6">
      <PageHeader
        title="Landing pages"
        description="The page a recipient reaches after clicking the link in an email."
        actions={canEdit && <Button onClick={() => setEditing({ page: null })}>Create landing page</Button>}
      />
      <Tabs
        value={tab}
        onChange={setTab}
        tabs={[
          { id: 'builtin', label: 'Built-in templates', count: builtin.length },
          { id: 'own', label: 'Created by you', count: own.data.length },
        ]}
      />

      {tab === 'builtin' && (
        <div className="space-y-5">
          {library.error && <Alert>{library.error}</Alert>}
          {library.loading && <p className="text-sm text-slate-400">Loading…</p>}
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {builtin.map((e) => (
              <button
                key={e.key}
                onClick={() => setOpen(e)}
                className="group flex flex-col rounded-lg border border-slate-800 bg-slate-900 text-left transition hover:border-slate-600"
              >
                <Thumbnail html={e.landing_page_html!} title={e.name} />
                <div className="flex flex-1 flex-col border-t border-slate-800 px-4 py-3">
                  <span className="font-mono text-[11px] uppercase tracking-wider text-slate-500">{e.category}</span>
                  <p className="mt-1 font-medium text-slate-50 group-hover:text-indigo-300">{e.name}</p>
                  <div className="mt-auto flex flex-wrap gap-1.5 pt-3">
                    {e.capture_credentials && <Badge>Login form</Badge>}
                    {e.awareness_page_html && <Badge>Awareness page</Badge>}
                  </div>
                </div>
              </button>
            ))}
          </div>
        </div>
      )}

      {tab === 'own' && (
        <OwnList
          kind="landing page"
          pack="pages"
          readOnly={!canEdit}
          items={own.data}
          error={own.error}
          remove={pagesApi.remove}
          reload={own.reload}
          detail={behaviour}
          detailLabel="Behaviour"
          onNew={() => setEditing({ page: null })}
          onEdit={(page) => setEditing({ page })}
          html={(p) => p.html}
          onBrowse={() => setTab('builtin')}
        />
      )}

      {open && (
        <BuiltinPageDialog
          entry={open}
          onClose={() => setOpen(null)}
          onAdded={own.reload}
          onCustomize={() => {
            setEditing({ page: null, seed: seedFrom(open) })
            setOpen(null)
          }}
        />
      )}
      {editing && canEdit && (
        <PageEditor
          page={editing.page}
          seed={editing.seed}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            own.reload()
            setTab('own')
          }}
        />
      )}
    </div>
  )
}

function BuiltinPageDialog({
  entry,
  onClose,
  onAdded,
  onCustomize,
}: {
  entry: LibraryTemplate
  onClose: () => void
  onAdded: () => void
  onCustomize: () => void
}) {
  const { canEdit } = useAuth()
  const [preview, setPreview] = useState<'page' | 'awareness'>('page')
  const [adding, setAdding] = useState(false)
  const [result, setResult] = useState<LibraryImportResult | null>(null)
  const [error, setError] = useState<string | null>(null)

  const previews = [
    { id: 'page' as const, label: 'Landing page', html: entry.landing_page_html ?? '' },
    ...(entry.awareness_page_html
      ? [{ id: 'awareness' as const, label: 'Awareness page', html: entry.awareness_page_html }]
      : []),
  ]

  async function handleAdd() {
    setAdding(true)
    setError(null)
    try {
      setResult(await libraryApi.import(entry.key, 'page'))
      onAdded()
    } catch (err) {
      setError(errorMessage(err, 'Could not add the landing page'))
    } finally {
      setAdding(false)
    }
  }

  return (
    <Dialog
      title={entry.name}
      description={`Landing page for the “${entry.category}” scenario.`}
      size="xl"
      onClose={onClose}
      footer={
        !canEdit ? (
          <Button variant="secondary" onClick={onClose}>
            Close
          </Button>
        ) : result ? (
          <>
            <span className="mr-auto text-sm text-emerald-300">Added “{result.page_name}” to your landing pages.</span>
            <Button onClick={onClose}>Close</Button>
          </>
        ) : (
          <>
            <Button variant="secondary" onClick={onCustomize}>
              Customize first
            </Button>
            <Button onClick={handleAdd} disabled={adding}>
              {adding ? 'Adding…' : 'Add to my landing pages'}
            </Button>
          </>
        )
      }
    >
      <div className="grid gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div>
          <PreviewFrame previews={previews} value={preview} onChange={setPreview} title={entry.name} />
          <p className="mt-2 text-xs text-slate-500">Scripts, links and forms are disabled in the preview.</p>
        </div>
        <div className="space-y-4 text-sm">
          <dl className="divide-y divide-slate-800 rounded-md border border-slate-800">
            {[
              ['Form', entry.capture_credentials ? 'Login form; submissions are recorded' : 'No form'],
              [
                'Passwords',
                entry.capture_passwords ? 'Stored with the submission' : 'Not stored; the other form fields are kept',
              ],
              [
                'After submitting',
                entry.awareness_page_html
                  ? 'The awareness page explains that this was a simulation'
                  : entry.redirect_url
                    ? `Redirect to ${entry.redirect_url}`
                    : 'Nothing further',
              ],
            ].map(([k, v]) => (
              <div key={k} className="grid grid-cols-[7rem_1fr] gap-3 px-3 py-2.5">
                <dt className="text-slate-500">{k}</dt>
                <dd className="text-slate-200">{v}</dd>
              </div>
            ))}
          </dl>
          <p className="text-slate-400">
            Designed to go with the built-in email “{entry.name}”, but it works with any email whose link leads here.
          </p>
          {error && <Alert>{error}</Alert>}
        </div>
      </div>
    </Dialog>
  )
}
