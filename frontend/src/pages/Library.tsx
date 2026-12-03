import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { libraryApi, type LibraryTemplate, ApiError } from '../lib/api'

const difficultyClass: Record<LibraryTemplate['difficulty'], string> = {
  low: 'bg-emerald-900/50 text-emerald-300 border-emerald-800',
  medium: 'bg-amber-900/50 text-amber-300 border-amber-800',
  high: 'bg-red-900/50 text-red-300 border-red-800',
}

export default function Library() {
  const [entries, setEntries] = useState<LibraryTemplate[]>([])
  const [selected, setSelected] = useState<LibraryTemplate | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [importingKey, setImportingKey] = useState<string | null>(null)
  const [importResultKey, setImportResultKey] = useState<string | null>(null)
  const navigate = useNavigate()

  useEffect(() => {
    libraryApi
      .list()
      .then((data) => {
        setEntries(data)
        setSelected(data[0] ?? null)
      })
      .catch((err) => setError(err instanceof ApiError ? err.message : 'Failed to load library'))
      .finally(() => setLoading(false))
  }, [])

  async function handleImport(key: string) {
    setImportingKey(key)
    setError(null)
    setImportResultKey(null)
    try {
      await libraryApi.import(key)
      setImportResultKey(key)
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Import failed')
    } finally {
      setImportingKey(null)
    }
  }

  if (loading) {
    return <p className="text-slate-500">Loading…</p>
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-slate-50">Attack Template Library</h1>
        <p className="mt-1 text-sm text-slate-400">
          Ready-made pretexts you can import into your own, editable templates and landing pages.
        </p>
      </div>

      {error && (
        <div className="rounded-lg border border-red-900 bg-red-950/50 px-4 py-3 text-sm text-red-300">{error}</div>
      )}

      <div className="grid grid-cols-[280px_1fr] gap-6">
        <div className="space-y-2">
          {entries.map((e) => (
            <button
              key={e.key}
              onClick={() => setSelected(e)}
              className={`block w-full rounded-lg border px-3 py-2 text-left text-sm transition ${
                selected?.key === e.key
                  ? 'border-indigo-500 bg-indigo-600/20 text-white'
                  : 'border-slate-800 bg-slate-900 text-slate-300 hover:border-slate-700'
              }`}
            >
              <div className="font-medium">{e.name}</div>
              <div className="text-xs text-slate-500">{e.category}</div>
            </button>
          ))}
        </div>

        {selected && (
          <div className="space-y-5 rounded-xl border border-slate-800 bg-slate-900 p-6">
            <div className="flex items-start justify-between gap-4">
              <div>
                <h2 className="text-lg font-semibold text-slate-50">{selected.name}</h2>
                <p className="mt-1 text-sm text-slate-400">{selected.description}</p>
              </div>
              <span
                className={`shrink-0 rounded-full border px-2 py-1 text-xs font-medium ${difficultyClass[selected.difficulty]}`}
              >
                {selected.difficulty}
              </span>
            </div>

            <div className="grid grid-cols-2 gap-4 text-sm">
              <div>
                <div className="text-slate-500">Subject</div>
                <div className="text-slate-200">{selected.subject}</div>
              </div>
              <div>
                <div className="text-slate-500">Landing page</div>
                <div className="text-slate-200">{selected.has_landing_page ? 'Yes' : 'No (email only)'}</div>
              </div>
            </div>

            <div className="rounded-lg border border-amber-900/60 bg-amber-950/20 p-4">
              <div className="mb-3 flex items-center justify-between">
                <h3 className="text-sm font-semibold text-amber-300">Attack Playbook</h3>
                <span className="text-xs text-amber-500/80">Authorized operators only</span>
              </div>

              {selected.envelope_sender_hint && (
                <div className="mb-3">
                  <div className="text-xs font-medium uppercase tracking-wide text-slate-500">
                    Envelope sender suggestion
                  </div>
                  <p className="mt-1 text-sm text-slate-300">{selected.envelope_sender_hint}</p>
                </div>
              )}

              {selected.osint_tips.length > 0 && (
                <div className="mb-3">
                  <div className="text-xs font-medium uppercase tracking-wide text-slate-500">
                    Target research (OSINT)
                  </div>
                  <ul className="mt-1 list-disc space-y-1 pl-5 text-sm text-slate-300">
                    {selected.osint_tips.map((tip, i) => (
                      <li key={i}>{tip}</li>
                    ))}
                  </ul>
                </div>
              )}

              {selected.pretext_notes && (
                <div>
                  <div className="text-xs font-medium uppercase tracking-wide text-slate-500">
                    Pretext &amp; timing notes
                  </div>
                  <p className="mt-1 text-sm text-slate-300">{selected.pretext_notes}</p>
                </div>
              )}
            </div>

            <div>
              <h3 className="mb-2 text-sm font-semibold text-slate-300">Awareness red flags (shown to the target)</h3>
              <ul className="list-disc space-y-1 pl-5 text-sm text-slate-400">
                {selected.awareness_red_flags.map((flag, i) => (
                  <li key={i}>{flag}</li>
                ))}
              </ul>
            </div>

            <div className="flex items-center gap-3 border-t border-slate-800 pt-4">
              <button
                onClick={() => handleImport(selected.key)}
                disabled={importingKey === selected.key}
                className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
              >
                {importingKey === selected.key ? 'Importing…' : 'Import as new template'}
              </button>
              {importResultKey === selected.key && (
                <span className="text-sm text-emerald-400">
                  Imported.{' '}
                  <button onClick={() => navigate('/campaigns')} className="underline hover:text-emerald-300">
                    Go to campaigns
                  </button>
                </span>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
