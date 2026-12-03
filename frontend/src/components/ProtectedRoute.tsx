import type { ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'

/** Gate: requires an authenticated user. */
export function RequireAuth({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  return <>{children}</>
}

/**
 * Gate: requires Super Admin. This only hides a nav affordance/route client
 * side — the real enforcement is server side (PermissionManageOrganizations
 * on /api/organizations/*), so a user who guesses the URL still can't do
 * anything the backend wouldn't already reject.
 */
export function RequireSuperAdmin({ children }: { children: ReactNode }) {
  const { isSuperAdmin } = useAuth()
  if (!isSuperAdmin) return <Navigate to="/" replace />
  return <>{children}</>
}

/** Gate: requires Org Admin or above. Same caveat as RequireSuperAdmin. */
export function RequireOrgAdmin({ children }: { children: ReactNode }) {
  const { isOrgAdmin } = useAuth()
  if (!isOrgAdmin) return <Navigate to="/" replace />
  return <>{children}</>
}
