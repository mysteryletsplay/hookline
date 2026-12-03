import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'
import { ApiError } from '../lib/api'
import Logo from '../components/Logo'

const inputClass =
  'w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-slate-100 outline-none focus:border-indigo-500'
const labelClass = 'mb-1 block text-sm font-medium text-slate-300'

export default function Login() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  // Second step, shown once the server reports that the (correct)
  // credentials belong to an account that must change its password first —
  // the bootstrap admin on its first sign-in.
  const [mustChangePassword, setMustChangePassword] = useState(false)
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    if (mustChangePassword && newPassword !== confirmPassword) {
      setError('The two new passwords do not match')
      return
    }
    setSubmitting(true)
    try {
      await login(username, password, mustChangePassword ? newPassword : undefined)
      navigate('/')
    } catch (err) {
      if (err instanceof ApiError && err.passwordChangeRequired) {
        // First time we hear about it: just switch to the second step.
        // Afterwards the message says what is wrong with the new password.
        setError(mustChangePassword ? err.message : null)
        setMustChangePassword(true)
      } else {
        setError(err instanceof ApiError ? err.message : 'Login failed')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-slate-950 px-4">
      <div className="w-full max-w-sm rounded-lg border border-slate-800 bg-slate-900 p-8 shadow-xl">
        <div className="mb-6 flex items-center gap-2">
          <Logo size={26} />
          <h1 className="text-xl font-semibold text-slate-50">HookLine</h1>
        </div>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label htmlFor="username" className={labelClass}>
              Username
            </label>
            <input
              id="username"
              type="text"
              autoComplete="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className={inputClass}
              readOnly={mustChangePassword}
              required
            />
          </div>
          <div>
            <label htmlFor="password" className={labelClass}>
              {mustChangePassword ? 'Current password' : 'Password'}
            </label>
            <input
              id="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className={inputClass}
              readOnly={mustChangePassword}
              required
            />
          </div>
          {mustChangePassword && (
            <>
              <p className="rounded-lg border border-amber-900 bg-amber-950/40 px-3 py-2 text-sm text-amber-200">
                This account is using a temporary password. Choose a new one to continue.
              </p>
              <div>
                <label htmlFor="new-password" className={labelClass}>
                  New password
                </label>
                <input
                  id="new-password"
                  type="password"
                  autoComplete="new-password"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  className={inputClass}
                  minLength={8}
                  autoFocus
                  required
                />
              </div>
              <div>
                <label htmlFor="confirm-password" className={labelClass}>
                  Repeat new password
                </label>
                <input
                  id="confirm-password"
                  type="password"
                  autoComplete="new-password"
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  className={inputClass}
                  minLength={8}
                  required
                />
              </div>
            </>
          )}
          {error && <p className="text-sm text-red-400">{error}</p>}
          <button
            type="submit"
            disabled={submitting}
            className="w-full rounded-lg bg-indigo-600 px-3 py-2 font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
          >
            {submitting ? 'Signing in…' : mustChangePassword ? 'Set password and sign in' : 'Sign in'}
          </button>
        </form>
      </div>
    </div>
  )
}
