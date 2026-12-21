import { describe, it, expect } from 'vitest'
import { t } from './translations'

describe('i18n translation helper', () => {
  it('preserves literal dollar signs in parameters', () => {
    for (const name of ['Growth $&', 'Cash $$']) {
      const res = t('traderConfigView.configInfo', 'en', { name })
      expect(res).toBe(`${name} configuration details`)
    }
  })

  it('handles nested or recursive parameter substitutions safely without secondary expansion', () => {
    const res = t('positionHistory.showingPositions', 'en', { count: '{total}', total: 4 })
    expect(res).toContain('{total}')
  })

  it('preserves numeric zero and missing values correctly', () => {
    const res = t('traderConfigView.scanInterval', 'en', { minutes: 0 })
    expect(res).toContain('0')
  })
})