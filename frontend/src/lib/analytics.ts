import type { OutcomeCounts, RecipientRisk, RiskLevel, RiskSummary } from './api'

export const RISK_LABEL: Record<RiskLevel, string> = {
  high: 'High risk',
  medium: 'Medium risk',
  low: 'Low risk',
}

export const ACTION_LABEL: Record<RecipientRisk['action'], string> = {
  train_now: 'Train now',
  refresher: 'Short refresher',
  routine: 'Routine re-test',
}

/** Clicked, submitted or opened the attachment, as a share of delivered emails. */
export function failureRate(o: OutcomeCounts): number {
  return o.delivered === 0 ? 0 : ((o.clicked + o.submitted + o.attachment_only) * 100) / o.delivered
}

export function reportRate(o: OutcomeCounts): number {
  return o.delivered === 0 ? 0 : (o.reported * 100) / o.delivered
}

export function day(value: string | null | undefined): string {
  if (!value) return '—'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) || d.getFullYear() < 2000 ? '—' : d.toLocaleDateString()
}

/** "overdue", "today" or the date, for a suggested due date. */
export function due(value: string | null | undefined): { text: string; overdue: boolean } {
  if (!value) return { text: '—', overdue: false }
  const d = new Date(value)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  if (d < today) return { text: `${day(value)} · overdue`, overdue: true }
  return { text: day(value), overdue: false }
}

export function personName(r: RecipientRisk): string {
  return `${r.first_name} ${r.last_name}`.trim() || r.email
}

// Chart colours. Each set was checked for colour-blind separation and
// contrast against the card surface; identity is never carried by colour
// alone — every slice also appears in the legend with its name and value.
export const SURFACE = '#141517'
const BLUE = '#338ced'
const AQUA = '#00a888'
const YELLOW = '#d28e05'
const MAGENTA = '#e24d8b'
const REST = '#3a3d42'

export const RISK_COLOR: Record<RiskLevel, string> = { high: MAGENTA, medium: YELLOW, low: AQUA }

export interface Slice {
  name: string
  value: number
  color: string
}

export function outcomeSlices(o: OutcomeCounts): Slice[] {
  return [
    { name: 'No reaction', value: o.no_reaction, color: BLUE },
    { name: 'Opened only', value: o.opened, color: AQUA },
    { name: 'Clicked link', value: o.clicked, color: YELLOW },
    { name: 'Submitted data', value: o.submitted, color: MAGENTA },
  ]
}

export function reportedSlices(o: OutcomeCounts): Slice[] {
  return [
    { name: 'Reported', value: o.reported, color: AQUA },
    { name: 'Not reported', value: Math.max(o.delivered - o.reported, 0), color: REST },
  ]
}

export function riskSlices(r: RiskSummary): Slice[] {
  return (['high', 'medium', 'low'] as const).map((level) => ({
    name: RISK_LABEL[level],
    value: r[level],
    color: RISK_COLOR[level],
  }))
}

