import { useCallback, useState, type ReactNode } from 'react'
import {
  type ActiveOrganization,
  type SecurityKeyStep,
  type User,
  completeSecurityKeyLogin,
  getActiveOrganization,
  getStoredApiKey,
  login as apiLogin,
  logout as apiLogout,
  setActiveOrganization,
} from '../lib/api'
import { AuthContext } from './useAuth'

const CACHED_USER_KEY = 'hookline_user'

// There is no dedicated "/api/me" endpoint yet. login() already returns
// the full User, so we cache it alongside the session token (sessionStorage,
// cleared on logout/tab close) purely so a page refresh doesn't need to
// re-authenticate — the cached value is never trusted for authorization,
// only for display; every real permission check happens server-side.
function readCachedUser(): User | null {
  const cached = sessionStorage.getItem(CACHED_USER_KEY)
  if (!getStoredApiKey() || !cached) return null
  try {
    return JSON.parse(cached) as User
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(readCachedUser)
  const [activeOrg, setActiveOrg] = useState<ActiveOrganization | null>(() =>
    readCachedUser() ? getActiveOrganization() : null,
  )

  const enter = useCallback((u: User) => {
    sessionStorage.setItem(CACHED_USER_KEY, JSON.stringify(u))
    setActiveOrganization(null)
    setActiveOrg(null)
    setUser(u)
  }, [])

  const login = useCallback(
    async (username: string, password: string, newPassword?: string) => {
      const result = await apiLogin(username, password, newPassword)
      if ('loginToken' in result) return result
      enter(result)
      return null
    },
    [enter],
  )

  const completeSecurityKey = useCallback(
    async (step: SecurityKeyStep, name?: string) => enter(await completeSecurityKeyLogin(step, name)),
    [enter],
  )

  const logout = useCallback(() => {
    apiLogout()
    sessionStorage.removeItem(CACHED_USER_KEY)
    setUser(null)
    setActiveOrg(null)
  }, [])

  const openOrganization = useCallback((org: ActiveOrganization) => {
    setActiveOrganization(org)
    setActiveOrg({ id: org.id, name: org.name })
  }, [])

  const closeOrganization = useCallback(() => {
    setActiveOrganization(null)
    setActiveOrg(null)
  }, [])

  const isSuperAdmin = user?.role?.slug === 'super_admin'
  const isOrgAdmin = user?.role?.slug === 'admin' || isSuperAdmin
  // Display only, like the two above: the server refuses an auditor's writes.
  const canEdit = user?.role?.slug !== 'auditor'

  return (
    <AuthContext.Provider
      value={{
        user,
        isSuperAdmin,
        isOrgAdmin,
        canEdit,
        activeOrg,
        workingOrgId: activeOrg?.id ?? user?.organization_id ?? 0,
        workingOrgName: activeOrg?.name ?? user?.organization?.name ?? 'Your organization',
        openOrganization,
        closeOrganization,
        login,
        completeSecurityKey,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}
