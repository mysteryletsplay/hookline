import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react'
import { type User, getStoredApiKey, login as apiLogin, logout as apiLogout } from '../lib/api'

interface AuthContextValue {
  user: User | null
  loading: boolean
  isSuperAdmin: boolean
  isOrgAdmin: boolean
  login: (username: string, password: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

const CACHED_USER_KEY = 'hookline_user'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)

  // There is no dedicated "/api/me" endpoint yet. login() already returns
  // the full User, so we cache it alongside the API key (sessionStorage,
  // cleared on logout/tab close) purely so a page refresh doesn't need to
  // re-authenticate — the cached value is never trusted for authorization,
  // only for display; every real permission check happens server-side.
  useEffect(() => {
    const key = getStoredApiKey()
    const cached = sessionStorage.getItem(CACHED_USER_KEY)
    if (key && cached) {
      try {
        setUser(JSON.parse(cached) as User)
      } catch {
        // Corrupt cache — ignore and fall through to the logged-out state.
      }
    }
    setLoading(false)
  }, [])

  const login = useCallback(async (username: string, password: string) => {
    const u = await apiLogin(username, password)
    sessionStorage.setItem(CACHED_USER_KEY, JSON.stringify(u))
    setUser(u)
  }, [])

  const logout = useCallback(() => {
    apiLogout()
    sessionStorage.removeItem(CACHED_USER_KEY)
    setUser(null)
  }, [])

  const isSuperAdmin = user?.role?.slug === 'super_admin'
  const isOrgAdmin = user?.role?.slug === 'admin' || isSuperAdmin

  return (
    <AuthContext.Provider value={{ user, loading, isSuperAdmin, isOrgAdmin, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return ctx
}
