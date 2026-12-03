import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import {
  libraryApi,
  pagesApi,
  templatesApi,
  type EmailTemplate,
  type LandingPage,
  type LibraryImportResult,
  type LibraryTemplate,
} from '../lib/api'
import { errorMessage, useLoad } from '../lib/useLoad'
import {
  Alert,
  Badge,
  Button,
  ConfirmDialog,
  Dialog,
  EmptyState,
  PageHeader,
  Table,
  Tabs,
} from '../components/ui'
import HtmlPreview from '../components/HtmlPreview'
import { PageEditor, TemplateEditor } from '../components/TemplateEditors'
import { formatDate } from '../lib/format'

function escapeHtml(text: string): string {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

const LEVELS = { low: 1, medium: 2, high: 3 } as const
const LEVEL_LABEL = { low: 'Easy to spot', medium: 'Plausible', high: 'Hard to spot' } as const

function Difficulty({ level }: { level: LibraryTemplate['difficulty'] }) {
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-slate-400" title={`Difficulty: ${level}`}>
      <span className="flex gap-0.5" aria-hidden="true">
        {[1, 2, 3].map((i) => (
          <span key={i} className={`h-2.5 w-1 rounded-sm ${i <= LEVELS[level] ? 'bg-indigo-500' : 'bg-slate-700'}`} />
        ))}
      </span>
      {LEVEL_LABEL[level]}
    </span>
  )
}

type TabId = 'library' | 'templates' | 'pages'

export default function Library() {
  const [tab, setTab] = useState<TabId>('library')
  const library = useLoad(libraryApi.list, [] as LibraryTemplate[])
  const templates = useLoad(templatesApi.list, [] as EmailTemplate[])
  const pages = useLoad(pagesApi.list, [] as LandingPage[])

  const [editingTemplate, setEditingTemplate] = useState<EmailTemplate | 'new' | null>(null)
  const [editingPage, setEditingPage] = useState<LandingPage | 'new' | null>(null)

  function reloadOwn() {
    templates.reload()
    pages.reload()
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Templates"
        description="Ready-made scenarios to import, and the email templates and landing pages you already have."
      />
      <Tabs
        value={tab}
        onChange={setTab}
        tabs={[
          { id: 'library', label: 'Scenario library', count: library.data.length },
          { id: 'templates', label: 'My email templates', count: templates.data.length },
          { id: 'pages', label: 'My landing pages', count: pages.data.length },
        ]}
      />
      {tab === 'library' && (
        <ScenarioLibrary entries={library.data} loading={library.loading} error={library.error} onImported={reloadOwn} />
      )}
      {tab === 'templates' && (
        <OwnList
          kind="email template"
          items={templates.data}
          error={templates.error}
          remove={templatesApi.remove}
          reload={templates.reload}
          detail={(t) => t.subject}
          onNew={() => setEditingTemplate('new')}
          onEdit={setEditingTemplate}
          html={(t) => t.html || `<pre style="font:14px system-ui;white-space:pre-wrap;padding:16px">${escapeHtml(t.text)}</pre>`}
          onBrowse={() => setTab('library')}
        />
      )}
      {tab === 'pages' && (
        <OwnList
          kind="landing page"
          items={pages.data}
          error={pages.error}
          remove={pagesApi.remove}
          reload={pages.reload}
          detail={(p) =>
            [p.capture_credentials && 'records submissions', p.awareness_enabled && 'shows awareness page']
              .filter(Boolean)
              .join(' · ') || 'static page'
          }
          onNew={() => setEditingPage('new')}
          onEdit={setEditingPage}
          html={(p) => p.html}
          onBrowse={() => setTab('library')}
        />
      )}
      {editingTemplate && (
        <TemplateEditor
          template={editingTemplate === 'new' ? null : editingTemplate}
          onClose={() => setEditingTemplate(null)}
          onSaved={() => {
            setEditingTemplate(null)
            templates.reload()
          }}
        />
      )}
      {editingPage && (
        <PageEditor
          page={editingPage === 'new' ? null : editingPage}
          onClose={() => setEditingPage(null)}
          onSaved={() => {
            setEditingPage(null)
            pages.reload()
          }}
        />
      )}
    </div>
  )
}

// ---- Scenario library ----

function ScenarioLibrary({
  entries,
  loading,
  error,
  onImported,
}: {
  entries: LibraryTemplate[]
  loading: boolean
  error: string | null
  onImported: () => void
}) {
  const [category, setCategory] = useState<string | null>(null)
  const [open, setOpen] = useState<LibraryTemplate | null>(null)
  const categories = useMemo(() => [...new Set(entries.map((e) => e.category))], [entries])
  const shown = category ? entries.filter((e) => e.category === category) : entries

  if (loading) return <p className="text-sm text-slate-400">Loading…</p>

  const chip = (active: boolean) =>
    `rounded-full border px-3 py-1 text-xs font-medium transition ${
      active ? 'border-slate-300 bg-slate-100 text-slate-900' : 'border-slate-700 text-slate-400 hover:border-slate-500 hover:text-slate-200'
    }`

  return (
    <div className="space-y-5">
      {error && <Alert>{error}</Alert>}
      <div className="flex flex-wrap gap-2">
        <button className={chip(category === null)} onClick={() => setCategory(null)}>
          All
        </button>
        {categories.map((c) => (
          <button key={c} className={chip(category === c)} onClick={() => setCategory(c)}>
            {c}
          </button>
        ))}
      </div>

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {shown.map((e) => (
          <button
            key={e.key}
            onClick={() => setOpen(e)}
            className="group flex flex-col rounded-lg border border-slate-800 bg-slate-900 text-left transition hover:border-slate-600"
          >
            {/* The scenario as it would sit in an inbox. */}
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
                <Badge>{e.has_landing_page ? 'Email + landing page' : 'Email only'}</Badge>
                {e.capture_credentials && <Badge>Login form</Badge>}
                {e.follow_up_email_html && <Badge>Follow-up email</Badge>}
              </div>
            </div>
          </button>
        ))}
      </div>

      {open && <ScenarioDialog entry={open} onClose={() => setOpen(null)} onImported={onImported} />}
    </div>
  )
}

type PreviewId = 'email' | 'page' | 'followup'

function ScenarioDialog({
  entry,
  onClose,
  onImported,
}: {
  entry: LibraryTemplate
  onClose: () => void
  onImported: () => void
}) {
  const [preview, setPreview] = useState<PreviewId>('email')
  const [importing, setImporting] = useState(false)
  const [result, setResult] = useState<LibraryImportResult | null>(null)
  const [error, setError] = useState<string | null>(null)

  const previews: { id: PreviewId; label: string; html: string }[] = [
    { id: 'email', label: 'Email', html: entry.email_html },
    ...(entry.landing_page_html ? [{ id: 'page' as const, label: 'Landing page', html: entry.landing_page_html }] : []),
    ...(entry.follow_up_email_html
      ? [{ id: 'followup' as const, label: 'Follow-up email', html: entry.follow_up_email_html }]
      : []),
  ]
  const current = previews.find((p) => p.id === preview) ?? previews[0]

  async function handleImport() {
    setImporting(true)
    setError(null)
    try {
      setResult(await libraryApi.import(entry.key))
      onImported()
    } catch (err) {
      setError(errorMessage(err, 'Import failed'))
    } finally {
      setImporting(false)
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
        result ? (
          <>
            <span className="mr-auto text-sm text-emerald-300">
              Imported as &ldquo;{result.template_name}&rdquo;
              {result.page_name ? ` with landing page “${result.page_name}”` : ''}.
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
            <span className="mr-auto text-xs text-slate-500">
              Importing makes your own editable copy; the library entry stays as it is.
            </span>
            <Button variant="secondary" onClick={onClose}>
              Close
            </Button>
            <Button onClick={handleImport} disabled={importing}>
              {importing ? 'Importing…' : 'Import scenario'}
            </Button>
          </>
        )
      }
    >
      <div className="grid gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <div>
          <div className="rounded-md border border-slate-700">
            <div className="flex items-center gap-1 border-b border-slate-700 bg-slate-950 px-2 py-1.5">
              {previews.map((p) => (
                <button
                  key={p.id}
                  onClick={() => setPreview(p.id)}
                  className={`rounded px-2.5 py-1 text-xs font-medium ${
                    current.id === p.id ? 'bg-slate-800 text-slate-50' : 'text-slate-400 hover:text-slate-200'
                  }`}
                >
                  {p.label}
                </button>
              ))}
            </div>
            {current.id === 'email' && (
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
            )}
            <HtmlPreview html={current.html} title={`${entry.name} – ${current.label}`} />
          </div>
          <p className="mt-2 text-xs text-slate-500">
            Preview with sample data (Anna Beispiel). Links and forms are disabled here.
          </p>
        </div>

        <div className="space-y-5 text-sm">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <Badge>{entry.category}</Badge>
            <Difficulty level={entry.difficulty} />
          </div>

          <section>
            <h3 className={heading}>What recipients should have noticed</h3>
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

// ---- The user's own templates / pages ----

function OwnList<T extends { id: number; name: string; modified_date: string }>({
  kind,
  items,
  error,
  remove,
  reload,
  detail,
  html,
  onBrowse,
  onNew,
  onEdit,
}: {
  kind: string
  items: T[]
  error: string | null
  remove: (id: number) => Promise<unknown>
  reload: () => void
  detail: (item: T) => string
  html: (item: T) => string
  onBrowse: () => void
  onNew: () => void
  onEdit: (item: T) => void
}) {
  const [viewing, setViewing] = useState<T | null>(null)
  const [deleting, setDeleting] = useState<T | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, `Could not delete the ${kind}`))
    } finally {
      setBusy(false)
    }
  }

  if (error) return <Alert>{error}</Alert>
  if (items.length === 0) {
    return (
      <EmptyState
        title={`No ${kind}s yet`}
        text="Write your own, or import a scenario from the library and adapt it."
        action={
          <>
            <Button onClick={onNew}>New {kind}</Button>
            <Button variant="secondary" onClick={onBrowse}>
              Browse the library
            </Button>
          </>
        }
      />
    )
  }

  return (
    <>
      <div className="flex justify-end">
        <Button onClick={onNew}>New {kind}</Button>
      </div>
      <Table>
        <thead>
          <tr>
            <th>Name</th>
            <th>{kind === 'email template' ? 'Subject' : 'Behaviour'}</th>
            <th>Last changed</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {items.map((item) => (
            <tr key={item.id}>
              <td>
                <button className="font-medium text-slate-100 hover:text-indigo-400" onClick={() => onEdit(item)}>
                  {item.name}
                </button>
              </td>
              <td className="text-slate-400">{detail(item)}</td>
              <td className="text-slate-400">{formatDate(item.modified_date)}</td>
              <td className="text-right whitespace-nowrap">
                <Button variant="ghost" size="sm" onClick={() => onEdit(item)}>
                  Edit
                </Button>
                <Button variant="ghost" size="sm" onClick={() => setViewing(item)}>
                  Preview
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setDeleteError(null)
                    setDeleting(item)
                  }}
                >
                  Delete
                </Button>
              </td>
            </tr>
          ))}
        </tbody>
      </Table>
      {viewing && (
        <Dialog title={viewing.name} description={detail(viewing)} size="lg" onClose={() => setViewing(null)}>
          <div className="rounded-md border border-slate-700">
            <HtmlPreview html={html(viewing)} title={viewing.name} />
          </div>
        </Dialog>
      )}
      {deleting && (
        <ConfirmDialog
          title={`Delete ${kind}`}
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong>? Campaigns that already ran keep their
              results.
            </>
          }
          confirmLabel="Delete"
          busy={busy}
          error={deleteError}
          onConfirm={handleDelete}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  )
}
