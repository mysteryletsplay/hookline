import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../context/useAuth'
import { ApiError, type SecurityKeyStep } from '../lib/api'
import { WEBAUTHN_UNAVAILABLE, webAuthnAvailable, webAuthnErrorMessage } from '../lib/webauthn'
import Logo from '../components/Logo'

const inputClass =
  'w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-slate-100 outline-none focus:border-indigo-500'
const labelClass = 'mb-1 block text-sm font-medium text-slate-300'
const buttonClass =
  'w-full rounded-lg bg-indigo-600 px-3 py-2 font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50'

export default function Login() {
  const { login, completeSecurityKey } = useAuth()
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  // Second step, shown once the server reports that the (correct)
  // credentials belong to an account that must change its password first —
  // the bootstrap admin on its first sign-in.
  const [mustChangePassword, setMustChangePassword] = useState(false)
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  // Set once the password was accepted and the account continues with a
  // security key: one it has, or its first one, which it must register.
  const [keyStep, setKeyStep] = useState<SecurityKeyStep | null>(null)
  const [keyName, setKeyName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  function backToPassword(message: string | null) {
    setKeyStep(null)
    setPassword('')
    setNewPassword('')
    setConfirmPassword('')
    setMustChangePassword(false)
    setError(message)
  }

  async function askSecurityKey(step: SecurityKeyStep) {
    setError(null)
    setSubmitting(true)
    try {
      await completeSecurityKey(step, keyName)
      // Somebody who just registered their first key is shown where to add
      // a second one.
      navigate(step.mode === 'register' ? '/settings?tab=security&first=1' : '/')
    } catch (err) {
      if (err instanceof ApiError) {
        // The server refused the answer; its challenge is used up.
        backToPassword(err.message)
      } else {
        // The browser returned nothing. The same challenge can be tried again.
        setError(webAuthnErrorMessage(err))
      }
    } finally {
      setSubmitting(false)
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    if (mustChangePassword && newPassword !== confirmPassword) {
      setError('The two new passwords do not match')
      return
    }
    setSubmitting(true)
    try {
      const step = await login(username, password, mustChangePassword ? newPassword : undefined)
      if (!step) {
        navigate('/')
        return
      }
      setKeyStep(step)
      if (!webAuthnAvailable()) {
        setError(WEBAUTHN_UNAVAILABLE)
      } else if (step.mode === 'login') {
        // Ask for the key right away; the button stays as a second try.
        await askSecurityKey(step)
      }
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
        {keyStep ? (
          <form
            className="space-y-4"
            onSubmit={(e) => {
              e.preventDefault()
              void askSecurityKey(keyStep)
            }}
          >
            {keyStep.mode === 'login' ? (
              <p className="text-sm text-slate-300">
                Signing in as <span className="font-medium text-slate-100">{username}</span>. Connect your security key
                and touch it when it blinks, or follow what your browser asks for.
              </p>
            ) : (
              <>
                <p className="rounded-lg border border-amber-900 bg-amber-950/40 px-3 py-2 text-sm text-amber-200">
                  Your account needs a security key (FIDO2). Register one now to finish signing in. You will use it at
                  every sign-in from now on.
                </p>
                <div>
                  <label htmlFor="key-name" className={labelClass}>
                    Name for this key
                  </label>
                  <input
                    id="key-name"
                    type="text"
                    value={keyName}
                    onChange={(e) => setKeyName(e.target.value)}
                    className={inputClass}
                    maxLength={64}
                    placeholder="e.g. YubiKey on my keyring"
                    autoFocus
                  />
                </div>
              </>
            )}
            {error && <p className="text-sm text-red-400">{error}</p>}
            <button type="submit" disabled={submitting || !webAuthnAvailable()} className={buttonClass}>
              {submitting
                ? 'Waiting for the security key…'
                : keyStep.mode === 'register'
                  ? 'Register security key and sign in'
                  : 'Use security key'}
            </button>
            <button
              type="button"
              className="w-full text-center text-sm text-slate-400 hover:text-slate-200"
              onClick={() => backToPassword(null)}
            >
              Back to the password
            </button>
            {keyStep.mode === 'login' && (
              <p className="text-xs text-slate-500">
                Lost your key? An administrator of your organization can reset your security keys.
              </p>
            )}
          </form>
        ) : (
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
            <button type="submit" disabled={submitting} className={buttonClass}>
              {submitting ? 'Signing in…' : mustChangePassword ? 'Set password and sign in' : 'Sign in'}
            </button>
          </form>
        )}
      </div>
    </div>
  )
}
