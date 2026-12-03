import type { ReactNode } from 'react'

// Typography for the in-app guide pages.

export function DocSection({ id, title, children }: { id: string; title: string; children: ReactNode }) {
  return (
    <section id={id} className="scroll-mt-6 space-y-3 border-t border-slate-800 pt-6 first:border-0 first:pt-0">
      <h2 className="text-base font-semibold text-slate-50">{title}</h2>
      <div className="space-y-3 text-sm leading-relaxed text-slate-300 [&_a]:text-indigo-400 [&_a:hover]:text-indigo-300 [&_strong]:font-medium [&_strong]:text-slate-100">
        {children}
      </div>
    </section>
  )
}

export function Code({ children }: { children: ReactNode }) {
  return <code className="rounded bg-slate-800 px-1.5 py-0.5 font-mono text-xs text-slate-200">{children}</code>
}

export function CodeBlock({ children }: { children: string }) {
  return (
    <pre className="overflow-x-auto rounded-md border border-slate-800 bg-slate-900 p-3 font-mono text-xs leading-relaxed text-slate-200">
      {children}
    </pre>
  )
}

/** A link to documentation hosted elsewhere; says so, because an offline instance cannot open it. */
export function ExternalDoc({ href, title, text }: { href: string; title: string; text: string }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer noopener"
      className="block rounded-md border border-slate-800 px-4 py-3 no-underline transition hover:border-slate-600"
    >
      <span className="flex items-center justify-between gap-3">
        <span className="font-medium text-slate-100">{title}</span>
        <span className="font-mono text-[11px] uppercase tracking-wider text-slate-500">external ↗</span>
      </span>
      <span className="mt-1 block text-sm text-slate-400">{text}</span>
    </a>
  )
}

export function DocLayout({ toc, children }: { toc: { id: string; label: string }[]; children: ReactNode }) {
  return (
    <div className="grid gap-10 lg:grid-cols-[minmax(0,1fr)_12rem]">
      <div className="max-w-3xl space-y-6">{children}</div>
      <nav className="hidden lg:block">
        <div className="sticky top-7 space-y-1 border-l border-slate-800 pl-4 text-sm">
          <p className="mb-2 font-mono text-[11px] uppercase tracking-wider text-slate-600">On this page</p>
          {toc.map((t) => (
            <a key={t.id} href={`#${t.id}`} className="block py-0.5 text-slate-400 hover:text-slate-100">
              {t.label}
            </a>
          ))}
        </div>
      </nav>
    </div>
  )
}
