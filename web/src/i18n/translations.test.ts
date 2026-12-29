import { describe, it, expect } from 'vitest'
import { t } from './translations'

/**
 * Regression tests for issue #1629: parameter values containing JavaScript
 * replacement patterns ($&, $$, $`, $') must be inserted literally, and
 * inserted text must never be re-scanned for further placeholders.
 *
 * Before the fix, t() replaced placeholders one at a time with
 * text.replace(`{param}`, String(value)), so:
 *   - 'Growth $&' became 'Growth {name} configuration details'
 *   - 'Cash $$' became 'Cash $ configuration details'
 *   - { count: '{total}', total: 4 } double-substituted
 */
describe('t() parameter substitution (issue #1629)', () => {
  describe('literal dollar sequences in parameter values', () => {
    it('preserves $& in a trader name', () => {
      expect(t('traderConfigView.configInfo', 'en', { name: 'Growth $&' })).toBe(
        'Growth $& configuration details'
      )
    })

    it('preserves $$ in a trader name', () => {
      expect(t('traderConfigView.configInfo', 'en', { name: 'Cash $$' })).toBe(
        'Cash $$ configuration details'
      )
    })

    it('preserves $` in a parameter value', () => {
      expect(t('traderConfigView.configInfo', 'en', { name: 'A $` B' })).toBe(
        'A $` B configuration details'
      )
    })

    it("preserves $' in a parameter value", () => {
      expect(t('traderConfigView.configInfo', 'en', { name: "A $' B" })).toBe(
        "A $' B configuration details"
      )
    })

    it('preserves a bare dollar sign', () => {
      expect(t('traderConfigView.configInfo', 'en', { name: 'USD $50' })).toBe(
        'USD $50 configuration details'
      )
    })
  })

  describe('no re-substitution of inserted text', () => {
    it('does not resolve a placeholder supplied as another parameter value', () => {
      expect(
        t('positionHistory.showingPositions', 'en', {
          count: '{total}',
          total: 4,
        })
      ).toBe('Showing {total} of 4 positions')
    })

    it('produces the same output regardless of parameter order', () => {
      const forward = t('positionHistory.showingPositions', 'en', {
        count: '{total}',
        total: 4,
      })
      const reverse = t('positionHistory.showingPositions', 'en', {
        total: 4,
        count: '{total}',
      })

      expect(forward).toBe(reverse)
      expect(forward).toBe('Showing {total} of 4 positions')
    })

    it('replaces each placeholder only once', () => {
      expect(
        t('positionHistory.showingPositions', 'en', {
          count: '{count}',
          total: 4,
        })
      ).toBe('Showing {count} of 4 positions')
    })
  })

  describe('existing behaviour is unchanged', () => {
    it('keeps numeric zero (hasOwnProperty, not truthiness)', () => {
      expect(t('lastCycles', 'en', { count: 0 })).toBe(
        'Last 0 trading cycles'
      )
    })

    it('leaves placeholders unchanged when params are missing', () => {
      expect(t('traderConfigView.configInfo', 'en', {})).toBe(
        '{name} configuration details'
      )
    })

    it('leaves placeholders unchanged when no params are passed', () => {
      expect(t('traderConfigView.configInfo', 'en')).toBe(
        '{name} configuration details'
      )
    })

    it('ignores parameters that are not present in the string', () => {
      expect(
        t('traderConfigView.configInfo', 'en', { name: 'X', unused: 1 })
      ).toBe('X configuration details')
    })

    it('handles multiple placeholders in one string', () => {
      expect(
        t('positionHistory.showingPositions', 'en', { count: 3, total: 10 })
      ).toBe('Showing 3 of 10 positions')
    })
  })

  describe('other languages', () => {
    it('preserves $& in Chinese', () => {
      expect(
        t('traderConfigView.configInfo', 'zh', { name: 'Growth $&' })
      ).toContain('Growth $&')
    })

    it('preserves $$ in Indonesian', () => {
      expect(t('traderConfigView.configInfo', 'id', { name: 'Cash $$' })).toContain(
        'Cash $$'
      )
    })
  })
})
