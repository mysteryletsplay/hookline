/** The HookLine mark: a fishing hook on a line. */
export default function Logo({ size = 22 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        d="M14 2v11.5a5 5 0 0 1-10 0V11l3 2.6"
        stroke="var(--color-indigo-500)"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="14" cy="3" r="1.6" fill="var(--color-slate-200)" />
      <path d="M17.5 7h3M17.5 11h3M17.5 15h3" stroke="var(--color-slate-600)" strokeWidth="1.6" strokeLinecap="round" />
    </svg>
  )
}
