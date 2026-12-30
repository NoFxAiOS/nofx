import { describe, expect, it } from 'vitest'
import { parseScanMinutes } from './scanInterval'

describe('terminal scan interval fallback', () => {
  it.each([
    ['1h0m0s', 60],
    ['1h30m0s', 90],
    ['2h5m0s', 125],
    ['24h0m0s', 1440],
    ['15m0s', 15],
    ['5m', 5],
    ['1h', 60],
    ['1H 30M', 90],
    [' 90 ', 90],
  ] as const)('reads %s as %i minutes', (input, expected) => {
    expect(parseScanMinutes(input)).toBe(expected)
  })

  it.each([undefined, '', 'bad', '0m0s', '-5m', '5ms'])(
    'defaults to 15 minutes for %s',
    (input) => {
      expect(parseScanMinutes(input)).toBe(15)
    }
  )
})
