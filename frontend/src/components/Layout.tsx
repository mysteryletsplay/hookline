import { Suspense, useEffect, useRef, useState, type ReactNode } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'
import { organizationsApi, type Organization } from '../lib/api'
import Logo from './Logo'

function Icon({ children }: { children: ReactNode }) {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.4"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="shrink-0"
    >
      {children}
    </svg>
  )
}

const icons = {
  dashboard: <path d="M2 2h5v6H2zM9 2h5v3H9zM9 7h5v7H9zM2 10h5v4H2z" />,
  campaigns: <path d="M2 4l6 4.5L14 4M2 3.5h12v9H2z" />,
  recipients: (
    <path d="M1.5 13c0-2.2 1.8-3.5 4-3.5s4 1.300 4 3.500M5.500 7a2.200 2.200 0 100-4.400 2.200 2.200 0 000 4.400zM10.500 9.500c2.200 0 4 1.300 4 3.500M10.500 7a2.200 2.200 0 000-4.400" />
  ),
  landing: <path d="M1.500 3h13v10h-13zM1.500 5.500h13M5 8.500h6M5 10.500h3.500" />,
  launch: (
    <path d="M9.500 2.500c2 0 4 .500 4 .500s.500 2 .500 4L8 13l-5-5zM3 8L1.500 9.500 4 10M8 13l-1.500 1.500L6 12M10.500 6.500a1 1 0 100-2 1 1 0 000 2z" />
  ),
  overview: (
    <path d="M8 14.500A6.500 6.500 0 108 1.500a6.500 6.500 0 000 13zM1.500 8h13M8 1.500c2 2 2.500 4 2.500 6.500S10 12.500 8 14.500C6 12.500 5.500 10.500 5.500 8S6 3.500 8 1.500z" />
  ),
  training: (
    <path d="M1.500 6L8 3l6.500 3L8 9zM4 7.500v3.500c1 1 2.500 1.500 4 1.500s3-.500 4-1.500V7.500M14.500 6v4" />
  ),
  templates: <path d="M3 1.500h7l3 3v10H3zM10 1.500v3h3M5.500 8h5M5.500 10.500h5" />,
  users: (
    <path d="M3 13.500c0-2.500 2.200-4 5-4s5 1.500 5 4M8 7.500a2.800 2.800 0 100-5.600 2.800 2.800 0 000 5.600z" />
  ),
  organizations: <path d="M2 14V4.500l5-2.500v12M7 6.500h7V14M1 14h14M4 6.500h1M4 9h1M4 11.500h1M10 9h1M10 11.500h1" />,
  guide: (
    <path d="M8 3.500C6.500 2.500 4.500 2.200 2 2.500v10c2.500-.300 4.500 0 6 1 1.500-1 3.500-1.300 6-1v-10c-2.500-.300-4.500 0-6 1zM8 3.500v10" />
  ),
  api: <path d="M5.500 4.500L2 8l3.500 3.500M10.500 4.500L14 8l-3.500 3.500M9 3l-2 10" />,
  settings: (
    <path d="M8 10.200a2.200 2.200 0 100-4.400 2.200 2.200 0 000 4.400zM8 1.500v1.800M8 12.700v1.800M1.500 8h1.800M12.700 8h1.800M3.400 3.400l1.300 1.300M11.300 11.300l1.300 1.300M3.400 12.600l1.300-1.300M11.300 4.700l1.300-1.300" />
  ),
}

const navItemClass = ({ isActive }: { isActive: boolean }) =>
  `relative flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition ${
    isActive
      ? 'bg-slate-800 font-medium text-slate-50 before:absolute before:inset-y-1.5 before:-left-3 before:w-0.5 before:rounded before:bg-indigo-500'
      : 'text-slate-400 hover:bg-slate-800/60 hover:text-slate-100'
  }`

function NavSection({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <p className="mb-1 px-2.5 text-[11px] font-medium uppercase tracking-widest text-slate-600">{label}</p>
      <div className="flex flex-col gap-0.5">{children}</div>
    </div>
  )
}

/** The signed-in account at the bottom of the sidebar; opens the account menu. */
function AccountMenu() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    function onPointer(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false)
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  function signOut() {
    logout()
    navigate('/login')
  }

  const itemClass =
    'flex w-full items-center rounded px-2.5 py-1.5 text-left text-sm text-slate-300 hover:bg-slate-800 hover:text-slate-50'

  return (
    <div ref={ref} className="relative">
      {open && (
        <div
          role="menu"
          className="absolute bottom-full left-0 right-0 mb-2 rounded-lg border border-slate-700 bg-slate-900 p-1 shadow-2xl"
        >
          <button
            role="menuitem"
            className={itemClass}
            onClick={() => {
              setOpen(false)
              navigate('/settings?tab=account')
            }}
          >
            Account &amp; password
          </button>
          <button role="menuitem" className={itemClass} onClick={signOut}>
            Switch account
          </button>
          <div className="my-1 border-t border-slate-800" />
          <button
            role="menuitem"
            className={itemClass
              .replace('text-slate-300', 'text-red-300')
              .replace('hover:text-slate-50', 'hover:text-red-200')}
            onClick={signOut}
          >
            Sign out
          </button>
        </div>
      )}
      <button
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className="flex w-full items-center gap-2.5 rounded-md px-2 py-2 text-left transition hover:bg-slate-800"
      >
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-slate-800 font-mono text-xs font-semibold uppercase text-slate-200">
          {user?.username.slice(0, 2)}
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-medium text-slate-100">{user?.username}</span>
          <span className="block truncate text-xs text-slate-500">
            {user?.role?.name} · {user?.organization?.name ?? 'Organization'}
          </span>
        </span>
        <svg
          width="12"
          height="12"
          viewBox="0 0 12 12"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.4"
          className="shrink-0 text-slate-500"
        >
          <path d="M3 7.500L6 4.500l3 3" />
        </svg>
      </button>
    </div>
  )
}

/** Super Admin only: shows which organization is open and switches between them. */
function OrganizationSwitcher() {
  const { activeOrg, openOrganization, closeOrganization } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [orgs, setOrgs] = useState<Organization[]>([])
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    organizationsApi
      .list()
      .then(setOrgs)
      .catch(() => setOrgs([]))
    function onPointer(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false)
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  const itemClass = 'flex w-full items-center gap-2 rounded px-2.5 py-1.5 text-left text-sm hover:bg-slate-800'

  return (
    <div ref={ref} className="relative mb-5">
      <button
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className="flex w-full items-center gap-2 rounded-md border border-slate-700 bg-slate-950 px-2.5 py-2 text-left transition hover:border-slate-600"
      >
        <span className="min-w-0 flex-1">
          <span className="block text-[11px] uppercase tracking-widest text-slate-500">Working in</span>
          <span className="block truncate text-sm font-medium text-slate-100">
            {activeOrg ? activeOrg.name : 'All organizations'}
          </span>
        </span>
        <svg
          width="12"
          height="12"
          viewBox="0 0 12 12"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.4"
          className="shrink-0 text-slate-500"
        >
          <path d="M3 4.500L6 7.500l3-3" />
        </svg>
      </button>
      {open && (
        <div
          role="menu"
          className="absolute left-0 right-0 top-full z-20 mt-1 max-h-80 overflow-y-auto rounded-lg border border-slate-700 bg-slate-900 p-1 shadow-2xl"
        >
          <button
            role="menuitem"
            className={`${itemClass} ${activeOrg ? 'text-slate-300' : 'font-medium text-slate-50'}`}
            onClick={() => {
              setOpen(false)
              closeOrganization()
              navigate('/overview')
            }}
          >
            All organizations
          </button>
          <div className="my-1 border-t border-slate-800" />
          {orgs.map((o) => (
            <button
              key={o.id}
              role="menuitem"
              className={`${itemClass} ${activeOrg?.id === o.id ? 'font-medium text-slate-50' : 'text-slate-300'}`}
              onClick={() => {
                setOpen(false)
                openOrganization(o)
                navigate('/')
              }}
            >
              <span className="truncate">{o.name}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

export default function Layout() {
  const { isSuperAdmin, isOrgAdmin, activeOrg, workingOrgId } = useAuth()
  // A Super Admin who has not opened an organization sees the overview
  // only; the working pages appear once one is open.
  const inOrganization = !isSuperAdmin || activeOrg !== null

  return (
    <div className="flex min-h-screen bg-slate-950 text-slate-100">
      <aside className="sticky top-0 flex h-screen w-56 shrink-0 flex-col border-r border-slate-800 bg-slate-900 px-3 py-4">
        <div className="mb-6 flex items-center gap-2 px-2.5">
          <Logo />
          <span className="text-[15px] font-semibold tracking-tight">HookLine</span>
        </div>
        {isSuperAdmin && <OrganizationSwitcher />}
        <nav className="flex flex-1 flex-col gap-5 overflow-y-auto">
          {isSuperAdmin && (
            <NavSection label="Overview">
              <NavLink to="/overview" className={navItemClass}>
                <Icon>{icons.overview}</Icon>All organizations
              </NavLink>
            </NavSection>
          )}
          {!inOrganization && (
            <p className="px-2.5 text-xs leading-relaxed text-slate-500">
              Open an organization to work with its recipients, emails, landing pages and campaigns.
            </p>
          )}
          {inOrganization && (
            <NavSection label="Simulate">
              <NavLink to="/" className={navItemClass} end>
                <Icon>{icons.dashboard}</Icon>Dashboard
              </NavLink>
              <NavLink to="/campaigns" className={navItemClass}>
                <Icon>{icons.launch}</Icon>Campaigns
              </NavLink>
              <NavLink to="/recipients" className={navItemClass}>
                <Icon>{icons.recipients}</Icon>Recipients
              </NavLink>
              <NavLink to="/emails" className={navItemClass}>
                <Icon>{icons.campaigns}</Icon>Emails
              </NavLink>
              <NavLink to="/landing-pages" className={navItemClass}>
                <Icon>{icons.landing}</Icon>Landing pages
              </NavLink>
              <NavLink to="/training" className={navItemClass}>
                <Icon>{icons.training}</Icon>Training plan
              </NavLink>
            </NavSection>
          )}
          <NavSection label="Manage">
            {isOrgAdmin && (
              <NavLink to="/users" className={navItemClass}>
                <Icon>{icons.users}</Icon>Users
              </NavLink>
            )}
            {isSuperAdmin && (
              <NavLink to="/organizations" className={navItemClass}>
                <Icon>{icons.organizations}</Icon>Organizations
              </NavLink>
            )}
            {inOrganization && (
              <NavLink to="/settings" className={navItemClass}>
                <Icon>{icons.settings}</Icon>Settings
              </NavLink>
            )}
          </NavSection>
          <NavSection label="Help">
            <NavLink to="/docs/guide" className={navItemClass}>
              <Icon>{icons.guide}</Icon>User Guide
            </NavLink>
            <NavLink to="/docs/api" className={navItemClass}>
              <Icon>{icons.api}</Icon>API Documentation
            </NavLink>
          </NavSection>
        </nav>
        <div className="border-t border-slate-800 pt-3">
          <AccountMenu />
        </div>
      </aside>
      <main className="min-w-0 flex-1 px-8 py-7">
        {/* Keyed on the organization so every page reloads its data when a
            Super Admin opens another one. */}
        <div key={workingOrgId} className="mx-auto max-w-6xl">
          <Suspense fallback={<p className="text-sm text-slate-400">Loading…</p>}>
            <Outlet />
          </Suspense>
        </div>
      </main>
    </div>
  )
}
