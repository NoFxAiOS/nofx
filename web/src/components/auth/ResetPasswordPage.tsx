import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useLanguage } from '../../contexts/LanguageContext'
import { t } from '../../i18n/translations'
import { Header } from '../common/Header'
import { ArrowLeft, KeyRound, Copy, Check } from 'lucide-react'
import { toast } from 'sonner'

const RESET_PASSWORD_COMMAND = 'nofx reset-password --email you@example.com'

export function ResetPasswordPage() {
  const { language } = useLanguage()
  const navigate = useNavigate()
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(RESET_PASSWORD_COMMAND)
      setCopied(true)
      toast.success(t('copy', language))
      setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error(t('copy', language))
    }
  }

  return (
    <div className="min-h-screen" style={{ background: 'var(--background)' }}>
      <Header simple />

      <div
        className="flex items-center justify-center"
        style={{ minHeight: 'calc(100vh - 80px)' }}
      >
        <div className="w-full max-w-md">
          {/* Back to Login */}
          <button
            onClick={() => navigate('/login')}
            className="flex items-center gap-2 mb-6 text-sm hover:text-[var(--nofx-accent)] transition-colors"
            style={{ color: 'var(--text-tertiary)' }}
          >
            <ArrowLeft className="w-4 h-4" />
            {t('backToLogin', language)}
          </button>

          {/* Logo */}
          <div className="text-center mb-8">
            <div
              className="w-16 h-16 mx-auto mb-4 flex items-center justify-center rounded-full"
              style={{ background: 'rgba(41,91,232, 0.1)' }}
            >
              <KeyRound className="w-8 h-8" style={{ color: 'var(--nofx-accent)' }} />
            </div>
            <h1 className="text-2xl font-bold" style={{ color: 'var(--text-primary)' }}>
              {t('resetPasswordTitle', language)}
            </h1>
          </div>

          {/* CLI recovery instructions */}
          <div
            className="rounded-lg p-6"
            style={{ background: 'var(--panel-bg)', border: '1px solid var(--panel-border)' }}
          >
            <p
              className="text-sm leading-relaxed mb-4"
              style={{ color: 'var(--text-primary)' }}
            >
              {t('resetPasswordCliIntro', language)}
            </p>

            <div
              className="flex items-center justify-between gap-3 rounded-sm px-3 py-3 font-mono text-xs"
              style={{ background: 'var(--panel-bg-hover)', border: '1px solid var(--panel-border)' }}
            >
              <code
                className="break-all"
                style={{ color: 'var(--nofx-accent)' }}
              >
                {RESET_PASSWORD_COMMAND}
              </code>
              <button
                type="button"
                onClick={handleCopy}
                className="shrink-0 btn-icon"
                style={{ color: 'var(--text-tertiary)' }}
                aria-label={t('copy', language)}
              >
                {copied ? (
                  <Check className="w-4 h-4" style={{ color: 'var(--binance-green)' }} />
                ) : (
                  <Copy className="w-4 h-4" />
                )}
              </button>
            </div>

            <p
              className="text-xs leading-relaxed mt-4"
              style={{ color: 'var(--text-tertiary)' }}
            >
              {t('resetPasswordCliSecurityNote', language)}
            </p>
          </div>
        </div>
      </div>
    </div>
  )
}
