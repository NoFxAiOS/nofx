import { describe, expect, it } from 'vitest'
import { t } from './translations'

// Regression test for #1585: these keys were missing from the locale
// dictionaries, so t() returned the raw key text and users saw labels
// like "loggingIn" in the UI.
const KEYS = [
  'loggingIn',
  'loadingChartData',
  'leadPnL',
  'loadingError',
  'lighterApiKeyImported',
  'strategyMarket.title',
] as const

describe('i18n labels resolve instead of rendering raw keys', () => {
  it.each(KEYS)('resolves %s in en', (key) => {
    const value = t(key, 'en')
    expect(value).not.toBe(key)
    expect(value.length).toBeGreaterThan(0)
  })

  it.each(KEYS)('resolves %s in zh and id', (key) => {
    expect(t(key, 'zh')).not.toBe(key)
    expect(t(key, 'id')).not.toBe(key)
  })
})
