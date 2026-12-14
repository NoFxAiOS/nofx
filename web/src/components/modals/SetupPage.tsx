import React, { useState, useEffect } from 'react'
import { Eye, EyeOff } from 'lucide-react'
import { useAuth } from '../../contexts/AuthContext'
import { getSystemConfig, invalidateSystemConfig } from '../../lib/config'
import { InsecureOriginWarning } from '../auth/InsecureOriginWarning'
import { useLanguage } from '../../contexts/LanguageContext'

const labels = {
  zh: {
    welcome: 'Welcome to NOFX',
    subtitle: 'Create your account to get started',
    email: 'Email',
    emailPlaceholder: 'you@example.com',
    password: 'Password',
    passwordPlaceholder: 'At least 8 characters',
    passwordError: 'Password must be at least 8 characters',
    submit: 'Get Started',
    submitting: 'Creating account...',
    setupFailed: 'Setup failed, please try again',
    singleUser: 'Single-user system — this is the only account',
    setupToken: 'Setup token',
    setupTokenPlaceholder: 'Printed in the server log at startup',
    setupTokenHelp:
      'Only the person who runs this server can create its account. Find the token with: docker compose logs nofx | grep "Setup token" (or use your NOFX_SETUP_TOKEN).',
  },
  en: {
    welcome: 'Welcome to NOFX',
    subtitle: 'Create your account to get started',
    email: 'Email',
    emailPlaceholder: 'you@example.com',
    password: 'Password',
    passwordPlaceholder: 'At least 8 characters',
    passwordError: 'Password must be at least 8 characters',
    submit: 'Get Started',
    submitting: 'Creating account...',
    setupFailed: 'Setup failed, please try again',
    singleUser: 'Single-user system — this is the only account',
    setupToken: 'Setup token',
    setupTokenPlaceholder: 'Printed in the server log at startup',
    setupTokenHelp:
      'Only the person who runs this server can create its account. Find the token with: docker compose logs nofx | grep "Setup token" (or use your NOFX_SETUP_TOKEN).',
  },
  id: {
    welcome: 'Selamat Datang di NOFX',
    subtitle: 'Buat akun untuk memulai',
    email: 'Email',
    emailPlaceholder: 'you@example.com',
    password: 'Kata Sandi',
    passwordPlaceholder: 'Minimal 8 karakter',
    passwordError: 'Kata sandi minimal 8 karakter',
    submit: 'Mulai',
    submitting: 'Membuat akun...',
    setupFailed: 'Gagal membuat akun, coba lagi',
    singleUser: 'Sistem pengguna tunggal — ini satu-satunya akun',
    setupToken: 'Token penyiapan',
    setupTokenPlaceholder: 'Tercetak di log server saat mulai',
    setupTokenHelp:
      'Hanya orang yang menjalankan server ini yang dapat membuat akunnya. Temukan token dengan: docker compose logs nofx | grep "Setup token" (atau gunakan NOFX_SETUP_TOKEN Anda).',
  },
} as const

export function SetupPage() {
  const { language } = useLanguage()
  const { register } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [setupToken, setSetupToken] = useState('')
  const [setupTokenRequired, setSetupTokenRequired] = useState(true)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    // Older servers do not send the flag and do not check a token.
    getSystemConfig()
      .then((config) =>
        setSetupTokenRequired(config.setup_token_required === true)
      )
      .catch(() => setSetupTokenRequired(true))
  }, [])

  // Clean up any stale auth/onboarding state on setup page load
  useEffect(() => {
    localStorage.removeItem('auth_token')
    localStorage.removeItem('auth_user')
    localStorage.removeItem('user_id')
    localStorage.removeItem('nofx_beginner_onboarding_completed')
    localStorage.removeItem('nofx_beginner_wallet_address')
  }, [])

  const l = labels[language as keyof typeof labels] || labels.en

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (password.length < 8) {
      setError(l.passwordError)
      return
    }
    setLoading(true)
    const result = await register(
      email,
      password,
      undefined,
      'beginner',
      setupToken.trim() || undefined
    )
    setLoading(false)
    if (result.success) {
      invalidateSystemConfig()
    } else {
      setError(result.message || l.setupFailed)
    }
  }

  return (
    <div className="relative min-h-screen w-full overflow-hidden bg-nofx-bg">
      {/* Decorative background - simulates the main app behind a modal */}

      {/* Grid */}
      <div className="absolute inset-0 pointer-events-none">
        <div
          className="absolute inset-x-0 bottom-0 h-[60vh] bg-[linear-gradient(to_right,#80808012_1px,transparent_1px),linear-gradient(to_bottom,#80808012_1px,transparent_1px)] bg-size-[40px_40px] mask-[radial-gradient(ellipse_60%_50%_at_50%_0%,#000_70%,transparent_100%)] opacity-40"
          style={{
            transform:
              'perspective(500px) rotateX(60deg) translateY(80px) scale(2)',
          }}
        />
      </div>

      {/* Glow spots */}
      <div className="absolute inset-0 overflow-hidden pointer-events-none">
        <div className="absolute top-[10%] left-[15%] w-[500px] h-[500px] bg-nofx-gold/8 rounded-full blur-[150px]" />
        <div className="absolute bottom-[5%] right-[10%] w-[400px] h-[400px] bg-nofx-gold/6 rounded-full blur-[140px]" />
        <div className="absolute top-[40%] right-[30%] w-[300px] h-[300px] bg-nofx-success/4 rounded-full blur-[120px]" />
      </div>

      {/* Faux UI elements in background to simulate the app */}
      <div className="absolute inset-0 pointer-events-none opacity-[0.06]">
        {/* Fake header bar */}
        <div className="h-14 border-b border-nofx-text/20 flex items-center px-6 gap-4">
          <div className="w-8 h-8 rounded-lg bg-nofx-text/40" />
          <div className="h-3 w-20 rounded-sm bg-nofx-text/30" />
          <div className="h-3 w-16 rounded-sm bg-nofx-text/20 ml-4" />
          <div className="h-3 w-16 rounded-sm bg-nofx-text/20" />
          <div className="h-3 w-16 rounded-sm bg-nofx-text/20" />
        </div>
        {/* Fake content cards */}
        <div className="p-6 grid grid-cols-4 gap-4 mt-2">
          {[...Array(4)].map((_, i) => (
            <div
              key={i}
              className="h-24 rounded-xl border border-nofx-text/15 bg-nofx-text/5"
            />
          ))}
        </div>
        <div className="px-6 mt-2">
          <div className="h-64 rounded-xl border border-nofx-text/15 bg-nofx-text/5" />
        </div>
      </div>

      {/* Blur overlay */}
      <div className="absolute inset-0 backdrop-blur-md bg-nofx-bg/60" />

      {/* Modal card */}
      <div className="relative z-10 flex min-h-screen items-center justify-center px-4 py-16">
        <div className="w-full max-w-sm animate-[fadeInUp_0.4s_ease-out]">
          {/* Logo + Title */}
          <div className="text-center mb-8">
            <div className="flex justify-center mb-4">
              <div className="relative">
                <div className="absolute -inset-4 bg-nofx-gold/20 rounded-full blur-2xl" />
                <img
                  src="/icons/nofx-flow.svg"
                  alt="NOFX"
                  className="w-14 h-14 relative z-10"
                />
              </div>
            </div>
            <h1 className="text-2xl font-bold text-nofx-text mb-1.5">
              {l.welcome}
            </h1>
            <p className="text-nofx-text-muted text-sm">{l.subtitle}</p>
          </div>

          {/* Card */}
          <div className="bg-nofx-bg-lighter backdrop-blur-2xl border border-[rgba(25,36,52,0.14)] rounded-2xl p-8 shadow-lg">
            <InsecureOriginWarning />
            <form onSubmit={handleSubmit} className="space-y-5">
              {/* Email */}
              <div>
                <label className="block text-xs font-medium text-nofx-text-muted mb-2">
                  {l.email}
                </label>
                <input
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="w-full bg-nofx-bg-deeper border border-[rgba(25,36,52,0.14)] rounded-xl px-4 py-3 text-sm text-nofx-text placeholder-nofx-text-muted focus:outline-hidden focus:border-nofx-gold/60 focus:ring-1 focus:ring-nofx-gold/30 transition-all"
                  placeholder={l.emailPlaceholder}
                  required
                  autoFocus
                />
              </div>

              {/* Password */}
              <div>
                <label className="block text-xs font-medium text-nofx-text-muted mb-2">
                  {l.password}
                </label>
                <div className="relative">
                  <input
                    type={showPassword ? 'text' : 'password'}
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    className="w-full bg-nofx-bg-deeper border border-[rgba(25,36,52,0.14)] rounded-xl px-4 py-3 pr-11 text-sm text-nofx-text placeholder-nofx-text-muted focus:outline-hidden focus:border-nofx-gold/60 focus:ring-1 focus:ring-nofx-gold/30 transition-all"
                    placeholder={l.passwordPlaceholder}
                    required
                  />
                  <button
                    type="button"
                    onClick={() => setShowPassword(!showPassword)}
                    className="absolute right-3.5 top-1/2 -translate-y-1/2 text-nofx-text-muted hover:text-nofx-text transition-colors"
                  >
                    {showPassword ? <EyeOff size={16} /> : <Eye size={16} />}
                  </button>
                </div>
              </div>

              {/* Setup token */}
              {setupTokenRequired && (
                <div>
                  <label
                    htmlFor="setup-token"
                    className="block text-xs font-medium text-nofx-text-muted mb-2"
                  >
                    {l.setupToken}
                  </label>
                  <input
                    id="setup-token"
                    type="text"
                    value={setupToken}
                    onChange={(e) => setSetupToken(e.target.value)}
                    className="w-full bg-nofx-bg-deeper border border-[rgba(25,36,52,0.14)] rounded-xl px-4 py-3 text-sm font-mono text-nofx-text placeholder-nofx-text-muted focus:outline-hidden focus:border-nofx-gold/60 focus:ring-1 focus:ring-nofx-gold/30 transition-all"
                    placeholder={l.setupTokenPlaceholder}
                    autoComplete="off"
                    spellCheck={false}
                    required
                  />
                  <p className="text-[11px] leading-relaxed text-nofx-text-muted mt-2">
                    {l.setupTokenHelp}
                  </p>
                </div>
              )}

              {/* Error */}
              {error && (
                <p className="text-xs text-nofx-danger bg-nofx-danger/10 border border-nofx-danger/20 rounded-lg px-3 py-2">
                  {error}
                </p>
              )}

              {/* Submit */}
              <button
                type="submit"
                disabled={loading}
                className="w-full bg-nofx-gold hover:bg-nofx-gold-highlight active:scale-[0.98] text-nofx-bg font-semibold py-3 rounded-xl text-sm transition-all disabled:opacity-50 disabled:cursor-not-allowed mt-2"
              >
                {loading ? l.submitting : l.submit}
              </button>
            </form>
          </div>

          <p className="text-center text-xs text-nofx-text-muted mt-6">
            {l.singleUser}
          </p>
        </div>
      </div>

      <style>{`
        @keyframes fadeInUp {
          from { opacity: 0; transform: translateY(20px); }
          to { opacity: 1; transform: translateY(0); }
        }
      `}</style>
    </div>
  )
}
