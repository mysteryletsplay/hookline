import { Link, useNavigate } from 'react-router-dom'
import { organizationsApi, type OrganizationOverview, type OutcomeCounts, type RiskSummary } from '../lib/api'
import { useLoad } from '../lib/useLoad'
import { useAuth } from '../context/useAuth'
import { Alert, Button, PageHeader, Table } from '../components/ui'
import { ChartCard, Donut } from '../components/charts'
import { day, failureRate, reportRate, outcomeSlices, riskSlices } from '../lib/analytics'

function sumOutcomes(orgs: OrganizationOverview[]): OutcomeCounts {
  const total: OutcomeCounts = {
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
  for (const o of orgs) {
    for (const key of Object.keys(total) as (keyof OutcomeCounts)[]) total[key] += o.outcomes[key] ?? 0
  }
  return total
}

function sumRisk(orgs: OrganizationOverview[]): RiskSummary {
  return orgs.reduce(
    (acc, o) => ({ high: acc.high + o.risk.high, medium: acc.medium + o.risk.medium, low: acc.low + o.risk.low }),
    { high: 0, medium: 0, low: 0 },
  )
}

function Stat({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
      <p className="text-sm text-slate-400">{label}</p>
      <p className="mt-1 text-2xl font-semibold text-slate-50">{value}</p>
    </div>
  )
}

/** The Super Admin's view across every organization. */
export default function Overview() {
  const { openOrganization } = useAuth()
  const navigate = useNavigate()
  const { data: orgs, error, loading } = useLoad(organizationsApi.overview, [] as OrganizationOverview[])

  function open(o: OrganizationOverview) {
    openOrganization(o)
    navigate('/')
  }

  const outcomes = sumOutcomes(orgs)
  const risk = sumRisk(orgs)
  const campaigns = orgs.reduce((n, o) => n + o.campaigns, 0)
  const people = orgs.reduce((n, o) => n + o.people, 0)

  return (
    <div className="space-y-6">
      <PageHeader
        title="All organizations"
        description="Every company on this instance. Open one to work with its recipients, emails, landing pages and campaigns."
        actions={
          <Link to="/organizations">
            <Button variant="secondary">Manage organizations</Button>
          </Link>
        }
      />
      {error && <Alert>{error}</Alert>}

      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <Stat label="Organizations" value={loading ? '…' : orgs.length} />
        <Stat label="Campaigns" value={loading ? '…' : campaigns} />
        <Stat label="People tested" value={loading ? '…' : people} />
        <Stat label="Need training now" value={loading ? '…' : risk.high} />
      </div>

      {!loading && outcomes.delivered > 0 && (
        <div className="grid gap-4 lg:grid-cols-2">
          <ChartCard title="What recipients did" hint="All delivered simulation emails, by the furthest step taken.">
            <Donut slices={outcomeSlices(outcomes)} totalLabel="emails" />
          </ChartCard>
          <ChartCard title="People by risk" hint="Across all organizations.">
            <Donut slices={riskSlices(risk)} totalLabel="people" />
          </ChartCard>
        </div>
      )}

      <Table>
        <thead>
          <tr>
            <th>Organization</th>
            <th className="text-right">Logins</th>
            <th className="text-right">Campaigns</th>
            <th className="text-right">People tested</th>
            <th className="text-right">Clicked or submitted</th>
            <th className="text-right">Reported</th>
            <th className="text-right">High risk</th>
            <th>Next test due</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {loading && (
            <tr>
              <td colSpan={9} className="text-slate-500">
                Loading…
              </td>
            </tr>
          )}
          {orgs.map((o) => (
            <tr key={o.id}>
              <td>
                <button className="font-medium text-slate-100 hover:text-indigo-400 hover:underline" onClick={() => open(o)}>
                  {o.name}
                </button>
              </td>
              <td className="text-right tabular-nums text-slate-300">{o.users}</td>
              <td className="text-right tabular-nums text-slate-300">{o.campaigns}</td>
              <td className="text-right tabular-nums text-slate-300">{o.people}</td>
              <td className="text-right tabular-nums text-slate-300">
                {o.outcomes.delivered ? `${Math.round(failureRate(o.outcomes))}%` : '—'}
              </td>
              <td className="text-right tabular-nums text-slate-300">
                {o.outcomes.delivered ? `${Math.round(reportRate(o.outcomes))}%` : '—'}
              </td>
              <td className="text-right tabular-nums text-slate-300">{o.risk.high}</td>
              <td className="text-slate-400">{day(o.next_retest)}</td>
              <td className="text-right">
                <Button size="sm" variant="secondary" onClick={() => open(o)}>
                  Open
                </Button>
              </td>
            </tr>
          ))}
        </tbody>
      </Table>
    </div>
  )
}
