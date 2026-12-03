import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { campaignsApi, type CampaignSummary } from '../lib/api'

export default function Campaigns() {
  const [campaigns, setCampaigns] = useState<CampaignSummary[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    campaignsApi
      .summaries()
      .then((res) => setCampaigns(res.campaigns))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold text-slate-50">Campaigns</h1>
      {error && (
        <div className="rounded-lg border border-red-900 bg-red-950/50 px-4 py-3 text-sm text-red-300">{error}</div>
      )}
      <div className="overflow-hidden rounded-xl border border-slate-800">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-900 text-slate-400">
            <tr>
              <th className="px-4 py-3 font-medium">Name</th>
              <th className="px-4 py-3 font-medium">Status</th>
              <th className="px-4 py-3 font-medium">Launch date</th>
              <th className="px-4 py-3 font-medium">Sent</th>
              <th className="px-4 py-3 font-medium">Opened</th>
              <th className="px-4 py-3 font-medium">Clicked</th>
              <th className="px-4 py-3 font-medium">Submitted</th>
              <th className="px-4 py-3 font-medium">Reported</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800 bg-slate-950">
            {loading && (
              <tr>
                <td className="px-4 py-4 text-slate-500" colSpan={8}>
                  Loading…
                </td>
              </tr>
            )}
            {!loading && campaigns.length === 0 && (
              <tr>
                <td className="px-4 py-4 text-slate-500" colSpan={8}>
                  No campaigns yet.
                </td>
              </tr>
            )}
            {campaigns.map((c) => (
              <tr key={c.id} className="hover:bg-slate-900/50">
                <td className="px-4 py-3">
                  <Link to={`/campaigns/${c.id}`} className="text-slate-200 hover:text-indigo-400 hover:underline">
                    {c.name}
                  </Link>
                </td>
                <td className="px-4 py-3 text-slate-400">{c.status}</td>
                <td className="px-4 py-3 text-slate-400">{new Date(c.launch_date).toLocaleString()}</td>
                <td className="px-4 py-3 text-slate-400">{c.stats.sent}</td>
                <td className="px-4 py-3 text-slate-400">{c.stats.opened}</td>
                <td className="px-4 py-3 text-slate-400">{c.stats.clicked}</td>
                <td className="px-4 py-3 text-slate-400">{c.stats.submitted_data}</td>
                <td className="px-4 py-3 text-slate-400">{c.stats.email_reported}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
