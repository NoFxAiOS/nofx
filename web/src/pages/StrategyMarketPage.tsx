import { ExternalLink, AlertTriangle } from 'lucide-react'
import { useLanguage } from '../contexts/LanguageContext'
import { t } from '../i18n/translations'

export const VERGEX_EXPLORE_URL = 'https://vergex.trade/explore'

const VERGEX_ALLOWED_EMBED_ORIGINS = new Set([
  'https://nofxos.ai',
  'https://www.nofxos.ai',
  'http://127.0.0.1:3000',
  'http://localhost:3000',
])

export function isSupportedVergexEmbedOrigin(
  origin: string | undefined
): boolean {
  if (!origin) return false
  return VERGEX_ALLOWED_EMBED_ORIGINS.has(origin)
}

// Strategy Market — embedded vergex.trade/explore.
//
// vergex.trade now lists the official NOFX origins in its enforced
// `Content-Security-Policy: frame-ancestors 'self' https://nofxos.ai
// https://www.nofxos.ai http://127.0.0.1:3000 http://localhost:3000` for the
// /explore path, so cross-origin embedding works there. Self-hosted custom
// domains are outside `frame-ancestors`, so we always surface a direct
// "Open Vergex in a new tab" fallback and explain the CSP restriction when
// running from a custom origin.
//
// Shared by Data and Strategy Market so embed permissions stay consistent.
export function StrategyMarketPage({
  originOverride,
}: { originOverride?: string } = {}) {
  const { language } = useLanguage()
  const currentOrigin =
    originOverride ??
    (typeof window !== 'undefined' ? window.location.origin : '')
  const embedAllowed = isSupportedVergexEmbedOrigin(currentOrigin)
  const resolvedTitle = t('strategyMarket.title', language)
  const titleText =
    typeof resolvedTitle === 'string' &&
    resolvedTitle !== 'strategyMarket.title'
      ? resolvedTitle
      : 'Strategy Market'

  return (
    <div className="flex h-[calc(100vh-64px)] w-full flex-col">
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border/60 bg-background/80 px-4 py-2 text-sm">
        <div className="flex items-center gap-2 text-muted-foreground">
          {!embedAllowed && (
            <>
              <AlertTriangle className="h-4 w-4 shrink-0 text-amber-400" />
              <span>
                Vergex restricts iframe embedding via{' '}
                <code>frame-ancestors</code> to official NOFX origins. If this
                self-hosted origin ({currentOrigin || 'custom domain'}) is
                blocked below, open Vergex directly.
              </span>
            </>
          )}
          {embedAllowed && (
            <span>Embedded via vergex.trade &mdash; having trouble?</span>
          )}
        </div>
        <a
          href={VERGEX_EXPLORE_URL}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex items-center gap-1.5 rounded-md border border-primary/40 bg-primary/10 px-3 py-1.5 text-xs font-medium text-primary hover:bg-primary/20 transition-colors"
        >
          <span>Open Vergex in a new tab</span>
          <ExternalLink className="h-3.5 w-3.5" />
        </a>
      </div>
      <div className="min-h-0 flex-1">
        <iframe
          src={VERGEX_EXPLORE_URL}
          title={titleText}
          className="h-full w-full border-0"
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
    </div>
  )
}
