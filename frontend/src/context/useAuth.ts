import { createContext, useContext } from 'react'
import type { ActiveOrganization, SecurityKeyStep, User } from '../lib/api'

export interface AuthContextValue {
  user: User | null
  isSuperAdmin: boolean
  isOrgAdmin: boolean
  /** False for the read-only auditor role: the pages then hide everything that changes data. */
  canEdit: boolean
  /** The organization a Super Admin has opened; null in the all-organizations view and for everyone else. */
  activeOrg: ActiveOrganization | null
  /** The organization the pages currently show: the opened one, else the account's own. */
  workingOrgId: number
  workingOrgName: string
  openOrganization: (org: ActiveOrganization) => void
  closeOrganization: () => void
  /**
   * Signs in. Resolves with null when that is done, or with the security
   * key step the account has to take first (see completeSecurityKey).
   */
  login: (username: string, password: string, newPassword?: string) => Promise<SecurityKeyStep | null>
  /** Asks the security key and finishes the login. `name` names a newly registered key. */
  completeSecurityKey: (step: SecurityKeyStep, name?: string) => Promise<void>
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
