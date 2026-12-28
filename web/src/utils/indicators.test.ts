import { describe, expect, it } from 'vitest'
import { calculateRSI, type Kline } from './indicators'

function makeKline(close: number, index: number): Kline {
  return {
    time: 1700000000000 + index * 60000,
    open: close,
    high: close,
    low: close,
    close,
  }
}

function buildSeries(closes: number[]): Kline[] {
  return closes.map((close, i) => makeKline(close, i))
}

describe('calculateRSI', () => {
  it('returns an empty series when there is not enough data', () => {
    expect(calculateRSI(buildSeries([100, 101, 102]), 14)).toEqual([])
  })

  it('never emits NaN on a flat (no-movement) series', () => {
    const flat = buildSeries(Array.from({ length: 20 }, () => 100))
    const rsi = calculateRSI(flat, 14)

    expect(rsi.length).toBeGreaterThan(0)
    for (const point of rsi) {
      expect(Number.isFinite(point.value)).toBe(true)
      expect(point.value).toBeGreaterThanOrEqual(0)
      expect(point.value).toBeLessThanOrEqual(100)
    }
  })

  it('returns 100 for a strictly up series', () => {
    const up = buildSeries(Array.from({ length: 20 }, (_, i) => 100 + i))
    const rsi = calculateRSI(up, 14)

    expect(rsi.length).toBeGreaterThan(0)
    for (const point of rsi) {
      expect(point.value).toBe(100)
    }
  })

  it('returns 0 for a strictly down series', () => {
    const down = buildSeries(Array.from({ length: 20 }, (_, i) => 110 - i))
    const rsi = calculateRSI(down, 14)

    expect(rsi.length).toBeGreaterThan(0)
    for (const point of rsi) {
      expect(point.value).toBe(0)
    }
  })

  it('keeps every RSI value within the 0..100 range on mixed data', () => {
    const mixed = buildSeries([
      100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 111, 110, 112, 114, 113,
      115, 114, 116, 118, 117,
    ])
    const rsi = calculateRSI(mixed, 14)

    expect(rsi.length).toBeGreaterThan(0)
    for (const point of rsi) {
      expect(Number.isFinite(point.value)).toBe(true)
      expect(point.value).toBeGreaterThanOrEqual(0)
      expect(point.value).toBeLessThanOrEqual(100)
    }
  })
})
