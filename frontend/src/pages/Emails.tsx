import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { contentPacksApi, libraryApi, templatesApi, type EmailTemplate, type LibraryImportResult, type LibraryTemplate } from '../lib/api'
import { errorMessage, useLoad } from '../lib/useLoad'
import { escapeHtml } from '../lib/format'
import { Alert, Badge, Button, Checkbox, Dialog, PageHeader, Tabs } from '../components/ui'
import { CategoryChips, Difficulty, OwnList, PreviewFrame } from '../components/libraryParts'
import { TemplateEditor, type TemplateSeed } from '../components/TemplateEditors'
import { useAuth } from '../context/useAuth'

type TabId = 'builtin' | 'own'
type Editing = { template: EmailTemplate | null; seed?: TemplateSeed }

export default function Emails() {
  const [tab, setTab] = useState<TabId>('builtin')
  const library = useLoad(libraryApi.list, [] as LibraryTemplate[])
  const own = useLoad(templatesApi.list, [] as EmailTemplate[])
  const [editing, setEditing] = useState<Editing | null>(null)
  const { canEdit } = useAuth()

  return (
    <div className="space-y-6">
      <PageHeader
        title="Emails"
        description="The phishing emails a campaign sends. Start from a built-in template or write your own."
        actions={canEdit && <Button onClick={() => setEditing({ template: null })}>Create email</Button>}
      />
      <Tabs
        value={tab}
        onChange={setTab}
        tabs={[
          { id: 'builtin', label: 'Built-in templates', count: library.data.length },
          { id: 'own', label: 'Created by you', count: own.data.length },
        ]}
      />
      {tab === 'builtin' && (
        <BuiltinEmails
          entries={library.data}
          loading={library.loading}
          error={library.error}
          onAdded={own.reload}
          onCustomize={(seed) => setEditing({ template: null, seed })}
        />
      )}
      {tab === 'own' && (
        <OwnList
          kind="email"
          pack="templates"
          readOnly={!canEdit}
          items={own.data}
          error={own.error}
          remove={templatesApi.remove}
          reload={own.reload}
          detail={(t) => t.subject}
          detailLabel="Subject"
          onNew={() => setEditing({ template: null })}
          onEdit={(template) => setEditing({ template })}
          html={(t) => t.html || `<pre style="font:14px system-ui;white-space:pre-wrap;padding:16px">${escapeHtml(t.text)}</pre>`}
          onBrowse={() => setTab('builtin')}
        />
      )}
      {editing && canEdit && (
        <TemplateEditor
          template={editing.template}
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

function BuiltinEmails({
  entries,
  loading,
  error,
  onAdded,
  onCustomize,
}: {
  entries: LibraryTemplate[]
  loading: boolean
  error: string | null
  onAdded: () => void
  onCustomize: (seed: TemplateSeed) => void
}) {
  const [category, setCategory] = useState<string | null>(null)
  const [open, setOpen] = useState<LibraryTemplate | null>(null)
  const categories = useMemo(() => [...new Set(entries.map((e) => e.category))], [entries])
  const shown = category ? entries.filter((e) => e.category === category) : entries

  if (loading) return <p className="text-sm text-slate-400">Loading…</p>

  return (
    <div className="space-y-5">
      {error && <Alert>{error}</Alert>}
      <CategoryChips categories={categories} value={category} onChange={setCategory} />
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {shown.map((e) => (
          <button
            key={e.key}
            onClick={() => setOpen(e)}
            className="group flex flex-col rounded-lg border border-slate-800 bg-slate-900 text-left transition hover:border-slate-600"
          >
            {/* The email as it would sit in an inbox. */}
            <div className="border-b border-slate-800 px-4 py-3">
              <div className="flex items-center justify-between gap-3">
                <span className="truncate font-mono text-[11px] uppercase tracking-wider text-slate-500">
                  {e.category}
                </span>
                <Difficulty level={e.difficulty} />
              </div>
              <p className="mt-2 line-clamp-2 text-[15px] font-medium leading-snug text-slate-50 group-hover:text-indigo-300">
                {e.subject}
              </p>
            </div>
            <div className="flex flex-1 flex-col px-4 py-3">
              <p className="text-sm font-medium text-slate-200">{e.name}</p>
              <p className="mt-1 line-clamp-3 text-sm text-slate-400">{e.description}</p>
              <div className="mt-auto flex flex-wrap gap-1.5 pt-3">
                {e.has_landing_page ? <Badge>Matching landing page</Badge> : <Badge>Reply-based, no link target</Badge>}
                {e.follow_up_email_html && <Badge>Follow-up email</Badge>}
              </div>
            </div>
          </button>
        ))}
      </div>
      {open && (
        <BuiltinEmailDialog
          entry={open}
          onClose={() => setOpen(null)}
          onAdded={onAdded}
          onCustomize={(seed) => {
            setOpen(null)
            onCustomize(seed)
          }}
        />
      )}
    </div>
  )
}

function BuiltinEmailDialog({
  entry,
  onClose,
  onAdded,
  onCustomize,
}: {
  entry: LibraryTemplate
  onClose: () => void
  onAdded: () => void
  onCustomize: (seed: TemplateSeed) => void
}) {
  const { canEdit } = useAuth()
  const [preview, setPreview] = useState<'email' | 'followup'>('email')
  const [withPage, setWithPage] = useState(entry.has_landing_page)
  const [adding, setAdding] = useState(false)
  const [result, setResult] = useState<LibraryImportResult | null>(null)
  const [error, setError] = useState<string | null>(null)

  const previews = [
    { id: 'email' as const, label: 'Email', html: entry.email_html },
    ...(entry.follow_up_email_html
      ? [{ id: 'followup' as const, label: 'Follow-up email', html: entry.follow_up_email_html }]
      : []),
  ]

  async function handleAdd() {
    setAdding(true)
    setError(null)
    try {
      setResult(await libraryApi.import(entry.key, withPage ? undefined : 'email'))
      onAdded()
    } catch (err) {
      setError(errorMessage(err, 'Could not add the email'))
    } finally {
      setAdding(false)
    }
  }

  const heading = 'mb-2 font-mono text-[11px] font-medium uppercase tracking-wider text-slate-500'
  return (
    <Dialog
      title={entry.name}
      description={entry.description}
      size="xl"
      onClose={onClose}
      footer={
        !canEdit ? (
          <Button variant="secondary" onClick={onClose}>
            Close
          </Button>
        ) : result ? (
          <>
            <span className="mr-auto text-sm text-emerald-300">
              Added “{result.template_name}” to your emails
              {result.page_name ? ` and “${result.page_name}” to your landing pages` : ''}.
            </span>
            <Button variant="secondary" onClick={onClose}>
              Close
            </Button>
            <Link to="/campaigns?new=1">
              <Button>Create campaign</Button>
            </Link>
          </>
        ) : (
          <>
            {entry.has_landing_page && (
              <div className="mr-auto">
                <Checkbox label="Also add its matching landing page" checked={withPage} onChange={setWithPage} />
              </div>
            )}
            <Button
              variant="secondary"
              onClick={() =>
                onCustomize({
                  name: `${entry.name} (custom)`,
                  subject: entry.subject,
                  html: entry.email_html,
                  text: entry.email_text,
                })
              }
            >
              Customize first
            </Button>
            <Button onClick={handleAdd} disabled={adding}>
              {adding ? 'Adding…' : 'Add to my emails'}
            </Button>
          </>
        )
      }
    >
      <div className="grid gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div>
          <PreviewFrame
            previews={previews}
            value={preview}
            onChange={setPreview}
            title={entry.name}
            header={
              preview === 'email' && (
                <dl className="space-y-0.5 border-b border-slate-700 bg-slate-950 px-3 py-2 text-xs">
                  <div className="flex gap-2">
                    <dt className="w-14 shrink-0 text-slate-500">Subject</dt>
                    <dd className="font-medium text-slate-100">{entry.subject}</dd>
                  </div>
                  {entry.envelope_sender_hint && (
                    <div className="flex gap-2">
                      <dt className="w-14 shrink-0 text-slate-500">Sender</dt>
                      <dd className="text-slate-300">{entry.envelope_sender_hint}</dd>
                    </div>
                  )}
                </dl>
              )
            }
          />
          <p className="mt-2 text-xs text-slate-500">
            Preview with sample data (Anna Beispiel). Links are disabled here.
          </p>
        </div>

        <div className="space-y-5 text-sm">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <Badge>{entry.category}</Badge>
            <Difficulty level={entry.difficulty} />
            <Button
              variant="ghost"
              size="sm"
              className="ml-auto"
              onClick={() =>
                contentPacksApi
                  .export({ library: [entry.key] }, `hookline-${entry.key}.json`)
                  .catch((err) => setError(errorMessage(err, 'Could not export the content pack')))
              }
            >
              Export as content pack
            </Button>
          </div>

          <section>
            <h3 className={heading}>What recipients should notice</h3>
            <ol className="space-y-2">
              {entry.awareness_red_flags.map((flag, i) => (
                <li key={i} className="flex gap-2.5 text-slate-300">
                  <span className="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-slate-800 font-mono text-[11px] text-indigo-300">
                    {i + 1}
                  </span>
                  <span>{flag}</span>
                </li>
              ))}
            </ol>
          </section>

          <details className="group rounded-md border border-slate-800">
            <summary className="flex cursor-pointer items-center justify-between px-3 py-2.5 font-medium text-slate-200">
              Operator notes
              <span className="text-xs font-normal text-slate-500 group-open:hidden">show</span>
            </summary>
            <div className="space-y-4 border-t border-slate-800 px-3 py-3">
              {entry.osint_tips.length > 0 && (
                <div>
                  <h4 className={heading}>Fitting it to the organization</h4>
                  <ul className="list-disc space-y-1 pl-4 text-slate-300">
                    {entry.osint_tips.map((tip, i) => (
                      <li key={i}>{tip}</li>
                    ))}
                  </ul>
                </div>
              )}
              {entry.pretext_notes && (
                <div>
                  <h4 className={heading}>Timing</h4>
                  <p className="text-slate-300">{entry.pretext_notes}</p>
                </div>
              )}
              <p className="text-xs text-slate-500">For authorized awareness simulations only.</p>
            </div>
          </details>

          {error && <Alert>{error}</Alert>}
        </div>
      </div>
    </Dialog>
  )
}
