import { createContext, useContext } from 'react'
import type { User } from '../lib/api'

export interface AuthContextValue {
  user: User | null
  isSuperAdmin: boolean
  isOrgAdmin: boolean
  login: (username: string, password: string, newPassword?: string) => Promise<void>
  logout: () => void
}

export const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return ctx
}
