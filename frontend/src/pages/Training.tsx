import { useMemo, useState } from 'react'
import { analyticsApi, type OrganizationAnalytics, type RecipientRisk, type RiskLevel } from '../lib/api'
import { useLoad } from '../lib/useLoad'
import { useAuth } from '../context/useAuth'
import { Alert, Button, EmptyState, PageHeader, Table, Tabs, inputClass } from '../components/ui'
import { ChartCard, Donut, RateBar, RiskTag } from '../components/charts'
import { ACTION_LABEL, day, due, personName, RISK_COLOR, riskSlices } from '../lib/analytics'

const empty: OrganizationAnalytics = {
  campaigns: 0,
  anonymized_campaigns: 0,
  people: 0,
  outcomes: {
    delivered: 0,
    no_reaction: 0,
    opened: 0,
    clicked: 0,
    submitted: 0,
    reported: 0,
    attachment_opened: 0,
    attachment_only: 0,
    errors: 0,
  },
  risk: { high: 0, medium: 0, low: 0 },
  positions: [],
  recipients: [],
  next_retest: null,
}

type Filter = 'all' | RiskLevel

function csvCell(value: string | number): string {
  const text = String(value)
  // A leading =, +, - or @ would be run as a formula by spreadsheet apps.
  const safe = /^[=+\-@]/.test(text) ? `'${text}` : text
  return `"${safe.replace(/"/g, '""')}"`
}

function downloadCsv(rows: RecipientRisk[], name: string) {
  const header = [
    'Email',
    'First name',
    'Last name',
    'Department / position',
    'Risk',
    'Suggested action',
    'Train by',
    'Test again on',
    'Campaigns',
    'Clicked',
    'Submitted data',
    'Opened attachment',
    'Reported',
    'Last failure',
  ]
  const lines = rows.map((r) =>
    [
      r.email,
      r.first_name,
      r.last_name,
      r.position,
      r.risk,
      ACTION_LABEL[r.action],
      day(r.train_by),
      day(r.retest_on),
      r.campaigns,
      r.clicked,
      r.submitted,
      r.attachment_opened,
      r.reported,
      day(r.last_failure),
    ]
      .map(csvCell)
      .join(','),
  )
  const blob = new Blob([[header.map(csvCell).join(','), ...lines].join('\r\n')], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.click()
  URL.revokeObjectURL(url)
}

export default function Training() {
  const { workingOrgName } = useAuth()
  const { data, error, loading } = useLoad(analyticsApi.get, empty)
  const [filter, setFilter] = useState<Filter>('all')
  const [query, setQuery] = useState('')

  const rows = useMemo(() => {
    const q = query.trim().toLowerCase()
    return data.recipients.filter(
      (r) =>
        (filter === 'all' || r.risk === filter) &&
        (!q || `${r.email} ${r.first_name} ${r.last_name} ${r.position}`.toLowerCase().includes(q)),
    )
  }, [data.recipients, filter, query])

  const tested = data.positions.filter((p) => p.outcomes.delivered > 0)

  return (
    <div className="space-y-6">
      <PageHeader
        title="Training plan"
        description={`${workingOrgName} · who is most at risk, who should be trained, and when to test again.`}
        actions={
          <Button
            variant="secondary"
            disabled={rows.length === 0}
            onClick={() => downloadCsv(rows, 'training-plan.csv')}
          >
            Export CSV
          </Button>
        }
      />
      {error && <Alert>{error}</Alert>}
      {(data.anonymized_campaigns ?? 0) > 0 && (
        <p className="text-sm text-slate-400">
          {data.anonymized_campaigns} anonymized {data.anonymized_campaigns === 1 ? 'campaign counts' : 'campaigns count'}{' '}
          in the totals and the department figures only. Their recipients are not part of the list of people, the risk
          levels or the suggested dates.
        </p>
      )}

      {!loading && data.people === 0 ? (
        <EmptyState
          title="Nothing to plan yet"
          text={
            (data.anonymized_campaigns ?? 0) > 0
              ? 'Every campaign so far is anonymized, so nobody can be named. Once a campaign that keeps its recipients has delivered its emails, this page shows who clicked and when each person should be trained and tested again.'
              : 'Once a campaign has delivered its emails, this page shows who clicked, which departments are most susceptible and when each person should be trained and tested again.'
          }
        />
      ) : (
        <>
          <div className="grid gap-4 lg:grid-cols-2">
            <ChartCard title="People by risk" hint="Based on every campaign so far.">
              <Donut slices={riskSlices(data.risk)} totalLabel="people" />
            </ChartCard>
            <ChartCard
              title="Most susceptible departments"
              hint="Share of delivered emails where the recipient clicked or submitted data."
            >
              {tested.length === 0 ? (
                <p className="text-sm text-slate-500">No delivered emails yet.</p>
              ) : (
                <ul className="space-y-2.5">
                  {tested.slice(0, 6).map((p) => (
                    <li key={p.position} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)] items-center gap-3">
                      <span className="truncate text-sm text-slate-300" title={p.position}>
                        {p.position} {p.people > 0 && <span className="text-slate-500">· {p.people}</span>}
                      </span>
                      <RateBar value={p.failure_rate} color={RISK_COLOR[p.risk]} />
                    </li>
                  ))}
                </ul>
              )}
            </ChartCard>
          </div>

          <section className="rounded-lg border border-slate-800 bg-slate-900 p-5 text-sm text-slate-400">
            <h2 className="font-medium text-slate-200">How the suggestions are made</h2>
            <ul className="mt-2 grid gap-x-8 gap-y-1.5 lg:grid-cols-3">
              <li>
                <RiskTag level="high" /> — submitted data, or failed in two or more campaigns. Train within 14 days,
                test again after 30.
              </li>
              <li>
                <RiskTag level="medium" /> — clicked once. Short refresher within 30 days, test again after 90.
              </li>
              <li>
                <RiskTag level="low" /> — never clicked. Next routine test 180 days after the last one.
              </li>
            </ul>
          </section>

          <div className="flex flex-wrap items-center justify-between gap-3">
            <Tabs<Filter>
              value={filter}
              onChange={setFilter}
              tabs={[
                { id: 'all', label: 'Everyone', count: data.people },
                { id: 'high', label: 'High risk', count: data.risk.high },
                { id: 'medium', label: 'Medium risk', count: data.risk.medium },
                { id: 'low', label: 'Low risk', count: data.risk.low },
              ]}
            />
            <input
              className={`${inputClass} max-w-xs`}
              placeholder="Search name, email or department"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>

          <Table>
            <thead>
              <tr>
                <th>Person</th>
                <th>Department / position</th>
                <th>Risk</th>
                <th className="text-right">Clicked</th>
                <th className="text-right">Submitted</th>
                <th className="text-right" title="Opened an attachment of the email">
                  Attachment
                </th>
                <th className="text-right">Reported</th>
                <th>Suggested action</th>
                <th>Train by</th>
                <th>Test again</th>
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
              {!loading && rows.length === 0 && (
                <tr>
                  <td colSpan={10} className="text-slate-500">
                    Nobody matches.
                  </td>
                </tr>
              )}
              {rows.map((r) => {
                const train = due(r.train_by)
                const retest = due(r.retest_on)
                return (
                  <tr key={r.email}>
                    <td>
                      <span className="block font-medium text-slate-100">{personName(r)}</span>
                      <span className="block text-xs text-slate-500">
                        {r.email} · {r.campaigns} {r.campaigns === 1 ? 'campaign' : 'campaigns'}
                      </span>
                    </td>
                    <td className="text-slate-300">{r.position || '—'}</td>
                    <td>
                      <RiskTag level={r.risk} />
                    </td>
                    <td className="text-right tabular-nums text-slate-300">{r.clicked}</td>
                    <td className="text-right tabular-nums text-slate-300">{r.submitted}</td>
                    <td className="text-right tabular-nums text-slate-300">{r.attachment_opened}</td>
                    <td className="text-right tabular-nums text-slate-300">{r.reported}</td>
                    <td className="text-slate-200">{ACTION_LABEL[r.action]}</td>
                    <td className={train.overdue ? 'text-slate-100' : 'text-slate-400'}>{train.text}</td>
                    <td className={retest.overdue ? 'text-slate-100' : 'text-slate-400'}>{retest.text}</td>
                  </tr>
                )
              })}
            </tbody>
          </Table>
        </>
      )}
    </div>
  )
}
