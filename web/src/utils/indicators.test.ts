import { describe, expect, it } from 'vitest'
import {
  calculateEMA,
  calculateMACD,
  calculateRSI,
  type Kline,
} from './indicators'

const make = (closes: number[]): Kline[] =>
  closes.map((close, i) => ({
    time: i * 60_000,
    open: close,
    high: close,
    low: close,
    close,
  }))

describe('calculateEMA', () => {
  it('returns [] for empty data instead of throwing', () => {
    expect(calculateEMA([], 20)).toEqual([])
  })

  it('returns [] when data is shorter than the period', () => {
    expect(calculateEMA(make([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]), 20)).toEqual([])
  })

  it('returns [] for a non-positive period', () => {
    expect(calculateEMA(make([1, 2, 3]), 0)).toEqual([])
  })

  it('keeps existing values for sufficient data (regression)', () => {
    const out = calculateEMA(make([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30]), 20)
    expect(out).toHaveLength(11)
    expect(out[0].value).toBeCloseTo(10.5, 10)
    expect(out[out.length - 1].value).toBeCloseTo(20.5, 10)
  })
})

describe('calculateMACD', () => {
  it('returns [] for fewer candles than the slow period instead of throwing', () => {
    expect(calculateMACD(make([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]))).toEqual([])
  })
})

describe('calculateRSI', () => {
  it('returns [] for insufficient data', () => {
    expect(calculateRSI(make([1, 2, 3]), 14)).toEqual([])
  })

  it('returns neutral 50 for a flat series instead of NaN', () => {
    const out = calculateRSI(make(Array(20).fill(100)), 14)
    expect(out.length).toBeGreaterThan(0)
    for (const p of out) expect(p.value).toBe(50)
  })

  it('returns 100 for an all-gains series', () => {
    const closes = Array.from({ length: 20 }, (_, i) => 100 + i)
    const out = calculateRSI(make(closes), 14)
    expect(out.length).toBeGreaterThan(0)
    for (const p of out) expect(p.value).toBe(100)
  })

  it('keeps existing values for a normal series (regression)', () => {
    const out = calculateRSI(make([100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 110, 112, 111, 113, 115, 114, 116, 118, 117, 119]), 14)
    expect(out).toHaveLength(5)
    expect(out[0].value).toBeCloseTo(78.91373801916933, 10)
    expect(out[1].value).toBeCloseTo(80.76664425016813, 10)
    expect(out[2].value).toBeCloseTo(82.42938832091492, 10)
    expect(out[3].value).toBeCloseTo(78.7629288535307, 10)
    expect(out[4].value).toBeCloseTo(80.61962823931216, 10)
  })
})
