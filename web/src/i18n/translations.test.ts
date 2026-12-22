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

  it('does not re-expand inserted parameter values containing placeholder syntax', () => {
    const res = t('positionHistory.showingPositions', 'en', { count: '{total}', total: 4 })
    expect(res).not.toContain('4')
  })

  it('preserves literal dollar signs with special regex characters in parameter names', () => {
    const res = t('traderConfigView.configInfo', 'en', { name: 'Test $name$' })
    expect(res).toBe('Test $name$ configuration details')
  })
})