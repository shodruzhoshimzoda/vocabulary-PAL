import { useState } from 'react'
import { Check, Circle, Eye, EyeOff } from 'lucide-react'
import { passwordRules } from '../utils/password'

const EMAIL_ERRORS = {
  required: 'Введи email',
  invalid: 'Неверный формат email',
}

export default function AuthPage({ auth }) {
  const [mode, setMode] = useState('login') // login | register
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [fields, setFields] = useState({})
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const isRegister = mode === 'register'
  const rules = passwordRules(password)
  const canSubmit = email.trim() !== '' && password !== '' && (!isRegister || rules.every((r) => r.ok))

  function switchMode(next) {
    setMode(next)
    setFields({})
    setError('')
  }

  async function submit(e) {
    e.preventDefault()
    setLoading(true)
    setFields({})
    setError('')
    try {
      if (isRegister) await auth.register(email, password)
      else await auth.login(email, password)
    } catch (err) {
      setFields(err.fields ?? {})
      setError(Object.keys(err.fields ?? {}).length ? '' : err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="brand auth-brand" role="img" aria-label="vocabulary-PAL">
          <img src="/favicon.svg" alt="" />
          <span className="brand-text" aria-hidden="true">ocabulary<b>-PAL</b></span>
        </div>

        <div className="seg auth-tabs">
          <button type="button" className={`seg-btn ${!isRegister ? 'active' : ''}`} onClick={() => switchMode('login')}>
            Sign in
          </button>
          <button type="button" className={`seg-btn ${isRegister ? 'active' : ''}`} onClick={() => switchMode('register')}>
            Sign up
          </button>
        </div>

        <form onSubmit={submit} className="auth-form">
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="Email"
            autoComplete="email"
            className={fields.email ? 'invalid' : ''}
            autoFocus
          />
          {fields.email && <small className="field-error">{EMAIL_ERRORS[fields.email] ?? fields.email}</small>}

          <div className="password-field">
            <input
              type={showPassword ? 'text' : 'password'}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Password"
              autoComplete={isRegister ? 'new-password' : 'current-password'}
              className={fields.password ? 'invalid' : ''}
            />
            <button
              type="button"
              className="password-toggle"
              onClick={() => setShowPassword((v) => !v)}
              aria-label={showPassword ? 'Hide password' : 'Show password'}
            >
              {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
            </button>
          </div>
          {fields.password && <small className="field-error">Пароль не подходит под правила ниже</small>}

          {isRegister && (
            <ul className="password-rules">
              {rules.map((rule) => (
                <li key={rule.id} className={rule.ok ? 'ok' : ''}>
                  {rule.ok ? <Check size={14} /> : <Circle size={14} />} {rule.label}
                </li>
              ))}
            </ul>
          )}

          {error && <small className="field-error">{error}</small>}

          <button className="btn" type="submit" disabled={!canSubmit || loading}>
            {loading ? 'Please wait…' : isRegister ? 'Create account' : 'Sign in'}
          </button>
        </form>
      </div>
    </div>
  )
}