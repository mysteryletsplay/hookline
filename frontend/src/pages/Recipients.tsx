import { useRef, useState, type ChangeEvent, type FormEvent } from 'react'
import { groupsApi, type Group, type Target } from '../lib/api'
import { errorMessage, useLoad } from '../lib/useLoad'
import { TagChips, TagFilter, TagInput } from '../components/tags'
import { filterByTags, useTags } from '../lib/tags'
import {
  Alert,
  Button,
  ConfirmDialog,
  Dialog,
  EmptyState,
  Field,
  PageHeader,
  Table,
  inputClass,
} from '../components/ui'
import { formatDate } from '../lib/format'
import { useAuth } from '../context/useAuth'

const EMAIL = /^[^\s@,;]+@[^\s@,;]+\.[^\s@,;]+$/

/**
 * Reads recipients from pasted text or a CSV file. One person per line,
 * columns separated by comma, semicolon or tab. With a header line the
 * columns are matched by name; without one the order is
 * first name, last name, email, position — or just an email address.
 */
function parseRecipients(text: string): { targets: Target[]; skipped: number } {
  const lines = text
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean)
  const split = (line: string) => line.split(/[,;\t]/).map((c) => c.trim().replace(/^"|"$/g, ''))
  let columns = { first: 0, last: 1, email: 2, position: 3 }
  if (lines.length > 0 && !lines[0].includes('@')) {
    const header = split(lines.shift()!).map((h) => h.toLowerCase())
    const find = (...names: string[]) => header.findIndex((h) => names.some((n) => h.includes(n)))
    columns = {
      first: find('first', 'vorname'),
      last: find('last', 'nachname', 'surname'),
      email: find('mail'),
      position: find('position', 'title', 'abteilung', 'department'),
    }
  }
  const targets: Target[] = []
  let skipped = 0
  for (const line of lines) {
    const cells = split(line)
    const cell = (i: number) => (i >= 0 ? (cells[i] ?? '') : '')
    const email = cells.length === 1 ? cells[0] : EMAIL.test(cell(columns.email)) ? cell(columns.email) : cells.find((c) => EMAIL.test(c))
    if (!email || !EMAIL.test(email)) {
      skipped++
      continue
    }
    targets.push(
      cells.length === 1
        ? { first_name: '', last_name: '', email, position: '' }
        : { first_name: cell(columns.first), last_name: cell(columns.last), email, position: cell(columns.position) },
    )
  }
  return { targets, skipped }
}

export default function Recipients() {
  const { data: groups, error, loading, reload } = useLoad(groupsApi.list, [] as Group[])
  const { canEdit } = useAuth()
  const [editing, setEditing] = useState<Group | 'new' | null>(null)
  const [deleting, setDeleting] = useState<Group | null>(null)
  const { tags } = useTags()
  const [tagFilter, setTagFilter] = useState<string[]>([])
  const shown = filterByTags(groups, tagFilter)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await groupsApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the group'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Recipients"
        description="Groups of people a campaign is sent to."
        actions={canEdit && <Button onClick={() => setEditing('new')}>New group</Button>}
      />
      {error && <Alert>{error}</Alert>}

      {!loading && groups.length === 0 && !error ? (
        <EmptyState
          title="No recipient groups yet"
          text="A campaign needs at least one group. Add people by hand or import a CSV list."
          action={canEdit && <Button onClick={() => setEditing('new')}>New group</Button>}
        />
      ) : (
        <>
        <TagFilter items={groups} value={tagFilter} onChange={setTagFilter} />
        <Table>
          <thead>
            <tr>
              <th>Group</th>
              <th>Recipients</th>
              <th>Last changed</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={4} className="text-slate-500">
                  Loading…
                </td>
              </tr>
            )}
            {shown.map((g) => (
              <tr key={g.id}>
                <td>
                  <button className="mr-2 font-medium text-slate-100 hover:text-indigo-400" onClick={() => setEditing(g)}>
                    {g.name}
                  </button>
                  <TagChips names={g.tags} tags={tags} />
                </td>
                <td className="font-mono text-slate-300">{g.targets?.length ?? 0}</td>
                <td className="text-slate-400">{formatDate(g.modified_date)}</td>
                <td className="text-right whitespace-nowrap">
                  <Button variant="ghost" size="sm" onClick={() => setEditing(g)}>
                    {canEdit ? 'Edit' : 'View'}
                  </Button>
                  {canEdit && (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        setDeleteError(null)
                        setDeleting(g)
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
        </>
      )}

      {editing && (
        <GroupDialog
          group={editing === 'new' ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete group"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong> and its {deleting.targets?.length ?? 0}{' '}
              recipients? Results of past campaigns are kept.
            </>
          }
          confirmLabel="Delete group"
          busy={busy}
          error={deleteError}
          onConfirm={handleDelete}
          onClose={() => setDeleting(null)}
        />
      )}
    </div>
  )
}

const emptyTarget: Target = { first_name: '', last_name: '', email: '', position: '' }

function GroupDialog({ group, onClose, onSaved }: { group: Group | null; onClose: () => void; onSaved: () => void }) {
  const { canEdit } = useAuth()
  const [name, setName] = useState(group?.name ?? '')
  const [tags, setTags] = useState<string[]>(group?.tags ?? [])
  const { tags: knownTags } = useTags()
  const [targets, setTargets] = useState<Target[]>(group?.targets ?? [])
  const [draft, setDraft] = useState<Target>(emptyTarget)
  const [paste, setPaste] = useState('')
  const [showImport, setShowImport] = useState(false)
  const [notice, setNotice] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)

  // A later entry with the same address replaces the earlier one.
  function merge(added: Target[]) {
    setTargets((current) => {
      const byEmail = new Map(current.map((t) => [t.email.toLowerCase(), t]))
      for (const t of added) byEmail.set(t.email.toLowerCase(), t)
      return [...byEmail.values()]
    })
  }

  function addDraft() {
    if (!EMAIL.test(draft.email.trim())) {
      setError('Enter a valid email address for the recipient.')
      return
    }
    setError(null)
    merge([{ ...draft, email: draft.email.trim() }])
    setDraft(emptyTarget)
  }

  function importText(text: string) {
    const { targets: parsed, skipped } = parseRecipients(text)
    if (parsed.length === 0) {
      setError('No email addresses found in the list.')
      return
    }
    setError(null)
    merge(parsed)
    setPaste('')
    setShowImport(false)
    setNotice(`Added ${parsed.length} recipients${skipped ? `, skipped ${skipped} lines without a valid address` : ''}.`)
  }

  async function handleFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    if (file) importText(await file.text())
    e.target.value = ''
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) {
      setError('Enter a name for the group.')
      return
    }
    if (targets.length === 0) {
      setError('Add at least one recipient.')
      return
    }
    setSaving(true)
    setError(null)
    try {
      if (group) {
        await groupsApi.update({ id: group.id, name: name.trim(), targets, tags })
      } else {
        await groupsApi.create({ name: name.trim(), targets, tags })
      }
      onSaved()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the group'))
      setSaving(false)
    }
  }

  const cell = `${inputClass} py-1.5`
  return (
    <Dialog
      title={group ? (canEdit ? `Edit ${group.name}` : group.name) : 'New recipient group'}
      size="lg"
      onClose={onClose}
    >
      <form onSubmit={handleSubmit} className="space-y-5">
        {/* A disabled fieldset turns every control inside it read-only. */}
        <fieldset disabled={!canEdit} className="min-w-0 space-y-5">
        <Field label="Group name">
          <input className={inputClass} value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>
        <Field label="Tags">
          <TagInput value={tags} onChange={setTags} suggestions={knownTags} disabled={!canEdit} />
        </Field>

        <div>
          <div className="mb-2 flex items-center justify-between">
            <span className="text-xs font-medium uppercase tracking-wider text-slate-400">
              Recipients <span className="font-mono text-slate-500">{targets.length}</span>
            </span>
            <div className={canEdit ? 'flex gap-2' : 'hidden'}>
              <Button variant="secondary" size="sm" onClick={() => setShowImport((s) => !s)}>
                Paste list
              </Button>
              <Button variant="secondary" size="sm" onClick={() => fileInput.current?.click()}>
                Import CSV
              </Button>
              <input ref={fileInput} type="file" accept=".csv,.txt,text/csv" className="hidden" onChange={handleFile} />
            </div>
          </div>

          {showImport && (
            <div className="mb-3 space-y-2 rounded-md border border-slate-800 bg-slate-950 p-3">
              <textarea
                className={`${inputClass} h-32 font-mono text-xs`}
                value={paste}
                onChange={(e) => setPaste(e.target.value)}
                placeholder={'First name, Last name, Email, Position\nAnna, Beispiel, anna.beispiel@example.com, Buchhaltung'}
              />
              <div className="flex items-center justify-between gap-3">
                <p className="text-xs text-slate-500">
                  One person per line, separated by comma, semicolon or tab. A line with only an email address works too.
                </p>
                <Button size="sm" onClick={() => importText(paste)} disabled={!paste.trim()}>
                  Add to group
                </Button>
              </div>
            </div>
          )}

          <div className="max-h-72 overflow-y-auto rounded-md border border-slate-800">
            <table className="w-full text-left text-sm">
              <thead className="sticky top-0 bg-slate-900 text-xs uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="px-3 py-2 font-medium">First name</th>
                  <th className="px-3 py-2 font-medium">Last name</th>
                  <th className="px-3 py-2 font-medium">Email</th>
                  <th className="px-3 py-2 font-medium">Position</th>
                  <th className="w-10" />
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800">
                {targets.map((t) => (
                  <tr key={t.email}>
                    <td className="px-3 py-1.5 text-slate-300">{t.first_name}</td>
                    <td className="px-3 py-1.5 text-slate-300">{t.last_name}</td>
                    <td className="px-3 py-1.5 font-mono text-xs text-slate-200">{t.email}</td>
                    <td className="px-3 py-1.5 text-slate-400">{t.position}</td>
                    <td className="px-2 text-right">
                      <button
                        type="button"
                        aria-label={`Remove ${t.email}`}
                        hidden={!canEdit}
                        className="rounded px-1.5 text-slate-500 hover:bg-slate-800 hover:text-red-300"
                        onClick={() => setTargets((cur) => cur.filter((x) => x.email !== t.email))}
                      >
                        ×
                      </button>
                    </td>
                  </tr>
                ))}
                <tr className={canEdit ? 'bg-slate-950' : 'hidden'}>
                  <td className="p-1.5">
                    <input
                      className={cell}
                      placeholder="First name"
                      value={draft.first_name}
                      onChange={(e) => setDraft({ ...draft, first_name: e.target.value })}
                    />
                  </td>
                  <td className="p-1.5">
                    <input
                      className={cell}
                      placeholder="Last name"
                      value={draft.last_name}
                      onChange={(e) => setDraft({ ...draft, last_name: e.target.value })}
                    />
                  </td>
                  <td className="p-1.5">
                    <input
                      className={cell}
                      placeholder="Email"
                      value={draft.email}
                      onChange={(e) => setDraft({ ...draft, email: e.target.value })}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                          e.preventDefault()
                          addDraft()
                        }
                      }}
                    />
                  </td>
                  <td className="p-1.5">
                    <input
                      className={cell}
                      placeholder="Position"
                      value={draft.position}
                      onChange={(e) => setDraft({ ...draft, position: e.target.value })}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                          e.preventDefault()
                          addDraft()
                        }
                      }}
                    />
                  </td>
                  <td className="px-2">
                    <Button variant="secondary" size="sm" onClick={addDraft}>
                      Add
                    </Button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        </fieldset>

        {notice && <Alert kind="success">{notice}</Alert>}
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            {canEdit ? 'Cancel' : 'Close'}
          </Button>
          {canEdit && (
            <Button type="submit" disabled={saving}>
              {saving ? 'Saving…' : group ? 'Save group' : 'Create group'}
            </Button>
          )}
        </div>
      </form>
    </Dialog>
  )
}
