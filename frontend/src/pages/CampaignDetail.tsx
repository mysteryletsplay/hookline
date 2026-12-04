import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { Donut } from '../components/charts'
import { ConfirmDialog } from '../components/ui'
import { CampaignTags, PhishScaleCard } from '../components/PhishScale'
import { useAuth } from '../context/useAuth'
import { outcomeSlices, reportedSlices } from '../lib/analytics'
import {
  campaignsApi,
  reportsApi,
  type CampaignResults,
  type CampaignSummary,
  type OutcomeCounts,
  type PositionStats,
  type RecipientHistoryEntry,
  type Result,
} from '../lib/api'

const FUNNEL_COLOR = '#ee6a22'
const STATUS_COLORS: Record<string, string> = {
  'Email Sent': '#6c7179',
  Sending: '#6c7179',
  Scheduled: '#4b4f55',
  'Email Opened': '#eab308',
  'Clicked Link': '#fb923c',
  'Submitted Data': '#ef4444',
  'Email Reported': '#22c55e',
  'Attachment Opened': '#a855f7',
  Error: '#dc2626',
}

function statusColor(status: string): string {
  return STATUS_COLORS[status] ?? '#6c7179'
}

function pct(n: number, total: number): string {
  if (total === 0) return '0%'
  return `${((n / total) * 100).toFixed(1)}%`
}

// The same exclusive buckets the server uses for the organization-wide
// analytics (models.OutcomeCounts), for this campaign's results.
function countOutcomes(results: Result[]): OutcomeCounts {
  const o: OutcomeCounts = {
    delivered: 0,
    no_reaction: 0,
    opened: 0,
    clicked: 0,
    submitted: 0,
    reported: 0,
    attachment_opened: 0,
    attachment_only: 0,
    errors: 0,
  }
  for (const r of results) {
    if (r.status === 'Email Sent') o.no_reaction++
    else if (r.status === 'Email Opened') o.opened++
    else if (r.status === 'Clicked Link') o.clicked++
    else if (r.status === 'Submitted Data') o.submitted++
    else {
      if (r.status === 'Error') o.errors++
      continue
    }
    o.delivered++
    if (r.reported) o.reported++
    if (r.attachment_opened) {
      o.attachment_opened++
      if (r.status !== 'Clicked Link' && r.status !== 'Submitted Data') o.attachment_only++
    }
  }
  return o
}

function funnelData(stats: CampaignSummary['stats']) {
  return [
    { stage: 'Sent', count: stats.sent },
    { stage: 'Opened', count: stats.opened },
    { stage: 'Clicked', count: stats.clicked },
    { stage: 'Submitted', count: stats.submitted_data },
    { stage: 'Attachment', count: stats.attachment_opened ?? 0 },
    { stage: 'Reported', count: stats.email_reported },
  ]
}

function positionChartData(positions: PositionStats[]) {
  return positions.map((p) => ({
    position: p.position,
    Opened: p.stats.opened,
    Clicked: p.stats.clicked,
    Submitted: p.stats.submitted_data,
  }))
}

function RecipientHistoryPanel({ email, onClose }: { email: string; onClose: () => void }) {
  const [history, setHistory] = useState<RecipientHistoryEntry[] | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    reportsApi
      .recipientHistory(email)
      .then(setHistory)
      .catch((err) => setError(err.message))
  }, [email])

  return (
    <div className="fixed inset-0 z-20 flex justify-end bg-black/50" onClick={onClose}>
      <div
        className="h-full w-full max-w-md overflow-y-auto border-l border-slate-800 bg-slate-900 p-6"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-slate-50">{email}</h2>
          <button onClick={onClose} className="text-slate-400 hover:text-white">
            ✕
          </button>
        </div>
        <p className="mb-4 text-sm text-slate-400">History across every campaign this recipient was targeted in.</p>
        {error && <p className="text-sm text-red-400">{error}</p>}
        {!error && !history && <p className="text-sm text-slate-500">Loading…</p>}
        {history && history.length === 0 && <p className="text-sm text-slate-500">No other campaigns.</p>}
        <ul className="space-y-3">
          {history?.map((h, i) => (
            <li key={i} className="rounded-lg border border-slate-800 bg-slate-950 p-3">
              <div className="flex items-center justify-between">
                <span className="font-medium text-slate-200">{h.campaign_name}</span>
                <span
                  className="rounded-full px-2 py-0.5 text-xs font-medium text-white"
                  style={{ backgroundColor: statusColor(h.status) }}
                >
                  {h.status}
                </span>
              </div>
              <p className="mt-1 text-xs text-slate-500">
                Sent {new Date(h.send_date).toLocaleString()} · Reported: {h.reported ? 'Yes' : 'No'}
                {h.attachment_opened && ' · Opened the attachment'}
              </p>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

export default function CampaignDetail() {
  const { id } = useParams<{ id: string }>()
  const campaignId = Number(id)
  if (!Number.isInteger(campaignId) || campaignId <= 0) {
    return (
      <div className="rounded-lg border border-red-900 bg-red-950/50 px-4 py-3 text-sm text-red-300">
        Campaign not found.
      </div>
    )
  }
  // Keyed by id so navigating between campaigns starts from a fresh loading state.
  return <CampaignReport key={campaignId} campaignId={campaignId} />
}

function CampaignReport({ campaignId }: { campaignId: number }) {
  const [summary, setSummary] = useState<CampaignSummary | null>(null)
  const [results, setResults] = useState<CampaignResults | null>(null)
  const [positions, setPositions] = useState<PositionStats[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [selectedRecipient, setSelectedRecipient] = useState<string | null>(null)
  const [exporting, setExporting] = useState<'pdf' | 'xlsx' | null>(null)
  const { canEdit } = useAuth()
  const [confirming, setConfirming] = useState<'complete' | 'scrub' | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [acting, setActing] = useState(false)
  const [version, setVersion] = useState(0)

  async function handleAction() {
    if (!confirming) return
    setActing(true)
    setActionError(null)
    try {
      if (confirming === 'complete') await campaignsApi.complete(campaignId)
      else await campaignsApi.scrub(campaignId)
      setConfirming(null)
      setVersion((v) => v + 1)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'The request failed')
    } finally {
      setActing(false)
    }
  }

  useEffect(() => {
    Promise.all([campaignsApi.summary(campaignId), campaignsApi.results(campaignId), campaignsApi.positionStats(campaignId)])
      .then(([s, r, p]) => {
        setSummary(s)
        setResults(r)
        setPositions(p)
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [campaignId, version])

  async function handleExport(format: 'pdf' | 'xlsx') {
    if (!summary) return
    setExporting(format)
    try {
      const safeName = summary.name.replace(/[^a-z0-9-_]+/gi, '_')
      if (format === 'pdf') {
        await campaignsApi.exportPDF(campaignId, `campaign-${safeName}`)
      } else {
        await campaignsApi.exportExcel(campaignId, `campaign-${safeName}`)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Export failed')
    } finally {
      setExporting(null)
    }
  }

  if (loading) {
    return <p className="text-slate-400">Loading…</p>
  }

  const outcomes = countOutcomes(results?.results ?? [])

  if (error || !summary || !results) {
    return (
      <div className="rounded-lg border border-red-900 bg-red-950/50 px-4 py-3 text-sm text-red-300">
        {error ?? 'Campaign not found.'}
      </div>
    )
  }

  const completed = summary.status === 'Completed'
  const sortedResults: Result[] = [...results.results].sort((a, b) => a.email.localeCompare(b.email))
  const sortedEvents = [...results.timeline].sort(
    (a, b) => new Date(b.time).getTime() - new Date(a.time).getTime(),
  )

  return (
    <div className="space-y-8">
      <div className="flex items-center justify-between">
        <div>
          <Link to="/campaigns" className="text-sm text-indigo-400 hover:underline">
            ← Campaigns
          </Link>
          <h1 className="mt-1 text-2xl font-semibold text-slate-50">{summary.name}</h1>
          <p className="mt-1 text-sm text-slate-400">
            {summary.status} · Launched {new Date(summary.launch_date).toLocaleString()}
          </p>
          <CampaignTags campaignId={campaignId} initial={summary.tags ?? []} canEdit={canEdit} />
        </div>
        <div className="flex gap-2">
          {canEdit && !completed && (
            <button
              onClick={() => {
                setActionError(null)
                setConfirming('complete')
              }}
              className="rounded-lg border border-slate-700 px-3 py-2 text-sm text-slate-200 hover:bg-slate-800"
            >
              Complete campaign
            </button>
          )}
          {canEdit && completed && !summary.scrubbed_date && (
            <button
              onClick={() => {
                setActionError(null)
                setConfirming('scrub')
              }}
              className="rounded-lg border border-slate-700 px-3 py-2 text-sm text-slate-200 hover:bg-slate-800"
            >
              Anonymize
            </button>
          )}
          <button
            onClick={() => handleExport('pdf')}
            disabled={exporting !== null}
            className="rounded-lg border border-slate-700 px-3 py-2 text-sm text-slate-200 hover:bg-slate-800 disabled:opacity-50"
          >
            {exporting === 'pdf' ? 'Exporting…' : 'Export PDF'}
          </button>
          <button
            onClick={() => handleExport('xlsx')}
            disabled={exporting !== null}
            className="rounded-lg border border-slate-700 px-3 py-2 text-sm text-slate-200 hover:bg-slate-800 disabled:opacity-50"
          >
            {exporting === 'xlsx' ? 'Exporting…' : 'Export Excel'}
          </button>
        </div>
      </div>

      {summary.scrubbed_date ? (
        <div className="rounded-lg border border-slate-700 bg-slate-900 px-4 py-3 text-sm text-slate-300">
          <strong className="font-medium text-slate-100">Anonymized</strong> on{' '}
          {new Date(summary.scrubbed_date).toLocaleDateString()}. Names, email addresses, IP addresses and submitted data
          were deleted. The figures and the department breakdown are complete; recipients appear under a pseudonym.
        </div>
      ) : (
        summary.scrub_on_complete && (
          <div className="rounded-lg border border-slate-700 bg-slate-900 px-4 py-3 text-sm text-slate-300">
            <strong className="font-medium text-slate-100">Anonymous campaign.</strong> Its personal data is deleted
            when it is completed
            {summary.auto_complete_after_days > 0
              ? `, automatically ${summary.auto_complete_after_days} days after the last email is due.`
              : '. It has no automatic completion, so that happens when someone completes it here.'}
          </div>
        )
      )}
      {!summary.scrub_on_complete && !completed && summary.auto_complete_after_days > 0 && (
        <p className="text-sm text-slate-400">
          Completes automatically {summary.auto_complete_after_days} days after the last email is due.
        </p>
      )}

      {confirming && (
        <ConfirmDialog
          title={confirming === 'complete' ? 'Complete campaign' : 'Anonymize campaign'}
          text={
            confirming === 'complete' ? (
              <>
                Emails not sent yet are discarded and the links in sent emails stop working.
                {summary.scrub_on_complete &&
                  ' This is an anonymous campaign: names, addresses, IPs and submitted data are deleted for good.'}
              </>
            ) : (
              <>
                Names, email addresses, IP addresses and submitted data of <strong>{summary.name}</strong> are deleted
                for good. The figures stay. This cannot be undone.
              </>
            )
          }
          confirmLabel={confirming === 'complete' ? 'Complete' : 'Delete personal data'}
          busy={acting}
          error={actionError}
          onConfirm={handleAction}
          onClose={() => setConfirming(null)}
        />
      )}

      {/* Funnel */}
      <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
        <h2 className="mb-4 font-medium text-slate-200">Funnel</h2>
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-6">
          {funnelData(summary.stats).map((f) => (
            <div key={f.stage} className="rounded-lg bg-slate-950 p-3 text-center">
              <p className="text-xs text-slate-500">{f.stage}</p>
              <p className="text-xl font-semibold text-slate-50">{f.count}</p>
              <p className="text-xs text-slate-500">{pct(f.count, summary.stats.total)}</p>
            </div>
          ))}
        </div>
        <div className="mt-6 grid gap-6 border-t border-slate-800 pt-5 lg:grid-cols-2">
          <div>
            <h3 className="text-sm font-medium text-slate-300">What recipients did</h3>
            <p className="mb-3 text-xs text-slate-500">Delivered emails by the furthest step taken.</p>
            <Donut slices={outcomeSlices(outcomes)} totalLabel="emails" />
          </div>
          <div>
            <h3 className="text-sm font-medium text-slate-300">Reported</h3>
            <p className="mb-3 text-xs text-slate-500">Emails the recipient reported as suspicious.</p>
            <Donut slices={reportedSlices(outcomes)} totalLabel="emails" />
          </div>
        </div>
        <div className="mt-6 h-64">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={funnelData(summary.stats)}>
              <CartesianGrid strokeDasharray="3 3" stroke="#232528" />
              <XAxis dataKey="stage" stroke="#979ca4" />
              <YAxis stroke="#979ca4" allowDecimals={false} />
              <Tooltip contentStyle={{ background: '#141517', border: '1px solid #232528' }} />
              <Bar dataKey="count" fill={FUNNEL_COLOR} radius={[4, 4, 0, 0]} isAnimationActive={false} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>

      <PhishScaleCard campaignId={campaignId} canEdit={canEdit} />

      {/* Department / position breakdown */}
      {positions && positions.length > 0 && (
        <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
          <h2 className="mb-1 font-medium text-slate-200">By department / position</h2>
          <p className="mb-4 text-xs text-slate-500">
            Grouped by each recipient's Position at the time the campaign was sent.
          </p>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={positionChartData(positions)}>
                <CartesianGrid strokeDasharray="3 3" stroke="#232528" />
                <XAxis dataKey="position" stroke="#979ca4" />
                <YAxis stroke="#979ca4" allowDecimals={false} />
                <Tooltip contentStyle={{ background: '#141517', border: '1px solid #232528' }} />
                <Legend />
                <Bar dataKey="Opened" fill="#eab308" isAnimationActive={false} />
                <Bar dataKey="Clicked" fill="#f97316" isAnimationActive={false} />
                <Bar dataKey="Submitted" fill="#ef4444" isAnimationActive={false} />
              </BarChart>
            </ResponsiveContainer>
          </div>
          <table className="mt-4 w-full text-left text-sm">
            <thead className="text-slate-400">
              <tr>
                <th className="py-1 pr-4 font-medium">Position</th>
                <th className="py-1 pr-4 font-medium">Total</th>
                <th className="py-1 pr-4 font-medium">Sent</th>
                <th className="py-1 pr-4 font-medium">Opened</th>
                <th className="py-1 pr-4 font-medium">Clicked</th>
                <th className="py-1 pr-4 font-medium">Submitted</th>
                <th className="py-1 pr-4 font-medium">Attachment</th>
                <th className="py-1 pr-4 font-medium">Reported</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {positions.map((p) => (
                <tr key={p.position}>
                  <td className="py-2 pr-4 text-slate-200">{p.position}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.total}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.sent}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.opened}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.clicked}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.submitted_data}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.attachment_opened}</td>
                  <td className="py-2 pr-4 text-slate-400">{p.stats.email_reported}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Recipients */}
      <div className="rounded-lg border border-slate-800 bg-slate-900">
        <div className="border-b border-slate-800 px-5 py-3">
          <h2 className="font-medium text-slate-200">Recipients</h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-slate-950 text-slate-400">
              <tr>
                <th className="px-5 py-2 font-medium">Email</th>
                <th className="px-5 py-2 font-medium">Position</th>
                <th className="px-5 py-2 font-medium">Status</th>
                <th className="px-5 py-2 font-medium">Attachment</th>
                <th className="px-5 py-2 font-medium">Reported</th>
                <th className="px-5 py-2 font-medium">Last updated</th>
                <th className="px-5 py-2 font-medium"></th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {sortedResults.map((r) => (
                <tr key={r.id}>
                  <td className="px-5 py-2 text-slate-200">{r.email}</td>
                  <td className="px-5 py-2 text-slate-400">{r.position || '—'}</td>
                  <td className="px-5 py-2">
                    <span
                      className="rounded-full px-2 py-0.5 text-xs font-medium text-white"
                      style={{ backgroundColor: statusColor(r.status) }}
                    >
                      {r.status}
                    </span>
                  </td>
                  <td className="px-5 py-2 text-slate-400">{r.attachment_opened ? 'Opened' : '—'}</td>
                  <td className="px-5 py-2 text-slate-400">{r.reported ? 'Yes' : 'No'}</td>
                  <td className="px-5 py-2 text-slate-400">{new Date(r.modified_date).toLocaleString()}</td>
                  <td className="px-5 py-2 text-right">
                    {!summary.scrubbed_date && (
                      <button
                        onClick={() => setSelectedRecipient(r.email)}
                        className="text-xs text-indigo-400 hover:underline"
                      >
                        History
                      </button>
                    )}
                  </td>
                </tr>
              ))}
              {sortedResults.length === 0 && (
                <tr>
                  <td colSpan={7} className="px-5 py-4 text-slate-500">
                    No recipients.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Timeline */}
      <div className="rounded-lg border border-slate-800 bg-slate-900">
        <div className="border-b border-slate-800 px-5 py-3">
          <h2 className="font-medium text-slate-200">Timeline</h2>
        </div>
        <ul className="max-h-96 divide-y divide-slate-800 overflow-y-auto">
          {sortedEvents.map((e, i) => (
            <li key={i} className="flex items-center justify-between px-5 py-2 text-sm">
              <div className="flex items-center gap-3">
                <span
                  className="h-2 w-2 flex-shrink-0 rounded-full"
                  style={{ backgroundColor: statusColor(e.message) }}
                />
                <span className="text-slate-200">{e.message}</span>
                <span className="text-slate-500">{e.email}</span>
              </div>
              <span className="text-xs text-slate-500">{new Date(e.time).toLocaleString()}</span>
            </li>
          ))}
          {sortedEvents.length === 0 && <li className="px-5 py-4 text-sm text-slate-500">No events yet.</li>}
        </ul>
      </div>

      {selectedRecipient && (
        <RecipientHistoryPanel email={selectedRecipient} onClose={() => setSelectedRecipient(null)} />
      )}
    </div>
  )
}
