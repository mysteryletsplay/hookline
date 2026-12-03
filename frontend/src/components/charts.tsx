import { Cell, Pie, PieChart, ResponsiveContainer, Tooltip } from 'recharts'
import type { ReactNode } from 'react'
import type { RiskLevel } from '../lib/api'
import { RISK_COLOR, RISK_LABEL, SURFACE, type Slice } from '../lib/analytics'

function share(value: number, total: number): string {
  if (total === 0) return '0%'
  const p = (value * 100) / total
  return `${p > 0 && p < 1 ? '<1' : Math.round(p)}%`
}

export function ChartCard({ title, hint, children }: { title: string; hint?: ReactNode; children: ReactNode }) {
  return (
    <section className="rounded-lg border border-slate-800 bg-slate-900 p-5">
      <h2 className="font-medium text-slate-200">{title}</h2>
      {hint && <p className="mt-0.5 text-xs text-slate-500">{hint}</p>}
      <div className="mt-4">{children}</div>
    </section>
  )
}

/** A donut with its total in the middle and a legend that doubles as the table view. */
export function Donut({ slices, totalLabel }: { slices: Slice[]; totalLabel: string }) {
  const total = slices.reduce((sum, s) => sum + s.value, 0)
  const visible = slices.filter((s) => s.value > 0)
  return (
    <div className="flex items-center gap-4">
      <div className="relative h-28 w-28 shrink-0">
        {total === 0 ? (
          <div className="h-full w-full rounded-full border-[12px] border-slate-800" />
        ) : (
          <ResponsiveContainer width="100%" height="100%">
            <PieChart>
              <Pie
                data={visible}
                dataKey="value"
                nameKey="name"
                innerRadius={38}
                outerRadius={54}
                startAngle={90}
                endAngle={-270}
                stroke={SURFACE}
                strokeWidth={2}
                isAnimationActive={false}
              >
                {visible.map((s) => (
                  <Cell key={s.name} fill={s.color} />
                ))}
              </Pie>
              <Tooltip
                formatter={(value, name) => [`${value} (${share(Number(value), total)})`, name]}
                contentStyle={{ background: '#0c0d0e', border: '1px solid #232528', borderRadius: 6, fontSize: 12 }}
                itemStyle={{ color: '#e6e7e9' }}
              />
            </PieChart>
          </ResponsiveContainer>
        )}
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
          <span className="text-lg font-semibold leading-tight text-slate-50">{total}</span>
          <span className="text-[11px] text-slate-500">{totalLabel}</span>
        </div>
      </div>
      <ul className="min-w-0 flex-1 space-y-1.5 text-sm">
        {slices.map((s) => (
          <li key={s.name} className="flex items-center gap-2">
            <span className="h-2.5 w-2.5 shrink-0 rounded-sm" style={{ background: s.color }} />
            <span className="min-w-0 flex-1 truncate text-slate-300">{s.name}</span>
            <span className="tabular-nums text-slate-100">{s.value}</span>
            <span className="w-9 text-right tabular-nums text-slate-500">{share(s.value, total)}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

/** Risk level as a labelled marker: a coloured dot plus the word, never colour alone. */
export function RiskTag({ level }: { level: RiskLevel }) {
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap text-sm text-slate-200">
      <span className="h-2 w-2 rounded-full" style={{ background: RISK_COLOR[level] }} />
      {RISK_LABEL[level]}
    </span>
  )
}

/** A horizontal share bar, e.g. a failure rate. */
export function RateBar({ value, color }: { value: number; color: string }) {
  return (
    <div className="flex items-center gap-2">
      <div className="h-2 flex-1 overflow-hidden rounded-sm bg-slate-800">
        <div className="h-full rounded-sm" style={{ width: `${Math.min(value, 100)}%`, background: color }} />
      </div>
      <span className="w-10 text-right text-sm tabular-nums text-slate-200">{Math.round(value)}%</span>
    </div>
  )
}
