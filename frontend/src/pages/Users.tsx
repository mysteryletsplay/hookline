import { useState, type FormEvent } from 'react'
import { organizationsApi, securityKeysApi, usersApi, ROLES, type Organization, type User } from '../lib/api'
import { useAuth } from '../context/useAuth'
import { errorMessage, useLoad } from '../lib/useLoad'
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  ConfirmDialog,
  Dialog,
  Field,
  PageHeader,
  Table,
  inputClass,
} from '../components/ui'
import { formatDate } from '../lib/format'

export default function Users() {
  const { user: me, isSuperAdmin, activeOrg } = useAuth()
  const { data: allUsers, error, loading, reload } = useLoad(usersApi.list, [] as User[])
  // Inside an opened organization only its own logins are of interest.
  const users = activeOrg ? allUsers.filter((u) => u.organization_id === activeOrg.id) : allUsers
  // Only a Super Admin may list organizations; an Org Admin's users all
  // belong to their own one.
  const { data: orgs } = useLoad(
    () => (isSuperAdmin ? organizationsApi.list() : Promise.resolve([] as Organization[])),
    [] as Organization[],
  )
  const [editing, setEditing] = useState<User | 'new' | null>(null)
  const [deleting, setDeleting] = useState<User | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [resetting, setResetting] = useState<User | null>(null)
  const [resetError, setResetError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleReset() {
    if (!resetting) return
    setBusy(true)
    setResetError(null)
    try {
      await securityKeysApi.resetUser(resetting.id)
      setResetting(null)
      reload()
    } catch (err) {
      setResetError(errorMessage(err, 'Could not reset the security keys'))
    } finally {
      setBusy(false)
    }
  }

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await usersApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the user'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Users"
        description={
          activeOrg
            ? `The logins of ${activeOrg.name}.`
            : isSuperAdmin
              ? 'Every account on this instance, across all organizations.'
            : 'The accounts in your organization.'
        }
        actions={<Button onClick={() => setEditing('new')}>Add user</Button>}
      />
      {error && <Alert>{error}</Alert>}

      <Table>
        <thead>
          <tr>
            <th>Username</th>
            <th>Role</th>
            <th>Organization</th>
            <th>Last sign-in</th>
            <th>Security keys</th>
            <th>Status</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {loading && (
            <tr>
              <td colSpan={6} className="text-slate-500">
                Loading…
              </td>
            </tr>
          )}
          {users.map((u) => (
            <tr key={u.id}>
              <td className="font-medium text-slate-100">
                {u.username}
                {u.id === me?.id && <span className="ml-2 text-xs font-normal text-slate-500">you</span>}
              </td>
              <td className="text-slate-300">{u.role?.name}</td>
              <td className="text-slate-400">{u.organization?.name ?? '—'}</td>
              <td className="text-slate-400">{formatDate(u.last_login)}</td>
              <td className="text-slate-400">{u.security_keys ? u.security_keys : '—'}</td>
              <td>
                {u.account_locked ? (
                  <Badge tone="bad">Locked</Badge>
                ) : u.password_change_required ? (
                  <Badge tone="accent">Must set password</Badge>
                ) : (
                  <Badge tone="good">Active</Badge>
                )}
              </td>
              <td className="text-right whitespace-nowrap">
                <Button variant="ghost" size="sm" onClick={() => setEditing(u)}>
                  Edit
                </Button>
                {u.id !== me?.id && !!u.security_keys && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setResetError(null)
                      setResetting(u)
                    }}
                  >
                    Reset keys
                  </Button>
                )}
                {u.id !== me?.id && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setDeleteError(null)
                      setDeleting(u)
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
        <UserDialog
          user={editing === 'new' ? null : editing}
          orgs={orgs}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
      {resetting && (
        <ConfirmDialog
          title="Reset security keys"
          text={
            <>
              Remove every security key of <strong className="text-slate-100">{resetting.username}</strong> and sign
              them out? They then sign in with their password and, where a key is required, register a new one at
              that sign-in. Do this only when you are sure who is asking: until then the password alone opens the
              account.
            </>
          }
          confirmLabel="Reset keys"
          busy={busy}
          error={resetError}
          onConfirm={handleReset}
          onClose={() => setResetting(null)}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete user"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.username}</strong>? Their campaigns, templates and
              groups are deleted with the account.
            </>
          }
          confirmLabel="Delete user"
          busy={busy}
          error={deleteError}
          onConfirm={handleDelete}
          onClose={() => setDeleting(null)}
        />
      )}
    </div>
  )
}

function UserDialog({
  user,
  orgs,
  onClose,
  onSaved,
}: {
  user: User | null
  orgs: Organization[]
  onClose: () => void
  onSaved: () => void
}) {
  const { user: me, isSuperAdmin, workingOrgId } = useAuth()
  const isSelf = user?.id === me?.id
  const [username, setUsername] = useState(user?.username ?? '')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState(user?.role?.slug ?? 'user')
  const [organizationId, setOrganizationId] = useState(user?.organization_id ?? workingOrgId)
  const [mustChange, setMustChange] = useState(user ? user.password_change_required : true)
  const [locked, setLocked] = useState(user?.account_locked ?? false)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  // Only a Super Admin may hand out the Super Admin role.
  const roles = ROLES.filter((r) => r.slug !== 'super_admin' || isSuperAdmin)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!username.trim()) {
      setError('Enter a username.')
      return
    }
    if (!user && password.length < 8) {
      setError('The password needs at least 8 characters.')
      return
    }
    setSaving(true)
    setError(null)
    const input = {
      username: username.trim(),
      password: password || undefined,
      role,
      organization_id: isSuperAdmin ? organizationId : undefined,
      password_change_required: mustChange,
      account_locked: locked,
    }
    try {
      if (user) {
        await usersApi.update(user.id, input)
      } else {
        await usersApi.create(input)
      }
      onSaved()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the user'))
      setSaving(false)
    }
  }

  return (
    <Dialog title={user ? `Edit ${user.username}` : 'Add user'} onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Username">
            <input
              className={inputClass}
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="off"
              autoFocus
            />
          </Field>
          <Field
            label={user ? 'New password' : 'Temporary password'}
            hint={user ? 'Leave empty to keep the current one.' : 'At least 8 characters.'}
          >
            <input
              type="password"
              className={inputClass}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="new-password"
            />
          </Field>
          <Field label="Role" hint={roles.find((r) => r.slug === role)?.description}>
            <select className={inputClass} value={role} onChange={(e) => setRole(e.target.value)} disabled={isSelf}>
              {roles.map((r) => (
                <option key={r.slug} value={r.slug}>
                  {r.name}
                </option>
              ))}
            </select>
          </Field>
          {isSuperAdmin && orgs.length > 0 && (
            <Field label="Organization">
              <select
                className={inputClass}
                value={organizationId}
                onChange={(e) => setOrganizationId(Number(e.target.value))}
              >
                {orgs.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.name}
                  </option>
                ))}
              </select>
            </Field>
          )}
        </div>
        <div className="space-y-2.5">
          <Checkbox
            label="Must choose a new password at the next sign-in"
            checked={mustChange}
            onChange={setMustChange}
          />
          {user && !isSelf && (
            <Checkbox label="Account locked" hint="A locked account cannot sign in." checked={locked} onChange={setLocked} />
          )}
        </div>
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? 'Saving…' : user ? 'Save changes' : 'Add user'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
