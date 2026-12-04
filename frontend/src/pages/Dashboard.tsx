import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { analyticsApi, campaignsApi, type CampaignSummary, type OrganizationAnalytics } from '../lib/api'
import { ChartCard, Donut, RateBar, RiskTag } from '../components/charts'
import { ACTION_LABEL, RISK_COLOR, day, due, outcomeSlices, personName, reportedSlices, riskSlices } from '../lib/analytics'
import { PhishScaleTrend } from '../components/PhishScale'
import { useAuth } from '../context/useAuth'
import { Button, PageHeader } from '../components/ui'

function StatCard({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
      <p className="text-sm text-slate-400">{label}</p>
      <p className="mt-1 text-2xl font-semibold text-slate-50">{value}</p>
    </div>
  )
}

export default function Dashboard() {
  const { user, workingOrgName, canEdit } = useAuth()
  const [analytics, setAnalytics] = useState<OrganizationAnalytics | null>(null)
  const [campaigns, setCampaigns] = useState<CampaignSummary[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    campaignsApi
      .summaries()
      .then((res) => setCampaigns(res.campaigns))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
    // The charts are an addition to the page: without them it still works.
    analyticsApi
      .get()
      .then(setAnalytics)
      .catch(() => setAnalytics(null))
  }, [])

  const inProgress = campaigns.filter((c) => c.status === 'In progress').length
  const completed = campaigns.filter((c) => c.status === 'Completed').length

  const totals = campaigns.reduce(
    (acc, c) => ({
      sent: acc.sent + c.stats.sent,
      opened: acc.opened + c.stats.opened,
      clicked: acc.clicked + c.stats.clicked,
      submitted: acc.submitted + c.stats.submitted_data,
      attachment: acc.attachment + (c.stats.attachment_opened ?? 0),
      reported: acc.reported + c.stats.email_reported,
    }),
    { sent: 0, opened: 0, clicked: 0, submitted: 0, attachment: 0, reported: 0 },
  )
  const funnelData = [
    { stage: 'Sent', count: totals.sent },
    { stage: 'Opened', count: totals.opened },
    { stage: 'Clicked', count: totals.clicked },
    { stage: 'Submitted', count: totals.submitted },
    { stage: 'Attachment', count: totals.attachment },
    { stage: 'Reported', count: totals.reported },
  ]

  return (
    <div className="space-y-8">
      <PageHeader
        title="Dashboard"
        description={`${workingOrgName} · signed in as ${user?.username}`}
        actions={
          canEdit && (
            <Link to="/campaigns?new=1">
              <Button>New campaign</Button>
            </Link>
          )
        }
      />

      {error && (
        <div className="rounded-lg border border-red-900 bg-red-950/50 px-4 py-3 text-sm text-red-300">
          Could not load campaigns: {error}
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <StatCard label="Total campaigns" value={loading ? '…' : campaigns.length} />
        <StatCard label="In progress" value={loading ? '…' : inProgress} />
        <StatCard label="Completed" value={loading ? '…' : completed} />
      </div>

      <PhishScaleTrend />

      {analytics && analytics.outcomes.delivered > 0 && (
        <>
          <div className="grid gap-4 lg:grid-cols-3">
            <ChartCard title="What recipients did" hint="Delivered emails by the furthest step taken.">
              <Donut slices={outcomeSlices(analytics.outcomes)} totalLabel="emails" />
            </ChartCard>
            <ChartCard title="Reported" hint="Emails the recipient reported as suspicious.">
              <Donut slices={reportedSlices(analytics.outcomes)} totalLabel="emails" />
            </ChartCard>
            <ChartCard title="People by risk" hint="From every campaign so far.">
              <Donut slices={riskSlices(analytics.risk)} totalLabel="people" />
            </ChartCard>
          </div>

          <div className="grid gap-4 lg:grid-cols-2">
            <ChartCard
              title="Most susceptible departments"
              hint="Share of delivered emails where the recipient clicked or submitted data."
            >
              <ul className="space-y-2.5">
                {analytics.positions
                  .filter((p) => p.outcomes.delivered > 0)
                  .slice(0, 5)
                  .map((p) => (
                    <li key={p.position} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)] items-center gap-3">
                      <span className="truncate text-sm text-slate-300" title={p.position}>
                        {p.position} {p.people > 0 && <span className="text-slate-500">· {p.people}</span>}
                      </span>
                      <RateBar value={p.failure_rate} color={RISK_COLOR[p.risk]} />
                    </li>
                  ))}
              </ul>
            </ChartCard>
            <ChartCard
              title="Who to train next"
              hint={
                analytics.next_retest
                  ? `Next simulation suggested from ${day(analytics.next_retest)}.`
                  : undefined
              }
            >
              {analytics.recipients.filter((r) => r.risk !== 'low').length === 0 ? (
                <p className="text-sm text-slate-500">
                  {analytics.anonymized_campaigns > 0
                    ? 'Nobody to name: anonymized campaigns count in the totals only, so their recipients are not listed here.'
                    : 'Nobody clicked so far. Keep everyone in the routine rotation.'}
                </p>
              ) : (
                <ul className="divide-y divide-slate-800">
                  {analytics.recipients
                    .filter((r) => r.risk !== 'low')
                    .slice(0, 5)
                    .map((r) => (
                      <li key={r.email} className="flex items-center gap-3 py-2 first:pt-0">
                        <span className="min-w-0 flex-1">
                          <span className="block truncate text-sm text-slate-100">{personName(r)}</span>
                          <span className="block truncate text-xs text-slate-500">
                            {ACTION_LABEL[r.action]} by {due(r.train_by).text}
                          </span>
                        </span>
                        <RiskTag level={r.risk} />
                      </li>
                    ))}
                </ul>
              )}
              <Link to="/training" className="mt-3 inline-block text-sm text-indigo-400 hover:underline">
                Open the training plan
              </Link>
            </ChartCard>
          </div>
        </>
      )}

      {!loading && campaigns.length > 0 && (
        <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
          <h2 className="mb-4 font-medium text-slate-200">Funnel across all campaigns</h2>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={funnelData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#232528" />
                <XAxis dataKey="stage" stroke="#979ca4" />
                <YAxis stroke="#979ca4" allowDecimals={false} />
                <Tooltip contentStyle={{ background: '#141517', border: '1px solid #232528' }} />
                <Bar dataKey="count" fill="#ee6a22" radius={[4, 4, 0, 0]} isAnimationActive={false} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      )}

      <div className="rounded-lg border border-slate-800 bg-slate-900">
        <div className="border-b border-slate-800 px-5 py-3">
          <h2 className="font-medium text-slate-200">Recent campaigns</h2>
        </div>
        <ul className="divide-y divide-slate-800">
          {!loading && campaigns.length === 0 && (
            <li className="px-5 py-4 text-sm text-slate-500">No campaigns yet.</li>
          )}
          {campaigns.slice(0, 5).map((c) => (
            <li key={c.id} className="flex items-center justify-between px-5 py-3">
              <Link to={`/campaigns/${c.id}`} className="text-slate-200 hover:text-indigo-400 hover:underline">
                {c.name}
              </Link>
              <span className="text-sm text-slate-400">{c.status}</span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}
