import { useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import {
  accountApi,
  imapApi,
  imapOAuthRedirectUri,
  smtpApi,
  tagsApi,
  usersApi,
  webhooksApi,
  type ImapSettings,
  type SendingProfile,
  type Tag,
  type Webhook,
} from '../lib/api'
import { useAuth } from '../context/useAuth'
import { errorMessage, useLoad } from '../lib/useLoad'
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  ConfirmDialog,
  Dialog,
  EmptyState,
  Field,
  PageHeader,
  Table,
  Tabs,
  inputClass,
} from '../components/ui'
import { formatDate } from '../lib/format'
import { TagChips, TagFilter, TagInput } from '../components/tags'
import { SecuritySettings } from '../components/SecuritySettings'
import { filterByTags, useTags } from '../lib/tags'

type TabId = 'sending' | 'mailbox' | 'tags' | 'webhooks' | 'security' | 'account'

export default function Settings() {
  const { isSuperAdmin, canEdit } = useAuth()
  const [params, setParams] = useSearchParams()
  const tabs: { id: TabId; label: string }[] = [
    { id: 'sending', label: 'Sending profiles' },
    // The mailbox form only saves and tests, so a read-only account has no use for it.
    ...(canEdit ? [{ id: 'mailbox' as const, label: 'Reporting mailbox' }] : []),
    { id: 'tags', label: 'Tags' },
    // Webhooks receive the events of every organization.
    ...(isSuperAdmin ? [{ id: 'webhooks' as const, label: 'Webhooks' }] : []),
    { id: 'security', label: 'Security' },
    { id: 'account', label: 'Account' },
  ]
  const requested = params.get('tab') as TabId | null
  const tab = tabs.some((t) => t.id === requested) ? requested! : 'sending'

  return (
    <div className="space-y-6">
      <PageHeader title="Settings" description="Connections to mail servers and other systems, and your own account." />
      <Tabs tabs={tabs} value={tab} onChange={(id) => setParams({ tab: id })} />
      {tab === 'sending' && <SendingProfiles />}
      {tab === 'mailbox' && canEdit && <ReportingMailbox />}
      {tab === 'tags' && <TagSettings />}
      {tab === 'webhooks' && isSuperAdmin && <Webhooks />}
      {tab === 'security' && <SecuritySettings />}
      {tab === 'account' && <Account />}
    </div>
  )
}

function SectionIntro({ children, action }: { children: React.ReactNode; action?: React.ReactNode }) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-4">
      <p className="max-w-2xl text-sm text-slate-400">{children}</p>
      {action}
    </div>
  )
}

// ---- Sending profiles (SMTP) ----

function SendingProfiles() {
  const { data: profiles, error, loading, reload } = useLoad(smtpApi.list, [] as SendingProfile[])
  const { canEdit } = useAuth()
  const [editing, setEditing] = useState<SendingProfile | 'new' | null>(null)
  const [deleting, setDeleting] = useState<SendingProfile | null>(null)
  const { tags } = useTags()
  const [tagFilter, setTagFilter] = useState<string[]>([])
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await smtpApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the sending profile'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-4">
      <SectionIntro action={canEdit && <Button onClick={() => setEditing('new')}>Add sending profile</Button>}>
        A sending profile is the SMTP server and sender address a campaign&apos;s emails go out through.
      </SectionIntro>
      {error && <Alert>{error}</Alert>}
      {!loading && profiles.length === 0 && !error ? (
        <EmptyState
          title="No sending profile yet"
          text="Without one, no campaign can send email. You need the SMTP host, port and, usually, a login."
          action={canEdit && <Button onClick={() => setEditing('new')}>Add sending profile</Button>}
        />
      ) : (
        <>
        <TagFilter items={profiles} value={tagFilter} onChange={setTagFilter} />
        <Table>
          <thead>
            <tr>
              <th>Name</th>
              <th>From</th>
              <th>SMTP host</th>
              <th>Last changed</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {filterByTags(profiles, tagFilter).map((p) => (
              <tr key={p.id}>
                <td className="font-medium text-slate-100">
                  <span className="mr-2">{p.name}</span>
                  <TagChips names={p.tags} tags={tags} />
                </td>
                <td className="text-slate-300">{p.from_address}</td>
                <td className="font-mono text-xs text-slate-400">{p.host}</td>
                <td className="text-slate-400">{formatDate(p.modified_date)}</td>
                <td className="text-right whitespace-nowrap">
                  {canEdit && (
                    <>
                      <Button variant="ghost" size="sm" onClick={() => setEditing(p)}>
                        Edit
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => {
                          setDeleteError(null)
                          setDeleting(p)
                        }}
                      >
                        Delete
                      </Button>
                    </>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
        </>
      )}
      {editing && (
        <SendingProfileDialog
          profile={editing === 'new' ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete sending profile"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong>?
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

function SendingProfileDialog({
  profile,
  onClose,
  onSaved,
}: {
  profile: SendingProfile | null
  onClose: () => void
  onSaved: () => void
}) {
  const [form, setForm] = useState<Omit<SendingProfile, 'id'>>({
    interface_type: 'SMTP',
    name: profile?.name ?? '',
    host: profile?.host ?? '',
    username: profile?.username ?? '',
    password: profile?.password ?? '',
    from_address: profile?.from_address ?? '',
    ignore_cert_errors: profile?.ignore_cert_errors ?? false,
    headers: profile?.headers ?? [],
    send_rate: profile?.send_rate ?? 0,
    cc: profile?.cc ?? '',
    tags: profile?.tags ?? [],
  })
  const { tags: knownTags } = useTags()
  const [testTo, setTestTo] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState(false)

  const set = <K extends keyof typeof form>(key: K, value: (typeof form)[K]) => setForm((f) => ({ ...f, [key]: value }))

  function check(): boolean {
    if (!form.name.trim() || !form.host.trim() || !form.from_address.trim()) {
      setError('Name, SMTP host and From address are required.')
      return false
    }
    return true
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!check()) return
    setSaving(true)
    setError(null)
    try {
      if (profile) {
        await smtpApi.update({ ...form, id: profile.id })
      } else {
        await smtpApi.create(form)
      }
      onSaved()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the sending profile'))
      setSaving(false)
    }
  }

  async function handleTest() {
    if (!check()) return
    if (!testTo.trim()) {
      setError('Enter the address the test email should go to.')
      return
    }
    setTesting(true)
    setError(null)
    setNotice(null)
    try {
      await smtpApi.sendTest(form, { email: testTo.trim(), first_name: '', last_name: '', position: '' })
      setNotice(`Test email sent to ${testTo.trim()}.`)
    } catch (err) {
      setError(errorMessage(err, 'The test email could not be sent'))
    } finally {
      setTesting(false)
    }
  }

  return (
    <Dialog title={profile ? `Edit ${profile.name}` : 'Add sending profile'} size="lg" onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-5">
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Profile name">
            <input className={inputClass} value={form.name} onChange={(e) => set('name', e.target.value)} autoFocus />
          </Field>
          <Field label="From address" hint="A plain address such as hr-service@example.com. A display name is set per email template.">
            <input
              className={inputClass}
              value={form.from_address}
              onChange={(e) => set('from_address', e.target.value)}
            />
          </Field>
          <Field label="SMTP host" hint="host:port, e.g. smtp.example.com:587">
            <input
              className={`${inputClass} font-mono`}
              value={form.host}
              onChange={(e) => set('host', e.target.value)}
            />
          </Field>
          <div />
          <Field label="Username" hint="Leave empty if the server needs no login.">
            <input
              className={inputClass}
              value={form.username}
              onChange={(e) => set('username', e.target.value)}
              autoComplete="off"
            />
          </Field>
          <Field label="Password">
            <input
              type="password"
              className={inputClass}
              value={form.password}
              onChange={(e) => set('password', e.target.value)}
              autoComplete="new-password"
            />
          </Field>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Send rate (emails per second)" hint="0 sends as fast as the server accepts.">
            <input
              type="number"
              min={0}
              className={`${inputClass} font-mono`}
              value={form.send_rate}
              onChange={(e) => set('send_rate', Math.max(0, Math.floor(Number(e.target.value) || 0)))}
            />
          </Field>
          <Field
            label="CC"
            hint="Optional, comma-separated. Every campaign email is copied there, with the recipient's personal link."
          >
            <input className={inputClass} value={form.cc} onChange={(e) => set('cc', e.target.value)} />
          </Field>
        </div>
        <Field label="Tags">
          <TagInput value={form.tags ?? []} onChange={(v) => set('tags', v)} suggestions={knownTags} />
        </Field>
        <Checkbox
          label="Ignore certificate errors"
          hint="Only for test servers with a self-signed certificate."
          checked={form.ignore_cert_errors}
          onChange={(v) => set('ignore_cert_errors', v)}
        />

        <div className="rounded-md border border-slate-800 bg-slate-950 p-3">
          <span className="mb-1.5 block text-xs font-medium uppercase tracking-wider text-slate-400">
            Send a test email
          </span>
          <div className="flex gap-2">
            <input
              type="email"
              className={inputClass}
              placeholder="you@example.com"
              value={testTo}
              onChange={(e) => setTestTo(e.target.value)}
            />
            <Button variant="secondary" onClick={handleTest} disabled={testing} className="shrink-0">
              {testing ? 'Sending…' : 'Send test'}
            </Button>
          </div>
          <p className="mt-1.5 text-xs text-slate-500">Uses the values above, saved or not.</p>
        </div>

        {notice && <Alert kind="success">{notice}</Alert>}
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? 'Saving…' : 'Save profile'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

// ---- Reporting mailbox (IMAP) ----

const emptyImap: ImapSettings = {
  enabled: false,
  host: '',
  port: '993',
  username: '',
  password: '',
  tls: true,
  ignore_cert_errors: false,
  folder: 'INBOX',
  restrict_domain: '',
  delete_reported_campaign_email: false,
  imap_freq: '60',
  auth_type: 'basic',
  oauth_provider: '',
  oauth_tenant_id: '',
  oauth_client_id: '',
  oauth_client_secret: '',
}

const oauthOutcome: Record<string, { ok: boolean; text: string }> = {
  connected: { ok: true, text: 'The mailbox account is connected.' },
  denied: { ok: false, text: 'The sign-in was cancelled or refused by the provider.' },
  failed: { ok: false, text: 'The sign-in could not be completed. The server log has the details.' },
}

function ReportingMailbox() {
  const { data: stored, error: loadError, loading, reload } = useLoad(imapApi.get, null as ImapSettings | null)
  const [edited, setEdited] = useState<ImapSettings | null>(null)
  const form = edited ?? stored ?? emptyImap
  const [params] = useSearchParams()
  const outcome = oauthOutcome[params.get('oauth') ?? '']
  const [error, setError] = useState<string | null>(outcome && !outcome.ok ? outcome.text : null)
  const [notice, setNotice] = useState<string | null>(outcome?.ok ? outcome.text : null)
  const [busy, setBusy] = useState<'save' | 'test' | 'connect' | 'disconnect' | null>(null)
  const oauth = form.auth_type === 'oauth2'

  // The sign-in uses the stored settings, so they are saved first.
  async function connect() {
    setBusy('connect')
    setError(null)
    setNotice(null)
    try {
      const saved = await imapApi.save(form)
      if (!saved.success) {
        setError(saved.message)
        return
      }
      const { url } = await imapApi.oauthAuthorize()
      window.location.href = url
    } catch (err) {
      setError(errorMessage(err, 'The sign-in could not be started'))
    } finally {
      setBusy(null)
    }
  }

  async function disconnect() {
    setBusy('disconnect')
    setError(null)
    setNotice(null)
    try {
      await imapApi.oauthDisconnect()
      setEdited(null)
      reload()
      setNotice('The mailbox account is disconnected; its tokens were deleted.')
    } catch (err) {
      setError(errorMessage(err, 'Could not disconnect the account'))
    } finally {
      setBusy(null)
    }
  }

  const set = <K extends keyof ImapSettings>(key: K, value: ImapSettings[K]) => setEdited({ ...form, [key]: value })

  async function run(kind: 'save' | 'test') {
    setBusy(kind)
    setError(null)
    setNotice(null)
    try {
      const res = kind === 'save' ? await imapApi.save(form) : await imapApi.validate(form)
      if (res.success) {
        setNotice(kind === 'save' ? 'Mailbox settings saved.' : 'Login to the mailbox succeeded.')
        if (kind === 'save') {
          setEdited(null)
          reload()
        }
      } else setError(res.message)
    } catch (err) {
      setError(errorMessage(err, 'Request failed'))
    } finally {
      setBusy(null)
    }
  }

  if (loading) return <p className="text-sm text-slate-400">Loading…</p>

  return (
    <form
      className="max-w-3xl space-y-5"
      onSubmit={(e) => {
        e.preventDefault()
        void run('save')
      }}
    >
      <SectionIntro>
        HookLine can watch a mailbox that employees forward suspicious mail to. A forwarded campaign email is counted as
        &ldquo;reported&rdquo; for that recipient.
      </SectionIntro>
      {loadError && <Alert>{loadError}</Alert>}
      {stored && (stored.consecutive_login_errors ?? 0) > 0 && (
        <Alert>
          The last {stored.consecutive_login_errors} login attempts failed
          {stored.last_login_error ? `: ${stored.last_login_error}` : '.'} HookLine waits longer after every failure, up
          to 30 minutes; saving the settings starts over.
        </Alert>
      )}
      {stored && (stored.non_campaign_emails_count ?? 0) > 0 && (
        <p className="text-sm text-slate-400">
          {stored.non_campaign_emails_count} reported emails did not belong to a campaign. They may be real phishing and
          are still in the mailbox.
        </p>
      )}
      <Checkbox label="Watch this mailbox" checked={form.enabled} onChange={(v) => set('enabled', v)} />
      <div className="grid gap-4 sm:grid-cols-3">
        <Field label="IMAP host" className="sm:col-span-2">
          <input className={`${inputClass} font-mono`} value={form.host} onChange={(e) => set('host', e.target.value)} />
        </Field>
        <Field label="Port">
          <input className={`${inputClass} font-mono`} value={form.port} onChange={(e) => set('port', e.target.value)} />
        </Field>
        <Field label={oauth ? 'Mailbox address' : 'Username'} className="sm:col-span-2">
          <input
            className={inputClass}
            value={form.username}
            onChange={(e) => set('username', e.target.value)}
            autoComplete="off"
          />
        </Field>
        <Field label="Sign-in">
          <select
            className={inputClass}
            value={form.auth_type}
            onChange={(e) => set('auth_type', e.target.value as ImapSettings['auth_type'])}
          >
            <option value="basic">Password</option>
            <option value="oauth2">OAuth2 (Microsoft 365, Google)</option>
          </select>
        </Field>
        {!oauth && (
          <Field label="Password" className="sm:col-span-3">
            <input
              type="password"
              className={inputClass}
              value={form.password}
              onChange={(e) => set('password', e.target.value)}
              autoComplete="new-password"
            />
          </Field>
        )}
        {oauth && (
          <div className="space-y-4 rounded-md border border-slate-800 bg-slate-950 p-4 sm:col-span-3">
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Provider">
                <select
                  className={inputClass}
                  value={form.oauth_provider}
                  onChange={(e) => set('oauth_provider', e.target.value as ImapSettings['oauth_provider'])}
                >
                  <option value="">Choose…</option>
                  <option value="microsoft">Microsoft 365</option>
                  <option value="google">Google</option>
                </select>
              </Field>
              {form.oauth_provider === 'microsoft' ? (
                <Field label="Tenant ID" hint="Directory (tenant) ID of the app registration.">
                  <input
                    className={`${inputClass} font-mono`}
                    value={form.oauth_tenant_id}
                    onChange={(e) => set('oauth_tenant_id', e.target.value)}
                  />
                </Field>
              ) : (
                <div />
              )}
              <Field label="Client ID">
                <input
                  className={`${inputClass} font-mono`}
                  value={form.oauth_client_id}
                  onChange={(e) => set('oauth_client_id', e.target.value)}
                  autoComplete="off"
                />
              </Field>
              <Field
                label="Client secret"
                hint={form.oauth_client_secret_set ? 'Stored. Leave empty to keep it.' : 'Stored encrypted; never shown again.'}
              >
                <input
                  type="password"
                  className={inputClass}
                  value={form.oauth_client_secret ?? ''}
                  onChange={(e) => set('oauth_client_secret', e.target.value)}
                  autoComplete="new-password"
                />
              </Field>
            </div>
            <p className="text-xs text-slate-500">
              Register this redirect URI with the provider:{' '}
              <code className="font-mono text-slate-300">{imapOAuthRedirectUri()}</code>. The HookLine server itself
              must reach the provider&rsquo;s sign-in service on the internet.
            </p>
            <div className="flex flex-wrap items-center gap-3">
              <Badge tone={stored?.oauth_connected ? 'good' : 'neutral'}>
                {stored?.oauth_connected ? 'Connected' : 'Not connected'}
              </Badge>
              <Button variant="secondary" onClick={() => void connect()} disabled={busy !== null}>
                {busy === 'connect'
                  ? 'Redirecting…'
                  : stored?.oauth_connected
                    ? 'Save and connect again'
                    : 'Save and connect account'}
              </Button>
              {stored?.oauth_connected && (
                <Button variant="secondary" onClick={() => void disconnect()} disabled={busy !== null}>
                  {busy === 'disconnect' ? 'Disconnecting…' : 'Disconnect'}
                </Button>
              )}
            </div>
          </div>
        )}
        <Field label="Folder">
          <input className={inputClass} value={form.folder} onChange={(e) => set('folder', e.target.value)} />
        </Field>
        <Field label="Check every (seconds)">
          <input
            className={`${inputClass} font-mono`}
            value={form.imap_freq}
            onChange={(e) => set('imap_freq', e.target.value)}
          />
        </Field>
        <Field label="Only from domain" hint="Optional, e.g. example.com">
          <input
            className={inputClass}
            value={form.restrict_domain}
            onChange={(e) => set('restrict_domain', e.target.value)}
          />
        </Field>
      </div>
      <div className="space-y-2.5">
        <Checkbox label="Use TLS" checked={form.tls} onChange={(v) => set('tls', v)} />
        <Checkbox
          label="Ignore certificate errors"
          checked={form.ignore_cert_errors}
          onChange={(v) => set('ignore_cert_errors', v)}
        />
        <Checkbox
          label="Delete reported campaign emails from the mailbox"
          checked={form.delete_reported_campaign_email}
          onChange={(v) => set('delete_reported_campaign_email', v)}
        />
      </div>
      {notice && <Alert kind="success">{notice}</Alert>}
      {error && <Alert>{error}</Alert>}
      <div className="flex gap-2">
        <Button type="submit" disabled={busy !== null}>
          {busy === 'save' ? 'Saving…' : 'Save mailbox'}
        </Button>
        <Button variant="secondary" onClick={() => void run('test')} disabled={busy !== null}>
          {busy === 'test' ? 'Testing…' : 'Test login'}
        </Button>
      </div>
    </form>
  )
}

// ---- Tags ----

function TagSettings() {
  const { canEdit } = useAuth()
  const { data: tags, error, loading, reload } = useLoad(tagsApi.list, [] as Tag[])
  const [editing, setEditing] = useState<Tag | 'new' | null>(null)
  const [deleting, setDeleting] = useState<Tag | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await tagsApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the tag'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-4">
      <SectionIntro action={canEdit && <Button onClick={() => setEditing('new')}>Add tag</Button>}>
        Tags label the emails, landing pages, sending profiles, recipient groups and campaigns of this organization.
        A tag is created when you first use it; here you rename, color or delete it.
      </SectionIntro>
      {error && <Alert>{error}</Alert>}
      {!loading && tags.length === 0 && !error ? (
        <EmptyState
          title="No tags yet"
          text="Type a tag into the Tags field of an email, landing page, group, sending profile or campaign, and it shows up here."
          action={canEdit && <Button onClick={() => setEditing('new')}>Add tag</Button>}
        />
      ) : (
        <Table>
          <thead>
            <tr>
              <th>Tag</th>
              <th>Used on</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {tags.map((t) => (
              <tr key={t.id}>
                <td>
                  <TagChips names={[t.name]} tags={tags} />
                </td>
                <td className="text-slate-400">
                  {t.count} {t.count === 1 ? 'object' : 'objects'}
                </td>
                <td className="text-right whitespace-nowrap">
                  {canEdit && (
                    <>
                      <Button variant="ghost" size="sm" onClick={() => setEditing(t)}>
                        Edit
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => {
                          setDeleteError(null)
                          setDeleting(t)
                        }}
                      >
                        Delete
                      </Button>
                    </>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
      {editing && (
        <TagDialog
          tag={editing === 'new' ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete tag"
          text={
            <>
              Delete the tag <strong className="text-slate-100">{deleting.name}</strong>? It is removed from{' '}
              {deleting.count} {deleting.count === 1 ? 'object' : 'objects'}; the objects themselves stay.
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

function TagDialog({ tag, onClose, onSaved }: { tag: Tag | null; onClose: () => void; onSaved: () => void }) {
  const [name, setName] = useState(tag?.name ?? '')
  const [color, setColor] = useState(tag?.color ?? '')
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) {
      setError('Enter a name for the tag.')
      return
    }
    setSaving(true)
    setError(null)
    try {
      if (tag) await tagsApi.update({ id: tag.id, name: name.trim(), color })
      else await tagsApi.create({ name: name.trim(), color })
      onSaved()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the tag'))
      setSaving(false)
    }
  }

  return (
    <Dialog title={tag ? `Edit ${tag.name}` : 'Add tag'} size="sm" onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-5">
        <Field label="Name" hint={tag ? 'Renaming changes it on every object that carries it.' : undefined}>
          <input className={inputClass} value={name} onChange={(e) => setName(e.target.value)} maxLength={64} autoFocus />
        </Field>
        <Checkbox label="Give it a color" checked={color !== ''} onChange={(on) => setColor(on ? '#ee6a22' : '')} />
        {color !== '' && (
          <Field label="Color">
            <input
              type="color"
              className="h-9 w-16 cursor-pointer rounded border border-slate-700 bg-slate-950"
              value={color}
              onChange={(e) => setColor(e.target.value)}
            />
          </Field>
        )}
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? 'Saving…' : 'Save tag'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

// ---- Webhooks ----

function Webhooks() {
  const { data: hooks, error, loading, reload } = useLoad(webhooksApi.list, [] as Webhook[])
  const [editing, setEditing] = useState<Webhook | 'new' | null>(null)
  const [deleting, setDeleting] = useState<Webhook | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [ping, setPing] = useState<{ id: number; ok: boolean; text: string } | null>(null)

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await webhooksApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the webhook'))
    } finally {
      setBusy(false)
    }
  }

  async function handlePing(w: Webhook) {
    setPing(null)
    try {
      await webhooksApi.validate(w.id)
      setPing({ id: w.id, ok: true, text: `${w.name} answered the test event.` })
    } catch (err) {
      setPing({ id: w.id, ok: false, text: `${w.name}: ${errorMessage(err, 'no answer')}` })
    }
  }

  return (
    <div className="space-y-4">
      <SectionIntro action={<Button onClick={() => setEditing('new')}>Add webhook</Button>}>
        A webhook receives every campaign event (sent, opened, clicked, submitted, reported) of this instance as an HTTP
        POST, signed with its secret.
      </SectionIntro>
      {error && <Alert>{error}</Alert>}
      {ping && <Alert kind={ping.ok ? 'success' : 'error'}>{ping.text}</Alert>}
      {!loading && hooks.length === 0 && !error ? (
        <EmptyState title="No webhooks" text="Connect a SIEM, chat channel or ticket system to campaign events." />
      ) : (
        <Table>
          <thead>
            <tr>
              <th>Name</th>
              <th>URL</th>
              <th>Status</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {hooks.map((w) => (
              <tr key={w.id}>
                <td className="font-medium text-slate-100">{w.name}</td>
                <td className="font-mono text-xs text-slate-400">{w.url}</td>
                <td>{w.is_active ? <Badge tone="good">Active</Badge> : <Badge>Paused</Badge>}</td>
                <td className="text-right whitespace-nowrap">
                  <Button variant="ghost" size="sm" onClick={() => void handlePing(w)}>
                    Send test
                  </Button>
                  <Button variant="ghost" size="sm" onClick={() => setEditing(w)}>
                    Edit
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      setDeleteError(null)
                      setDeleting(w)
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
      {editing && (
        <WebhookDialog
          hook={editing === 'new' ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            reload()
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete webhook"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong>?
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

function WebhookDialog({ hook, onClose, onSaved }: { hook: Webhook | null; onClose: () => void; onSaved: () => void }) {
  const [form, setForm] = useState<Omit<Webhook, 'id'>>({
    name: hook?.name ?? '',
    url: hook?.url ?? '',
    secret: hook?.secret ?? '',
    is_active: hook?.is_active ?? true,
  })
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!form.name.trim() || !form.url.trim()) {
      setError('Name and URL are required.')
      return
    }
    setSaving(true)
    setError(null)
    try {
      if (hook) {
        await webhooksApi.update({ ...form, id: hook.id })
      } else {
        await webhooksApi.create(form)
      }
      onSaved()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the webhook'))
      setSaving(false)
    }
  }

  return (
    <Dialog title={hook ? `Edit ${hook.name}` : 'Add webhook'} onClose={onClose}>
      <form onSubmit={handleSubmit} className="space-y-4">
        <Field label="Name">
          <input
            className={inputClass}
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            autoFocus
          />
        </Field>
        <Field label="URL">
          <input
            className={`${inputClass} font-mono`}
            value={form.url}
            onChange={(e) => setForm({ ...form, url: e.target.value })}
            placeholder="https://"
          />
        </Field>
        <Field label="Secret" hint="Used to sign each request, so the receiver can check it came from HookLine.">
          <input
            className={`${inputClass} font-mono`}
            value={form.secret}
            onChange={(e) => setForm({ ...form, secret: e.target.value })}
            autoComplete="off"
          />
        </Field>
        <Checkbox label="Active" checked={form.is_active} onChange={(v) => setForm({ ...form, is_active: v })} />
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? 'Saving…' : 'Save webhook'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

// ---- Account ----

function Account() {
  const { user } = useAuth()
  const [password, setPassword] = useState('')
  const [repeat, setRepeat] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [apiKey, setApiKey] = useState<string | null>(null)
  const [confirmReset, setConfirmReset] = useState(false)
  const [resetError, setResetError] = useState<string | null>(null)
  const [resetting, setResetting] = useState(false)

  if (!user) return null

  async function handlePassword(e: FormEvent) {
    e.preventDefault()
    setNotice(null)
    if (password.length < 8) {
      setError('The password needs at least 8 characters.')
      return
    }
    if (password !== repeat) {
      setError('The two passwords do not match.')
      return
    }
    setSaving(true)
    setError(null)
    try {
      await usersApi.update(user!.id, {
        username: user!.username,
        role: user!.role.slug,
        password,
        password_change_required: false,
        account_locked: false,
      })
      setPassword('')
      setRepeat('')
      setNotice('Password changed.')
    } catch (err) {
      setError(errorMessage(err, 'Could not change the password'))
    } finally {
      setSaving(false)
    }
  }

  async function handleReset() {
    setResetting(true)
    setResetError(null)
    try {
      setApiKey(await accountApi.resetApiKey())
      setConfirmReset(false)
    } catch (err) {
      setResetError(errorMessage(err, 'Could not reset the API key'))
    } finally {
      setResetting(false)
    }
  }

  return (
    <div className="grid max-w-4xl gap-8 lg:grid-cols-2">
      <section className="space-y-4">
        <h2 className="font-medium text-slate-100">Profile</h2>
        <dl className="divide-y divide-slate-800 rounded-md border border-slate-800 text-sm">
          {[
            ['Username', user.username],
            ['Role', user.role?.name],
            ['Organization', user.organization?.name ?? '—'],
          ].map(([k, v]) => (
            <div key={k} className="flex justify-between gap-4 px-4 py-2.5">
              <dt className="text-slate-400">{k}</dt>
              <dd className="text-slate-100">{v}</dd>
            </div>
          ))}
        </dl>

        <h2 className="pt-2 font-medium text-slate-100">API key</h2>
        <p className="text-sm text-slate-400">
          Scripts sign in to the HookLine API with this key. Resetting it issues a new one; the old key stops working at
          once. An API key works without a security key, so keep it as safe as a password.
        </p>
        {user.organization?.api_keys_disabled && (
          <Alert kind="info">API keys are switched off for your organization. The key is not accepted.</Alert>
        )}
        {apiKey && (
          <div className="rounded-md border border-slate-700 bg-slate-950 p-3">
            <p className="mb-1 text-xs text-slate-500">New API key</p>
            <code className="block break-all font-mono text-xs text-slate-100">{apiKey}</code>
          </div>
        )}
        <Button
          variant="secondary"
          onClick={() => {
            setResetError(null)
            setConfirmReset(true)
          }}
        >
          Reset API key
        </Button>
      </section>

      <form onSubmit={handlePassword} className="space-y-4">
        <h2 className="font-medium text-slate-100">Change password</h2>
        <Field label="New password" hint="At least 8 characters.">
          <input
            type="password"
            className={inputClass}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="new-password"
          />
        </Field>
        <Field label="Repeat new password">
          <input
            type="password"
            className={inputClass}
            value={repeat}
            onChange={(e) => setRepeat(e.target.value)}
            autoComplete="new-password"
          />
        </Field>
        {notice && <Alert kind="success">{notice}</Alert>}
        {error && <Alert>{error}</Alert>}
        <Button type="submit" disabled={saving}>
          {saving ? 'Saving…' : 'Change password'}
        </Button>
      </form>

      {confirmReset && (
        <ConfirmDialog
          title="Reset API key"
          text="Every script that uses your current key will stop working until it is given the new one."
          confirmLabel="Reset key"
          busy={resetting}
          error={resetError}
          onConfirm={handleReset}
          onClose={() => setConfirmReset(false)}
        />
      )}
    </div>
  )
}
