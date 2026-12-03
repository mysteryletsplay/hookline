import { useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { ApiError, securityKeysApi, type OrganizationSecurity, type SecurityKey, type SecurityKeyOverview } from '../lib/api'
import { useAuth } from '../context/useAuth'
import { errorMessage, useLoad } from '../lib/useLoad'
import { formatDate } from '../lib/format'
import { WEBAUTHN_UNAVAILABLE, webAuthnAvailable, webAuthnErrorMessage } from '../lib/webauthn'
import { Alert, Badge, Button, Checkbox, ConfirmDialog, Dialog, EmptyState, Field, Table, inputClass } from './ui'

const noKeys: SecurityKeyOverview = { configured: true, rp_id: '', required: false, credentials: [] }

/** Settings → Security: the caller's own security keys and, for an Org Admin, the login policy of the organization. */
export function SecuritySettings() {
  const { isOrgAdmin } = useAuth()
  return (
    <div className="max-w-4xl space-y-10">
      <SecurityKeys />
      {isOrgAdmin && <OrganizationPolicy />}
    </div>
  )
}

function SecurityKeys() {
  const [params] = useSearchParams()
  const { data, error, loading, reload } = useLoad(securityKeysApi.list, noKeys)
  const [adding, setAdding] = useState(false)
  const [renaming, setRenaming] = useState<SecurityKey | null>(null)
  const [deleting, setDeleting] = useState<SecurityKey | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const keys = data.credentials

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await securityKeysApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the security key'))
    } finally {
      setBusy(false)
    }
  }

  const canAdd = data.configured && webAuthnAvailable()
  const addButton = (
    <Button onClick={() => setAdding(true)} disabled={!canAdd}>
      Add security key
    </Button>
  )

  return (
    <section className="space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 className="font-medium text-slate-100">Security keys</h2>
          <p className="mt-1 max-w-2xl text-sm text-slate-400">
            A security key (FIDO2/WebAuthn: a USB or NFC key, or a passkey of your device) is asked for after your
            password. Once you have one, the password alone no longer signs you in.
          </p>
        </div>
        {addButton}
      </div>
      {error && <Alert>{error}</Alert>}
      {!loading && !data.configured && (
        <Alert kind="info">
          Security keys are not set up on this server. An operator adds the <code>webauthn</code> section to{' '}
          <code>config.json</code> first.
        </Alert>
      )}
      {data.configured && !webAuthnAvailable() && <Alert kind="info">{WEBAUTHN_UNAVAILABLE}</Alert>}
      {params.get('first') && keys.length === 1 && (
        <Alert kind="success">Your security key is registered and you are signed in.</Alert>
      )}
      {keys.length === 1 && (
        <Alert kind="info">
          Register a second key and keep it somewhere safe. If your only key is lost or breaks, an administrator has
          to reset your keys before you can sign in again.
        </Alert>
      )}
      {data.required && (
        <p className="text-sm text-slate-400">
          A security key is required for your account, so the last one cannot be deleted.
        </p>
      )}
      {!loading && keys.length === 0 && !error ? (
        <EmptyState
          title="No security key yet"
          text="You sign in with your password only. Add a key to protect the account with a second step."
          action={addButton}
        />
      ) : (
        <Table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Added</th>
              <th>Last used</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {keys.map((k) => (
              <tr key={k.id}>
                <td>
                  <span className="font-medium text-slate-100">{k.name}</span>
                  {k.backup_eligible && (
                    <span className="ml-2">
                      <Badge>synced passkey</Badge>
                    </span>
                  )}
                </td>
                <td className="text-slate-400">{formatDate(k.created_date)}</td>
                <td className="text-slate-400">{formatDate(k.last_used_date)}</td>
                <td className="text-right whitespace-nowrap">
                  <Button variant="ghost" size="sm" onClick={() => setRenaming(k)}>
                    Rename
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={data.required && keys.length <= 1}
                    onClick={() => {
                      setDeleteError(null)
                      setDeleting(k)
                    }}
                  >
                    Delete
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
      {(adding || renaming) && (
        <KeyDialog
          existing={renaming}
          onClose={() => {
            setAdding(false)
            setRenaming(null)
          }}
          onSaved={() => {
            setAdding(false)
            setRenaming(null)
            reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete security key"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong>? It can no longer be used to sign in.
              {keys.length === 1 && ' Without a key, your password alone signs you in again.'}
            </>
          }
          confirmLabel="Delete key"
          busy={busy}
          error={deleteError}
          onConfirm={handleDelete}
          onClose={() => setDeleting(null)}
        />
      )}
    </section>
  )
}

/** Names a new key and registers it, or renames an existing one. */
function KeyDialog({ existing, onClose, onSaved }: { existing: SecurityKey | null; onClose: () => void; onSaved: () => void }) {
  const [name, setName] = useState(existing?.name ?? '')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      if (existing) await securityKeysApi.rename(existing.id, name)
      else await securityKeysApi.register(name)
      onSaved()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : webAuthnErrorMessage(err))
      setBusy(false)
    }
  }

  return (
    <Dialog
      title={existing ? 'Rename security key' : 'Add security key'}
      description={
        existing
          ? undefined
          : 'Give the key a name you will recognise, then connect it. Your browser asks you to touch it.'
      }
      onClose={onClose}
    >
      <form onSubmit={handleSubmit} className="space-y-4">
        <Field label="Name" hint="For example where you keep it: “YubiKey on my keyring”, “Backup key in the safe”.">
          <input className={inputClass} value={name} maxLength={64} onChange={(e) => setName(e.target.value)} autoFocus />
        </Field>
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={busy}>
            {busy ? (existing ? 'Saving…' : 'Waiting for the security key…') : existing ? 'Save' : 'Register key'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

const noPolicy: OrganizationSecurity = { require_fido2: false, api_keys_disabled: false, webauthn_configured: true }

/** The login policy of the organization the page works in. */
function OrganizationPolicy() {
  const { workingOrgName } = useAuth()
  const { data, error, loading, reload } = useLoad(securityKeysApi.policy, noPolicy)
  const [draft, setDraft] = useState<OrganizationSecurity | null>(null)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const policy = draft ?? data
  const changed = policy.require_fido2 !== data.require_fido2 || policy.api_keys_disabled !== data.api_keys_disabled

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setSaving(true)
    setSaveError(null)
    setNotice(null)
    try {
      await securityKeysApi.setPolicy({ require_fido2: policy.require_fido2, api_keys_disabled: policy.api_keys_disabled })
      setDraft(null)
      setNotice('Policy saved.')
      reload()
    } catch (err) {
      setSaveError(errorMessage(err, 'Could not save the policy'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4 border-t border-slate-800 pt-8">
      <div>
        <h2 className="font-medium text-slate-100">Sign-in policy of {workingOrgName}</h2>
        <p className="mt-1 max-w-2xl text-sm text-slate-400">
          Applies to every user of this organization. Reset a user&apos;s keys under <em>Users</em> if they lose them.
        </p>
      </div>
      {error && <Alert>{error}</Alert>}
      <Checkbox
        label="Require a security key"
        hint={
          data.webauthn_configured
            ? 'Everybody signs in with password and security key. Who has none registers one at their next sign-in; nobody is locked out.'
            : 'Not available: security keys are not set up on this server (webauthn section of config.json).'
        }
        checked={policy.require_fido2}
        disabled={loading || (!data.webauthn_configured && !data.require_fido2)}
        onChange={(v) => setDraft({ ...policy, require_fido2: v })}
      />
      <Checkbox
        label="Disable API keys"
        hint="API keys work without a security key, so a leaked key is a way around it. Switch them off if no script of this organization uses the API. The web interface is not affected."
        checked={policy.api_keys_disabled}
        disabled={loading}
        onChange={(v) => setDraft({ ...policy, api_keys_disabled: v })}
      />
      {notice && !changed && <Alert kind="success">{notice}</Alert>}
      {saveError && <Alert>{saveError}</Alert>}
      <Button type="submit" disabled={saving || !changed}>
        {saving ? 'Saving…' : 'Save policy'}
      </Button>
    </form>
  )
}
