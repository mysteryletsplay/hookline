import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'
import { organizationsApi, type Organization } from '../lib/api'
import { errorMessage, useLoad } from '../lib/useLoad'
import { Alert, Button, ConfirmDialog, Dialog, Field, PageHeader, Table, inputClass } from '../components/ui'
import { formatDate } from '../lib/format'

export default function Organizations() {
  const { openOrganization } = useAuth()
  const navigate = useNavigate()
  const { data: orgs, error, loading, reload } = useLoad(organizationsApi.list, [] as Organization[])
  const [editing, setEditing] = useState<Organization | 'new' | null>(null)
  const [deleting, setDeleting] = useState<Organization | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await organizationsApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the organization'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Organizations"
        description="The companies on this instance. Each has its own logins, recipients, emails, landing pages and campaigns. Open one to work inside it."
        actions={<Button onClick={() => setEditing('new')}>New organization</Button>}
      />
      {error && <Alert>{error}</Alert>}

      <Table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Slug</th>
            <th>Created</th>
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
          {orgs.map((o) => (
            <tr key={o.id}>
              <td className="font-medium text-slate-100">{o.name}</td>
              <td className="font-mono text-xs text-slate-400">{o.slug}</td>
              <td className="text-slate-400">{formatDate(o.created_date)}</td>
              <td className="text-right whitespace-nowrap">
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => {
                    openOrganization(o)
                    navigate('/')
                  }}
                >
                  Open
                </Button>
                <Button variant="ghost" size="sm" onClick={() => setEditing(o)}>
                  Rename
                </Button>
                {o.slug !== 'default' && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setDeleteError(null)
                      setDeleting(o)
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

      {editing && (
        <OrganizationDialog
          org={editing === 'new' ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete organization"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong>? Its campaigns, results, recipients,
              emails, landing pages and sending profiles are deleted with it. An organization that still has logins
              cannot be deleted.
            </>
          }
          confirmLabel="Delete"
          busy={busy}
          error={deleteError}
          onConfirm={handleDelete}
          onClose={() => setDeleting(null)}
        />
      )}
    </div>
  )
}

function OrganizationDialog({
  org,
  onClose,
  onSaved,
}: {
  org: Organization | null
  onClose: () => void
  onSaved: () => void
}) {
  const [name, setName] = useState(org?.name ?? '')
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) {
      setError('Enter a name for the organization.')
      return
    }
    setSaving(true)
    setError(null)
    try {
      if (org) {
        await organizationsApi.update(org.id, { name: name.trim() })
      } else {
        await organizationsApi.create({ name: name.trim() })
      }
      onSaved()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the organization'))
      setSaving(false)
    }
  }

  return (
    <Dialog title={org ? 'Rename organization' : 'New organization'} size="sm" onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <Field label="Name" hint={org ? undefined : 'The slug is derived from the name.'}>
          <input className={inputClass} value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? 'Saving…' : org ? 'Save' : 'Create organization'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
