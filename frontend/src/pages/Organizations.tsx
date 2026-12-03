import { useEffect, useState, type FormEvent } from 'react'
import { organizationsApi, type Organization, ApiError } from '../lib/api'

export default function Organizations() {
  const [orgs, setOrgs] = useState<Organization[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [newName, setNewName] = useState('')
  const [creating, setCreating] = useState(false)

  function refresh() {
    setLoading(true)
    organizationsApi
      .list()
      .then(setOrgs)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }

  useEffect(refresh, [])

  async function handleCreate(e: FormEvent) {
    e.preventDefault()
    if (!newName.trim()) return
    setCreating(true)
    setError(null)
    try {
      await organizationsApi.create({ name: newName.trim() })
      setNewName('')
      refresh()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Failed to create organization')
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-slate-50">Organizations</h1>
        <p className="mt-1 text-sm text-slate-400">Super Admin only.</p>
      </div>

      <form onSubmit={handleCreate} className="flex gap-2">
        <input
          type="text"
          value={newName}
          onChange={(e) => setNewName(e.target.value)}
          placeholder="New organization name"
          className="flex-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-slate-100 outline-none focus:border-indigo-500"
        />
        <button
          type="submit"
          disabled={creating}
          className="rounded-lg bg-indigo-600 px-4 py-2 font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
        >
          Create
        </button>
      </form>

      {error && (
        <div className="rounded-lg border border-red-900 bg-red-950/50 px-4 py-3 text-sm text-red-300">{error}</div>
      )}

      <div className="overflow-hidden rounded-xl border border-slate-800">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-900 text-slate-400">
            <tr>
              <th className="px-4 py-3 font-medium">Name</th>
              <th className="px-4 py-3 font-medium">Slug</th>
              <th className="px-4 py-3 font-medium">Created</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800 bg-slate-950">
            {loading && (
              <tr>
                <td className="px-4 py-4 text-slate-500" colSpan={3}>
                  Loading…
                </td>
              </tr>
            )}
            {orgs.map((o) => (
              <tr key={o.id}>
                <td className="px-4 py-3 text-slate-200">{o.name}</td>
                <td className="px-4 py-3 text-slate-400">{o.slug}</td>
                <td className="px-4 py-3 text-slate-400">{new Date(o.created_date).toLocaleDateString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
