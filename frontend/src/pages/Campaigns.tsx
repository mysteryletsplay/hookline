import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import {
  campaignsApi,
  groupsApi,
  pagesApi,
  smtpApi,
  templatesApi,
  type CampaignSummary,
  type EmailTemplate,
  type Group,
  type LandingPage,
  type SendingProfile,
} from '../lib/api'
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
  inputClass,
} from '../components/ui'
import { formatDate } from '../lib/format'
import { useAuth } from '../context/useAuth'
import { TagChips, TagFilter, TagInput } from '../components/tags'
import { filterByTags, useTags } from '../lib/tags'

function statusTone(status: string) {
  if (status === 'Completed') return 'good' as const
  if (status === 'In progress') return 'accent' as const
  return 'neutral' as const
}

export default function Campaigns() {
  const { data, error, loading, reload } = useLoad(
    async () => (await campaignsApi.summaries()).campaigns,
    [] as CampaignSummary[],
  )
  const { canEdit } = useAuth()
  const [params, setParams] = useSearchParams()
  const creating = canEdit && params.get('new') === '1'
  const [deleting, setDeleting] = useState<CampaignSummary | null>(null)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const { tags } = useTags()
  const [tagFilter, setTagFilter] = useState<string[]>([])
  const shown = filterByTags(data, tagFilter)
  const navigate = useNavigate()

  const openCreate = () => setParams({ new: '1' })
  const closeCreate = () => setParams({})

  async function handleDelete() {
    if (!deleting) return
    setBusy(true)
    setDeleteError(null)
    try {
      await campaignsApi.remove(deleting.id)
      setDeleting(null)
      reload()
    } catch (err) {
      setDeleteError(errorMessage(err, 'Could not delete the campaign'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Campaigns"
        description="Phishing simulations sent to your recipient groups."
        actions={canEdit && <Button onClick={openCreate}>New campaign</Button>}
      />
      {error && <Alert>{error}</Alert>}

      {!loading && data.length === 0 && !error ? (
        <EmptyState
          title="No campaigns yet"
          text="A campaign sends one email template to one or more recipient groups and records who opens, clicks and submits."
          action={canEdit && <Button onClick={openCreate}>New campaign</Button>}
        />
      ) : (
        <>
        <TagFilter items={data} value={tagFilter} onChange={setTagFilter} />
        <Table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Status</th>
              <th>Launch</th>
              <th className="text-right">Sent</th>
              <th className="text-right">Opened</th>
              <th className="text-right">Clicked</th>
              <th className="text-right">Submitted</th>
              <th className="text-right" title="Opened an attachment of the email">
                Attachment
              </th>
              <th className="text-right">Reported</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={10} className="text-slate-500">
                  Loading…
                </td>
              </tr>
            )}
            {shown.map((c) => (
              <tr key={c.id} className="hover:bg-slate-900/60">
                <td>
                  <Link to={`/campaigns/${c.id}`} className="mr-2 font-medium text-slate-100 hover:text-indigo-400">
                    {c.name}
                  </Link>
                  <TagChips names={c.tags} tags={tags} />
                </td>
                <td>
                  <Badge tone={statusTone(c.status)}>{c.status}</Badge>
                  {c.scrubbed_date ? (
                    <span className="ml-1.5">
                      <Badge>Anonymized</Badge>
                    </span>
                  ) : (
                    c.scrub_on_complete && (
                      <span className="ml-1.5">
                        <Badge>Anonymous</Badge>
                      </span>
                    )
                  )}
                </td>
                <td className="text-slate-400">{formatDate(c.launch_date)}</td>
                <td className="text-right font-mono text-slate-300">{c.stats.sent}</td>
                <td className="text-right font-mono text-slate-300">{c.stats.opened}</td>
                <td className="text-right font-mono text-slate-300">{c.stats.clicked}</td>
                <td className="text-right font-mono text-slate-300">{c.stats.submitted_data}</td>
                <td className="text-right font-mono text-slate-300">{c.stats.attachment_opened}</td>
                <td className="text-right font-mono text-slate-300">{c.stats.email_reported}</td>
                <td className="text-right">
                  {canEdit && (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        setDeleteError(null)
                        setDeleting(c)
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

      {creating && (
        <NewCampaignDialog
          onClose={closeCreate}
          onCreated={(id) => {
            navigate(`/campaigns/${id}`)
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title="Delete campaign"
          text={
            <>
              Delete <strong className="text-slate-100">{deleting.name}</strong> with all its results? This cannot be
              undone.
            </>
          }
          confirmLabel="Delete campaign"
          busy={busy}
          error={deleteError}
          onConfirm={handleDelete}
          onClose={() => setDeleting(null)}
        />
      )}
    </div>
  )
}

interface Prerequisites {
  templates: EmailTemplate[]
  pages: LandingPage[]
  profiles: SendingProfile[]
  groups: Group[]
}

function NewCampaignDialog({ onClose, onCreated }: { onClose: () => void; onCreated: (id: number) => void }) {
  const { data: pre, loading, error: loadError } = useLoad<Prerequisites | null>(async () => {
    const [templates, pages, profiles, groups] = await Promise.all([
      templatesApi.list(),
      pagesApi.list(),
      smtpApi.list(),
      groupsApi.list(),
    ])
    return { templates, pages, profiles, groups }
  }, null)

  const [name, setName] = useState('')
  const [pickedTemplate, setTemplate] = useState('')
  const [pickedPage, setPage] = useState('')
  const [pickedProfile, setProfile] = useState('')
  const [pickedGroups, setGroupNames] = useState<string[] | null>(null)
  const [url, setUrl] = useState(`${window.location.origin}/landing`)
  const [launch, setLaunch] = useState('')
  const [sendBy, setSendBy] = useState('')
  const [anonymous, setAnonymous] = useState(false)
  const [autoComplete, setAutoComplete] = useState('')
  const [tags, setTags] = useState<string[]>([])
  const { tags: knownTags } = useTags()
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  // With only one choice there is nothing to pick.
  const only = (names: string[] | undefined) => (names?.length === 1 ? names[0] : '')
  const template = pickedTemplate || only(pre?.templates.map((t) => t.name))
  const page = pickedPage || only(pre?.pages.map((p) => p.name))
  const profile = pickedProfile || only(pre?.profiles.map((p) => p.name))
  const groupNames = pickedGroups ?? (pre?.groups.length === 1 ? [pre.groups[0].name] : [])

  const missing = pre
    ? [
        pre.templates.length === 0 && { what: 'an email', to: '/emails', label: 'Add or create an email' },
        pre.pages.length === 0 && { what: 'a landing page', to: '/landing-pages', label: 'Add or create a landing page' },
        pre.groups.length === 0 && { what: 'a recipient group', to: '/recipients', label: 'Create a group' },
        pre.profiles.length === 0 && { what: 'a sending profile', to: '/settings', label: 'Add a sending profile' },
      ].filter((m) => m !== false)
    : []

  const recipientCount = pre
    ? pre.groups.filter((g) => groupNames.includes(g.name)).reduce((n, g) => n + (g.targets?.length ?? 0), 0)
    : 0

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim() || !template || !page || !profile || groupNames.length === 0 || !url.trim()) {
      setError('Fill in the name, template, landing page, sending profile, URL and at least one group.')
      return
    }
    setSaving(true)
    setError(null)
    try {
      const created = await campaignsApi.create({
        name: name.trim(),
        template: { name: template },
        page: { name: page },
        smtp: { name: profile },
        url: url.trim(),
        launch_date: launch ? new Date(launch).toISOString() : undefined,
        send_by_date: sendBy ? new Date(sendBy).toISOString() : undefined,
        groups: groupNames.map((g) => ({ name: g })),
        scrub_on_complete: anonymous,
        auto_complete_after_days: Math.max(0, Math.floor(Number(autoComplete) || 0)),
        tags,
      })
      onCreated(created.id)
    } catch (err) {
      setError(errorMessage(err, 'Could not create the campaign'))
      setSaving(false)
    }
  }

  function toggleGroup(g: string) {
    setGroupNames(groupNames.includes(g) ? groupNames.filter((x) => x !== g) : [...groupNames, g])
  }

  return (
    <Dialog
      title="New campaign"
      description="Emails go out as soon as the campaign is created, unless you set a launch time."
      size="lg"
      onClose={onClose}
    >
      {loading && <p className="text-sm text-slate-400">Loading…</p>}
      {loadError && <Alert>{loadError}</Alert>}
      {pre && missing.length > 0 && (
        <div className="space-y-4">
          <p className="text-sm text-slate-300">A campaign is assembled from four building blocks. Still missing:</p>
          <ul className="divide-y divide-slate-800 rounded-md border border-slate-800">
            {missing.map((m) => (
              <li key={m.what} className="flex items-center justify-between gap-4 px-4 py-3 text-sm">
                <span className="text-slate-200">You need {m.what}.</span>
                <Link to={m.to} className="shrink-0 font-medium text-indigo-400 hover:text-indigo-300">
                  {m.label} →
                </Link>
              </li>
            ))}
          </ul>
        </div>
      )}
      {pre && missing.length === 0 && (
        <form onSubmit={handleSubmit} className="space-y-5">
          <Field label="Campaign name">
            <input
              className={inputClass}
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Q1 payroll simulation"
              autoFocus
            />
          </Field>
          <div className="grid gap-4 sm:grid-cols-3">
            <Field label="Email">
              <select className={inputClass} value={template} onChange={(e) => setTemplate(e.target.value)}>
                <option value="">Choose…</option>
                {pre.templates.map((t) => (
                  <option key={t.id}>{t.name}</option>
                ))}
              </select>
            </Field>
            <Field label="Landing page">
              <select className={inputClass} value={page} onChange={(e) => setPage(e.target.value)}>
                <option value="">Choose…</option>
                {pre.pages.map((p) => (
                  <option key={p.id}>{p.name}</option>
                ))}
              </select>
            </Field>
            <Field label="Sending profile">
              <select className={inputClass} value={profile} onChange={(e) => setProfile(e.target.value)}>
                <option value="">Choose…</option>
                {pre.profiles.map((p) => (
                  <option key={p.id}>{p.name}</option>
                ))}
              </select>
            </Field>
          </div>

          <Field
            label="Phishing URL"
            hint="The address recipients reach when they click. With the Docker deployment this is https://<your domain>/landing."
          >
            <input className={`${inputClass} font-mono`} value={url} onChange={(e) => setUrl(e.target.value)} />
          </Field>

          <div>
            <span className="mb-1.5 block text-xs font-medium uppercase tracking-wider text-slate-400">
              Recipient groups <span className="font-mono text-slate-500">{recipientCount} people</span>
            </span>
            <div className="flex flex-wrap gap-2">
              {pre.groups.map((g) => {
                const on = groupNames.includes(g.name)
                return (
                  <button
                    key={g.id}
                    type="button"
                    aria-pressed={on}
                    onClick={() => toggleGroup(g.name)}
                    className={`rounded-md border px-3 py-1.5 text-sm transition ${
                      on
                        ? 'border-indigo-500 bg-indigo-600/15 text-slate-50'
                        : 'border-slate-700 text-slate-300 hover:border-slate-600'
                    }`}
                  >
                    {g.name} <span className="ml-1 font-mono text-xs text-slate-500">{g.targets?.length ?? 0}</span>
                  </button>
                )
              })}
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Launch" hint="Empty: start immediately.">
              <input
                type="datetime-local"
                className={inputClass}
                value={launch}
                onChange={(e) => setLaunch(e.target.value)}
              />
            </Field>
            <Field label="Send emails by" hint="Optional: spread the sending evenly until this time.">
              <input
                type="datetime-local"
                className={inputClass}
                value={sendBy}
                onChange={(e) => setSendBy(e.target.value)}
              />
            </Field>
          </div>

          <Field label="Tags" hint="Optional labels, e.g. a quarter or a topic. They can be changed later.">
            <TagInput value={tags} onChange={setTags} suggestions={knownTags} />
          </Field>

          <div className="grid gap-4 sm:grid-cols-2">
            <Field
              label="Complete automatically after"
              hint="Days after the last email is due. Empty: the campaign runs until you complete it."
            >
              <input
                type="number"
                min={0}
                max={3650}
                placeholder="days"
                className={inputClass}
                value={autoComplete}
                onChange={(e) => setAutoComplete(e.target.value)}
              />
            </Field>
            <div className="pt-6">
              <Checkbox
                label="Anonymous campaign"
                hint="When the campaign is completed, names, addresses, IPs and submitted data are deleted for good. The figures, also per department, stay."
                checked={anonymous}
                onChange={setAnonymous}
              />
            </div>
          </div>
          {anonymous && !autoComplete && (
            <p className="text-xs text-amber-300">
              Without automatic completion the personal data stays until someone completes the campaign by hand.
            </p>
          )}

          {error && <Alert>{error}</Alert>}
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button type="submit" disabled={saving}>
              {saving ? 'Creating…' : launch ? 'Schedule campaign' : `Launch to ${recipientCount} people`}
            </Button>
          </div>
        </form>
      )}
    </Dialog>
  )
}
