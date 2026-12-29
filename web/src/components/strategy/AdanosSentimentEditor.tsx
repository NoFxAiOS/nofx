import { ExternalLink } from 'lucide-react'
import type { IndicatorConfig } from '../../types'
import { indicator, ts } from '../../i18n/strategy-translations'

export function AdanosSentimentEditor({
  config,
  onChange,
  disabled,
  language,
}: {
  config: IndicatorConfig
  onChange: (patch: Partial<IndicatorConfig>) => void
  disabled?: boolean
  language: string
}) {
  const inputClass =
    'w-full rounded-lg border border-[rgba(25,36,52,0.14)] bg-nofx-bg px-3 py-2 text-sm text-nofx-text'
  return (
    <section className="space-y-4 border-t border-[rgba(25,36,52,0.14)] py-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <label className="flex items-center gap-2 text-sm font-semibold text-nofx-text">
          <input
            type="checkbox"
            checked={config.enable_adanos_sentiment || false}
            disabled={disabled}
            onChange={(event) =>
              onChange({ enable_adanos_sentiment: event.target.checked })
            }
          />
          {ts(indicator.adanosSentiment, language)}
        </label>
        <a
          href="https://api.adanos.com/docs/"
          target="_blank"
          rel="noopener noreferrer"
          className="flex items-center gap-1 text-sm text-nofx-text-muted"
        >
          <ExternalLink className="h-4 w-4" />
          {ts(indicator.adanosDocs, language)}
        </a>
      </div>
      {config.enable_adanos_sentiment && (
        <fieldset disabled={disabled} className="grid gap-4 sm:grid-cols-3">
          <label className="min-w-0 space-y-2">
            <span className="text-xs text-nofx-text-muted">
              {ts(indicator.adanosSource, language)}
            </span>
            <select
              value={config.adanos_source || 'reddit_crypto'}
              className={inputClass}
              onChange={(event) =>
                onChange({
                  adanos_source: event.target
                    .value as IndicatorConfig['adanos_source'],
                })
              }
            >
              <option value="reddit_crypto">Reddit Crypto</option>
              <option value="reddit_stocks">Reddit Stocks</option>
              <option value="x_stocks">X Stocks</option>
              <option value="news_stocks">News Stocks</option>
              <option value="polymarket_stocks">Polymarket Stocks</option>
            </select>
          </label>
          <label className="min-w-0 space-y-2">
            <span className="text-xs text-nofx-text-muted">
              {ts(indicator.adanosDays, language)}
            </span>
            <input
              type="number"
              min={1}
              max={30}
              value={config.adanos_days || 7}
              className={inputClass}
              onChange={(event) =>
                onChange({
                  adanos_days: Math.max(
                    1,
                    Math.min(30, parseInt(event.target.value) || 7)
                  ),
                })
              }
            />
          </label>
          <label className="min-w-0 space-y-2">
            <span className="text-xs text-nofx-text-muted">
              {ts(indicator.adanosMaxSymbols, language)}
            </span>
            <input
              type="number"
              min={1}
              max={10}
              value={config.adanos_max_symbols || 10}
              className={inputClass}
              onChange={(event) =>
                onChange({
                  adanos_max_symbols: Math.max(
                    1,
                    Math.min(10, parseInt(event.target.value) || 10)
                  ),
                })
              }
            />
          </label>
        </fieldset>
      )}
    </section>
  )
}
