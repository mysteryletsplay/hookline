import { Suspense } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'

const navItemClass = ({ isActive }: { isActive: boolean }) =>
  `block rounded-lg px-3 py-2 text-sm font-medium transition ${
    isActive ? 'bg-indigo-600 text-white' : 'text-slate-300 hover:bg-slate-800 hover:text-white'
  }`

export default function Layout() {
  const { user, isSuperAdmin, isOrgAdmin, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <div className="flex min-h-screen bg-slate-950 text-slate-100">
      <aside className="flex w-60 flex-col border-r border-slate-800 bg-slate-900 p-4">
        <div className="mb-8 flex items-center gap-2 px-2">
          <span className="text-xl">🎣</span>
          <span className="text-lg font-semibold">HookLine</span>
        </div>
        <nav className="flex flex-1 flex-col gap-1">
          <NavLink to="/" className={navItemClass} end>
            Dashboard
          </NavLink>
          <NavLink to="/campaigns" className={navItemClass}>
            Campaigns
          </NavLink>
          <NavLink to="/library" className={navItemClass}>
            Template Library
          </NavLink>
          {isOrgAdmin && (
            <NavLink to="/users" className={navItemClass}>
              Users
            </NavLink>
          )}
          {isSuperAdmin && (
            <NavLink to="/organizations" className={navItemClass}>
              Organizations
            </NavLink>
          )}
        </nav>
        <div className="mt-auto border-t border-slate-800 pt-4">
          <p className="truncate px-2 text-sm text-slate-400">{user?.username}</p>
          <p className="truncate px-2 text-xs text-slate-500">
            {user?.role?.name} · {user?.organization?.name ?? 'Organization'}
          </p>
          <button
            onClick={handleLogout}
            className="mt-2 w-full rounded-lg px-3 py-2 text-left text-sm text-slate-400 hover:bg-slate-800 hover:text-white"
          >
            Sign out
          </button>
        </div>
      </aside>
      <main className="flex-1 overflow-y-auto p-8">
        <Suspense fallback={<p className="text-sm text-slate-400">Loading…</p>}>
          <Outlet />
        </Suspense>
      </main>
    </div>
  )
}
