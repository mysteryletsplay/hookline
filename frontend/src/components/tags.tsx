import { useId, useRef, useState, type KeyboardEvent } from 'react'
import { contentPacksApi, type ContentPackImportResult, type Tag } from '../lib/api'
import { errorMessage } from '../lib/useLoad'
import { Alert, Button, Dialog } from './ui'

// Tags of the organization, and the content pack import, as the list pages
// share them.

const MAX_TAGS = 20
const MAX_LENGTH = 64

function chipStyle(color: string | undefined) {
  return color ? { borderColor: color, color } : undefined
}

/** The tags of one object, as small labels. Renders nothing without tags. */
export function TagChips({ names, tags = [] }: { names: string[] | undefined; tags?: Tag[] }) {
  if (!names || names.length === 0) return null
  const colors = new Map(tags.map((t) => [t.name.toLowerCase(), t.color]))
  return (
    <span className="inline-flex flex-wrap gap-1 align-middle">
      {names.map((n) => (
        <span
          key={n}
          className="rounded-full border border-slate-700 px-2 py-0.5 text-[11px] leading-4 text-slate-300"
          style={chipStyle(colors.get(n.toLowerCase()))}
        >
          {n}
        </span>
      ))}
    </span>
  )
}

/** Chips to narrow a list by tag. Shows the tags the given items actually carry. */
export function TagFilter<T extends { tags?: string[] }>({
  items,
  value,
  onChange,
}: {
  items: T[]
  value: string[]
  onChange: (selected: string[]) => void
}) {
  const names = [...new Map(items.flatMap((i) => i.tags ?? []).map((t) => [t.toLowerCase(), t])).values()].sort((a, b) =>
    a.localeCompare(b),
  )
  if (names.length === 0) return null
  const chip = (active: boolean) =>
    `rounded-full border px-2.5 py-0.5 text-xs font-medium transition ${
      active
        ? 'border-slate-300 bg-slate-100 text-slate-900'
        : 'border-slate-700 text-slate-400 hover:border-slate-500 hover:text-slate-200'
    }`
  return (
    <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label="Filter by tag">
      <span className="mr-1 text-xs text-slate-500">Tags</span>
      {names.map((n) => {
        const active = value.includes(n)
        return (
          <button
            key={n}
            type="button"
            aria-pressed={active}
            className={chip(active)}
            onClick={() => onChange(active ? value.filter((v) => v !== n) : [...value, n])}
          >
            {n}
          </button>
        )
      })}
      {value.length > 0 && (
        <button type="button" className="ml-1 text-xs text-slate-500 hover:text-slate-200" onClick={() => onChange([])}>
          Clear
        </button>
      )}
    </div>
  )
}

/** Edits the tags of one object: type a name and press Enter or comma. */
export function TagInput({
  value,
  onChange,
  suggestions = [],
  disabled = false,
}: {
  value: string[]
  onChange: (tags: string[]) => void
  suggestions?: Tag[]
  disabled?: boolean
}) {
  const [draft, setDraft] = useState('')
  const listId = useId()
  const has = (name: string) => value.some((v) => v.toLowerCase() === name.toLowerCase())

  function add(raw: string) {
    const name = raw.trim().slice(0, MAX_LENGTH)
    setDraft('')
    if (!name || has(name) || value.length >= MAX_TAGS) return
    // An existing tag keeps its spelling.
    const known = suggestions.find((s) => s.name.toLowerCase() === name.toLowerCase())
    onChange([...value, known ? known.name : name])
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault()
      add(draft)
    } else if (e.key === 'Backspace' && draft === '' && value.length > 0) {
      onChange(value.slice(0, -1))
    }
  }

  return (
    <div className="flex min-h-[38px] flex-wrap items-center gap-1.5 rounded-md border border-slate-700 bg-slate-950 px-2 py-1.5 focus-within:border-indigo-500">
      {value.map((t) => (
        <span
          key={t}
          className="inline-flex items-center gap-1 rounded-full border border-slate-600 py-0.5 pl-2 pr-1 text-xs text-slate-200"
        >
          {t}
          {!disabled && (
            <button
              type="button"
              aria-label={`Remove tag ${t}`}
              className="rounded-full px-1 text-slate-500 hover:text-slate-100"
              onClick={() => onChange(value.filter((v) => v !== t))}
            >
              ×
            </button>
          )}
        </span>
      ))}
      {!disabled && value.length < MAX_TAGS && (
        <>
          <input
            className="min-w-[8rem] flex-1 bg-transparent px-1 text-sm text-slate-100 outline-none placeholder:text-slate-600"
            placeholder={value.length === 0 ? 'Add a tag, press Enter' : ''}
            value={draft}
            list={listId}
            maxLength={MAX_LENGTH}
            onChange={(e) => setDraft(e.target.value)}
            onKeyDown={onKeyDown}
            onBlur={() => add(draft)}
            aria-label="Add a tag"
          />
          <datalist id={listId}>
            {suggestions
              .filter((s) => !has(s.name))
              .map((s) => (
                <option key={s.id} value={s.name} />
              ))}
          </datalist>
        </>
      )}
    </div>
  )
}

/** A button that reads a content pack file and imports it, then reports what happened. */
export function ImportPackButton({ onImported }: { onImported: () => void }) {
  const input = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<ContentPackImportResult | null>(null)

  async function handleFile(file: File | undefined) {
    if (!file) return
    setBusy(true)
    setError(null)
    try {
      let pack: unknown
      try {
        pack = JSON.parse(await file.text())
      } catch {
        throw new Error('This file is not a content pack: it is not valid JSON.')
      }
      setResult(await contentPacksApi.import(pack))
      onImported()
    } catch (err) {
      setError(errorMessage(err, 'Could not import the content pack'))
    } finally {
      setBusy(false)
      if (input.current) input.current.value = ''
    }
  }

  return (
    <>
      <input
        ref={input}
        type="file"
        accept="application/json,.json"
        className="hidden"
        onChange={(e) => void handleFile(e.target.files?.[0])}
      />
      <Button variant="secondary" size="sm" onClick={() => input.current?.click()} disabled={busy}>
        {busy ? 'Importing…' : 'Import content pack'}
      </Button>
      {(error || result) && (
        <Dialog
          title="Content pack import"
          size="md"
          onClose={() => {
            setError(null)
            setResult(null)
          }}
        >
          {error && <Alert>{error}</Alert>}
          {result && (
            <div className="space-y-3 text-sm text-slate-300">
              <p>
                Imported {result.templates_imported.length} {result.templates_imported.length === 1 ? 'email' : 'emails'}{' '}
                and {result.pages_imported.length} {result.pages_imported.length === 1 ? 'landing page' : 'landing pages'}{' '}
                into this organization.
              </p>
              {result.renamed.length > 0 && (
                <div>
                  <p className="font-medium text-slate-100">Renamed, because the name was taken:</p>
                  <ul className="mt-1 list-disc pl-5">
                    {result.renamed.map((r) => (
                      <li key={r.new}>
                        {r.original} → {r.new}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              {result.errors.length > 0 && (
                <Alert>
                  <p className="font-medium">Not imported:</p>
                  <ul className="mt-1 list-disc pl-5">
                    {result.errors.map((e) => (
                      <li key={e}>{e}</li>
                    ))}
                  </ul>
                </Alert>
              )}
            </div>
          )}
        </Dialog>
      )}
    </>
  )
}
