import { useLanguage } from '../contexts/LanguageContext'
import { t } from '../i18n/translations'

// Strategy Market — embedded vergex.trade/explore.
//
// vergex.trade only allows its page to be framed by the origins listed in its
// `Content-Security-Policy: frame-ancestors` header. On any other self-hosted
// NOFX domain the browser blocks the iframe, so show an explanation and a
// direct link instead of an opaque blocked frame.
//
// Shared by Data and Strategy Market so embed permissions stay consistent.
export const VERGEX_EMBED_URL = 'https://vergex.trade/explore'

export const VERGEX_EMBED_ALLOWED_ORIGINS = [
  'https://nofxos.ai',
  'https://www.nofxos.ai',
  'http://localhost:3000',
  'http://127.0.0.1:3000',
] as const

export function isVergexEmbedAllowed(origin: string): boolean {
  return (VERGEX_EMBED_ALLOWED_ORIGINS as readonly string[]).includes(origin)
}

export function StrategyMarketPage() {
  const { language } = useLanguage()
  const origin = typeof window === 'undefined' ? '' : window.location.origin
  const embedAllowed = isVergexEmbedAllowed(origin)

  const externalLink = (
    <a
      href={VERGEX_EMBED_URL}
      target="_blank"
      rel="noopener noreferrer"
      className="inline-flex items-center rounded-lg border border-[rgba(25,36,52,0.14)] bg-nofx-bg-lighter px-4 py-2 text-sm font-medium text-nofx-text transition-colors hover:border-nofx-gold/50"
    >
      {t('strategyMarket.openInNewTab', language)}
    </a>
  )

  if (!embedAllowed) {
    return (
      <div className="flex h-[calc(100vh-64px)] w-full items-center justify-center bg-nofx-bg-deeper p-6">
        <div className="max-w-lg rounded-lg border border-[rgba(25,36,52,0.14)] bg-nofx-bg-lighter p-6 text-center">
          <h1 className="text-base font-semibold text-nofx-text">
            {t('strategyMarket.embedBlockedTitle', language)}
          </h1>
          <p className="mt-2 text-sm leading-5 text-nofx-text-muted">
            {t('strategyMarket.embedBlockedDescription', language)}
          </p>
          <div className="mt-4">{externalLink}</div>
        </div>
      </div>
    )
  }

  return (
    <div className="flex h-[calc(100vh-64px)] w-full flex-col">
      <div className="flex justify-end border-b border-[rgba(25,36,52,0.14)] px-4 py-2">
        {externalLink}
      </div>
      <iframe
        src={VERGEX_EMBED_URL}
        title={t('strategyMarket', language) || 'Strategy Market'}
        className="w-full flex-1 border-0"
        // Permission policy: keep minimal. `fullscreen` matches the existing
        // DataPage iframe; `clipboard-write` was previously listed but is
        // not needed by the embedded view and would let the iframe silently
        // overwrite the user's clipboard (classic clipboard-hijack pattern,
        // e.g. swap a copied wallet address). Drop it.
        allow="fullscreen"
        // Sandbox grants vergex.trade only what it actually needs to render
        // the explore page: run scripts, talk to its own origin / wallet
        // providers (allow-same-origin), submit search forms, open external
        // links in new tabs. Notably absent:
        //   - allow-top-navigation: prevents the iframe from navigating the
        //     parent NOFX shell to an arbitrary URL.
        //   - allow-modals / allow-pointer-lock / allow-orientation-lock:
        //     not needed for a strategy list view.
        //   - allow-storage-access-by-user-activation: keeps any third-party
        //     storage access prompts out of the embedded surface.
        sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox"
        referrerPolicy="strict-origin-when-cross-origin"
      />
    </div>
  )
}
