import { useState, type ReactNode } from 'react'
import { contentPacksApi, type LibraryTemplate } from '../lib/api'
import { errorMessage } from '../lib/useLoad'
import { formatDate } from '../lib/format'
import { Alert, Button, ConfirmDialog, Dialog, EmptyState, Table } from './ui'
import HtmlPreview from './HtmlPreview'
import { ImportPackButton, TagChips, TagFilter } from './tags'
import { filterByTags, useTags } from '../lib/tags'

// Pieces shared by the Emails and Landing pages sections.

const LEVELS = { low: 1, medium: 2, high: 3 } as const
const LEVEL_LABEL = { low: 'Easy to spot', medium: 'Plausible', high: 'Hard to spot' } as const

export function Difficulty({ level }: { level: LibraryTemplate['difficulty'] }) {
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

export function CategoryChips({
  categories,
  value,
  onChange,
}: {
  categories: string[]
  value: string | null
  onChange: (category: string | null) => void
}) {
  const chip = (active: boolean) =>
    `rounded-full border px-3 py-1 text-xs font-medium transition ${
      active
        ? 'border-slate-300 bg-slate-100 text-slate-900'
        : 'border-slate-700 text-slate-400 hover:border-slate-500 hover:text-slate-200'
    }`
  return (
    <div className="flex flex-wrap gap-2">
      <button className={chip(value === null)} onClick={() => onChange(null)}>
        All
      </button>
      {categories.map((c) => (
        <button key={c} className={chip(value === c)} onClick={() => onChange(c)}>
          {c}
        </button>
      ))}
    </div>
  )
}

/** The frame around a preview, with a tab per thing that can be previewed. */
export function PreviewFrame<T extends string>({
  previews,
  value,
  onChange,
  header,
  title,
}: {
  previews: { id: T; label: string; html: string }[]
  value: T
  onChange: (id: T) => void
  header?: ReactNode
  title: string
}) {
  const current = previews.find((p) => p.id === value) ?? previews[0]
  return (
    <div className="rounded-md border border-slate-700">
      <div className="flex items-center gap-1 border-b border-slate-700 bg-slate-950 px-2 py-1.5">
        {previews.map((p) => (
          <button
            key={p.id}
            onClick={() => onChange(p.id)}
            className={`rounded px-2.5 py-1 text-xs font-medium ${
              current.id === p.id ? 'bg-slate-800 text-slate-50' : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            {p.label}
          </button>
        ))}
      </div>
      {header}
      <HtmlPreview html={current.html} title={`${title} – ${current.label}`} />
    </div>
  )
}

/**
 * A scaled-down, non-interactive rendering of a page, used as a card
 * thumbnail. The frame is laid out at desktop width and shrunk.
 */
export function Thumbnail({ html, title }: { html: string; title: string }) {
  return (
    <div className="relative h-44 overflow-hidden rounded-t-lg bg-white" aria-hidden="true">
      <div className="pointer-events-none absolute left-0 top-0 h-[440px] w-[250%] origin-top-left scale-[0.4]">
        <HtmlPreview html={html} title={title} className="h-full w-full bg-white" decorative />
      </div>
    </div>
  )
}

// ---- The user's own templates / pages ----

export function OwnList<T extends { id: number; name: string; modified_date: string; tags?: string[] }>({
  kind,
  items,
  error,
  remove,
  reload,
  detail,
  detailLabel,
  html,
  onBrowse,
  onNew,
  onEdit,
  readOnly = false,
  pack,
}: {
  kind: string
  items: T[]
  error: string | null
  remove: (id: number) => Promise<unknown>
  reload: () => void
  detail: (item: T) => string
  detailLabel: string
  html: (item: T) => string
  onBrowse: () => void
  onNew: () => void
  onEdit: (item: T) => void
  /** Hides everything that creates, changes or deletes an item. */
  readOnly?: boolean
  /** Which part of a content pack these items are; enables export and import. */
  pack?: 'templates' | 'pages'
}) {
  const { tags } = useTags()
  const [tagFilter, setTagFilter] = useState<string[]>([])
  const [selected, setSelected] = useState<number[]>([])
  const [packError, setPackError] = useState<string | null>(null)
  const shown = filterByTags(items, tagFilter)
  const chosen = selected.filter((id) => shown.some((i) => i.id === id))

  async function handleExport() {
    if (!pack) return
    setPackError(null)
    try {
      await contentPacksApi.export({ [pack]: chosen.length > 0 ? chosen : shown.map((i) => i.id) })
    } catch (err) {
      setPackError(errorMessage(err, 'Could not export the content pack'))
    }
  }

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
        text={
          readOnly
            ? 'Nothing has been created in this organization yet.'
            : 'Write your own from scratch, or take a built-in template and adapt it.'
        }
        action={
          <>
            {!readOnly && <Button onClick={onNew}>New {kind}</Button>}
            <Button variant="secondary" onClick={onBrowse}>
              Browse built-in templates
            </Button>
            {!readOnly && pack && <ImportPackButton onImported={reload} />}
          </>
        }
      />
    )
  }

  return (
    <>
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <TagFilter items={items} value={tagFilter} onChange={setTagFilter} />
        {pack && (
          <div className="ml-auto flex items-center gap-2">
            <Button variant="secondary" size="sm" onClick={() => void handleExport()} disabled={shown.length === 0}>
              {chosen.length > 0 ? `Export ${chosen.length} selected` : 'Export all as content pack'}
            </Button>
            {!readOnly && <ImportPackButton onImported={reload} />}
          </div>
        )}
      </div>
      {packError && <Alert>{packError}</Alert>}
      <Table>
        <thead>
          <tr>
            {pack && <th className="w-8" />}
            <th>Name</th>
            <th>{detailLabel}</th>
            <th>Last changed</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {shown.map((item) => (
            <tr key={item.id}>
              {pack && (
                <td>
                  <input
                    type="checkbox"
                    aria-label={`Select ${item.name} for export`}
                    checked={selected.includes(item.id)}
                    onChange={(e) =>
                      setSelected(e.target.checked ? [...selected, item.id] : selected.filter((id) => id !== item.id))
                    }
                  />
                </td>
              )}
              <td>
                <button
                  className="mr-2 font-medium text-slate-100 hover:text-indigo-400"
                  onClick={() => (readOnly ? setViewing(item) : onEdit(item))}
                >
                  {item.name}
                </button>
                <TagChips names={item.tags} tags={tags} />
              </td>
              <td className="text-slate-400">{detail(item)}</td>
              <td className="text-slate-400">{formatDate(item.modified_date)}</td>
              <td className="text-right whitespace-nowrap">
                {!readOnly && (
                  <Button variant="ghost" size="sm" onClick={() => onEdit(item)}>
                    Edit
                  </Button>
                )}
                <Button variant="ghost" size="sm" onClick={() => setViewing(item)}>
                  Preview
                </Button>
                {!readOnly && (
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
                )}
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
