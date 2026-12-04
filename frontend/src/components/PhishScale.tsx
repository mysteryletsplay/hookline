import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import {
  phishScaleApi,
  tagsApi,
  type PhishScale,
  type PhishScaleTrendEntry,
  type PremiseAlignment,
} from '../lib/api'
import { errorMessage, useLoad } from '../lib/useLoad'
import { useTags } from '../lib/tags'
import { formatDate } from '../lib/format'
import { Alert, Badge, Button, Dialog, Field, Table, inputClass } from './ui'
import { RateBar } from './charts'
import { TagChips, TagInput } from './tags'

// The NIST Phish Scale: how hard an email is to recognise as phishing for
// the people it is sent to. The server computes the stored rating; the
// same table is kept here so the dialog can show the result while typing.

const CATEGORY_LABEL: Record<string, string> = {
  error: 'Errors',
  technical_indicator: 'Technical indicators',
  visual_presentation: 'Visual presentation',
  language_and_content: 'Language and content',
  common_tactic: 'Common tactics',
}

const PREMISE_LABEL: Record<string, string> = { high: 'High', medium: 'Medium', low: 'Low' }
const BAND_LABEL: Record<string, string> = { few: 'few (1–8)', some: 'some (9–14)', many: 'many (15+)' }

function band(count: number): '' | 'few' | 'some' | 'many' {
  if (count <= 0) return ''
  if (count <= 8) return 'few'
  return count <= 14 ? 'some' : 'many'
}

function difficultyLabel(count: number, premise: PremiseAlignment): string {
  const b = band(count)
  if (!b || !premise) return ''
  if (b === 'few') return premise === 'low' ? 'Moderately difficult' : 'Very difficult'
  if (b === 'some')
    return premise === 'high'
      ? 'Very difficult'
      : premise === 'medium'
        ? 'Moderately difficult'
        : 'Moderately to least difficult'
  return premise === 'low' ? 'Least difficult' : 'Moderately difficult'
}

function difficultyTone(difficulty: string) {
  if (difficulty === 'very_difficult') return 'bad' as const
  if (difficulty === 'least_difficult') return 'good' as const
  return 'accent' as const
}

/** The rating of one campaign, with a dialog to enter or change it. */
export function PhishScaleCard({ campaignId, canEdit }: { campaignId: number; canEdit: boolean }) {
  const [rating, setRating] = useState<PhishScale | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [editing, setEditing] = useState(false)

  useEffect(() => {
    phishScaleApi
      .get(campaignId)
      .then(setRating)
      .catch((err) => setError(errorMessage(err, 'Could not load the Phish Scale rating')))
  }, [campaignId])

  return (
    <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="font-medium text-slate-200">Detection difficulty (NIST Phish Scale)</h2>
          <p className="mt-1 max-w-2xl text-xs text-slate-500">
            How hard this email is to recognise as phishing for its audience. Read the click rate against it: few
            clicks on an easy email say less than few clicks on a very difficult one.
          </p>
        </div>
        {canEdit && rating && (
          <Button variant="secondary" size="sm" onClick={() => setEditing(true)}>
            {rating.assessed ? 'Edit rating' : 'Rate this campaign'}
          </Button>
        )}
      </div>
      {error && (
        <div className="mt-3">
          <Alert>{error}</Alert>
        </div>
      )}
      {rating && !rating.assessed && <p className="mt-4 text-sm text-slate-400">Not rated yet.</p>}
      {rating && rating.assessed && (
        <dl className="mt-4 grid gap-4 text-sm sm:grid-cols-3">
          <div>
            <dt className="text-xs uppercase tracking-wider text-slate-500">Difficulty</dt>
            <dd className="mt-1">
              {rating.difficulty_label ? (
                <Badge tone={difficultyTone(rating.difficulty)}>{rating.difficulty_label}</Badge>
              ) : (
                <span className="text-slate-400">Incomplete: needs cues and premise alignment</span>
              )}
            </dd>
          </div>
          <div>
            <dt className="text-xs uppercase tracking-wider text-slate-500">Cues in the email</dt>
            <dd className="mt-1 text-slate-200">
              {rating.cue_count}
              {rating.cue_band && <span className="text-slate-500"> · {BAND_LABEL[rating.cue_band]}</span>}
            </dd>
          </div>
          <div>
            <dt className="text-xs uppercase tracking-wider text-slate-500">Premise alignment</dt>
            <dd className="mt-1 text-slate-200">{PREMISE_LABEL[rating.premise_alignment] ?? '—'}</dd>
          </div>
          {rating.notes && (
            <div className="sm:col-span-3">
              <dt className="text-xs uppercase tracking-wider text-slate-500">Notes</dt>
              <dd className="mt-1 whitespace-pre-wrap text-slate-300">{rating.notes}</dd>
            </div>
          )}
        </dl>
      )}
      {editing && rating && (
        <PhishScaleDialog
          rating={rating}
          onClose={() => setEditing(false)}
          onSaved={(saved) => {
            setRating(saved)
            setEditing(false)
          }}
        />
      )}
    </div>
  )
}

function PhishScaleDialog({
  rating,
  onClose,
  onSaved,
}: {
  rating: PhishScale
  onClose: () => void
  onSaved: (saved: PhishScale) => void
}) {
  const [premise, setPremise] = useState<PremiseAlignment>(rating.premise_alignment)
  const [cues, setCues] = useState<Record<string, number>>({ ...rating.cues })
  const [notes, setNotes] = useState(rating.notes)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)

  const total = Object.values(cues).reduce((n, c) => n + (c > 0 ? c : 0), 0)
  const label = difficultyLabel(total, premise)
  const categories = [...new Set(rating.catalog.map((c) => c.category))]

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setSaving(true)
    setError(null)
    try {
      onSaved(await phishScaleApi.save(rating.campaign_id, { premise_alignment: premise, notes, cues }))
    } catch (err) {
      setError(errorMessage(err, 'Could not save the rating'))
      setSaving(false)
    }
  }

  return (
    <Dialog
      title="Rate detection difficulty"
      description="Count how often each cue appears in the email, then judge how well the story fits the recipients' work."
      size="lg"
      onClose={onClose}
    >
      <form onSubmit={handleSubmit} className="space-y-5">
        <div className="max-h-[50vh] space-y-5 overflow-y-auto pr-1">
          {categories.map((category) => (
            <fieldset key={category}>
              <legend className="mb-2 font-mono text-[11px] font-medium uppercase tracking-wider text-slate-500">
                {CATEGORY_LABEL[category] ?? category}
              </legend>
              <div className="space-y-2">
                {rating.catalog
                  .filter((c) => c.category === category)
                  .map((cue) => (
                    <label key={cue.key} className="flex items-start gap-3">
                      <input
                        type="number"
                        min={0}
                        max={99}
                        aria-label={cue.name}
                        style={{ width: '5rem' }}
                        className={`${inputClass} shrink-0 font-mono`}
                        value={cues[cue.key] ?? 0}
                        onChange={(e) =>
                          setCues({
                            ...cues,
                            [cue.key]: Math.min(99, Math.max(0, Math.floor(Number(e.target.value) || 0))),
                          })
                        }
                      />
                      <span className="text-sm">
                        <span className="text-slate-200">{cue.name}</span>
                        <span className="block text-xs text-slate-500">{cue.hint}</span>
                      </span>
                    </label>
                  ))}
              </div>
            </fieldset>
          ))}
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field
            label="Premise alignment"
            hint="High: the email matches what these recipients expect at work (their processes, their timing). Low: it has little to do with them."
          >
            <select
              className={inputClass}
              value={premise}
              onChange={(e) => setPremise(e.target.value as PremiseAlignment)}
            >
              <option value="">Not judged yet</option>
              <option value="high">High</option>
              <option value="medium">Medium</option>
              <option value="low">Low</option>
            </select>
          </Field>
          <div className="rounded-md border border-slate-800 bg-slate-950 p-3 text-sm">
            <p className="text-slate-400">
              {total} {total === 1 ? 'cue' : 'cues'}
              {band(total) && ` · ${BAND_LABEL[band(total)]}`}
            </p>
            <p className="mt-1 font-medium text-slate-100">{label || 'No rating yet: needs cues and premise alignment'}</p>
            <p className="mt-1 text-xs text-slate-500">Fewer cues and a better fitting story make an email harder to spot.</p>
          </div>
        </div>
        <Field label="Notes" hint="Optional, e.g. why the premise fits this audience.">
          <textarea
            className={`${inputClass} h-20`}
            value={notes}
            maxLength={4000}
            onChange={(e) => setNotes(e.target.value)}
          />
        </Field>
        {error && <Alert>{error}</Alert>}
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? 'Saving…' : 'Save rating'}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

/** Every campaign of the organization in launch order: difficulty next to the reaction. */
export function PhishScaleTrend() {
  const { data, error, loading } = useLoad(phishScaleApi.trend, [] as PhishScaleTrendEntry[])
  const sent = data.filter((e) => e.stats.sent > 0)
  if (loading || (!error && sent.length === 0)) return null
  return (
    <div className="rounded-lg border border-slate-800 bg-slate-900 p-5">
      <h2 className="font-medium text-slate-200">Trend across campaigns</h2>
      <p className="mb-4 mt-1 max-w-3xl text-xs text-slate-500">
        Oldest first. A falling click rate is only progress if the emails did not get easier: compare it with the
        detection difficulty. Rate a campaign on its page.
      </p>
      {error ? (
        <Alert>{error}</Alert>
      ) : (
        <Table>
          <thead>
            <tr>
              <th>Campaign</th>
              <th>Launched</th>
              <th>Difficulty</th>
              <th className="text-right">Sent</th>
              <th className="w-40">Clicked</th>
              <th className="w-40">Submitted</th>
              <th className="w-40">Reported</th>
            </tr>
          </thead>
          <tbody>
            {sent.map((e) => (
              <tr key={e.campaign_id}>
                <td>
                  <Link to={`/campaigns/${e.campaign_id}`} className="font-medium text-slate-100 hover:text-indigo-400">
                    {e.name}
                  </Link>
                </td>
                <td className="text-slate-400">{formatDate(e.launch_date)}</td>
                <td>
                  {e.difficulty_label ? (
                    <Badge tone={difficultyTone(e.difficulty)}>{e.difficulty_label}</Badge>
                  ) : (
                    <span className="text-slate-500">{e.assessed ? 'Incomplete' : 'Not rated'}</span>
                  )}
                </td>
                <td className="text-right font-mono text-slate-300">{e.stats.sent}</td>
                <td>
                  <RateBar value={e.click_rate} color="#ee6a22" />
                </td>
                <td>
                  <RateBar value={e.submit_rate} color="#e11d48" />
                </td>
                <td>
                  <RateBar value={e.report_rate} color="#10b981" />
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
    </div>
  )
}

/** The tags of a campaign, editable in place: a campaign has no edit form. */
export function CampaignTags({ campaignId, initial, canEdit }: { campaignId: number; initial: string[]; canEdit: boolean }) {
  const { tags: known, reload } = useTags()
  const [tags, setTags] = useState(initial)
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(initial)
  const [error, setError] = useState<string | null>(null)

  async function save() {
    setError(null)
    try {
      const saved = await tagsApi.setForCampaign(campaignId, draft)
      setTags(saved.tags)
      setEditing(false)
      reload()
    } catch (err) {
      setError(errorMessage(err, 'Could not save the tags'))
    }
  }

  if (!editing) {
    if (!canEdit && tags.length === 0) return null
    return (
      <div className="mt-2 flex flex-wrap items-center gap-2">
        <TagChips names={tags} tags={known} />
        {canEdit && (
          <button
            className="text-xs text-slate-500 hover:text-slate-200"
            onClick={() => {
              setDraft(tags)
              setEditing(true)
            }}
          >
            {tags.length === 0 ? 'Add tags' : 'Edit tags'}
          </button>
        )}
      </div>
    )
  }
  return (
    <div className="mt-2 max-w-xl space-y-2">
      <TagInput value={draft} onChange={setDraft} suggestions={known} />
      {error && <Alert>{error}</Alert>}
      <div className="flex gap-2">
        <Button size="sm" onClick={() => void save()}>
          Save tags
        </Button>
        <Button size="sm" variant="secondary" onClick={() => setEditing(false)}>
          Cancel
        </Button>
      </div>
    </div>
  )
}
