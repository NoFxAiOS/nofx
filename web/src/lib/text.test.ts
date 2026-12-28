import { describe, expect, it } from 'vitest'
import { stripLeadingIcons } from './text'

describe('stripLeadingIcons', () => {
  it('leaves plain English titles untouched', () => {
    expect(stripLeadingIcons('Trading risk')).toBe('Trading risk')
    expect(stripLeadingIcons('2026 outlook')).toBe('2026 outlook')
  })

  it('leaves CJK titles untouched', () => {
    expect(stripLeadingIcons('交易风险')).toBe('交易风险')
  })

  it('strips a plain emoji prefix', () => {
    expect(stripLeadingIcons('🚀 Launch')).toBe('Launch')
  })

  it('strips emoji with variation selector (VS16)', () => {
    // ⚠️ = U+26A0 + U+FE0F
    expect(stripLeadingIcons('⚠️ Warning')).toBe('Warning')
    // ❤️ = U+2764 + U+FE0F
    expect(stripLeadingIcons('❤️ Love')).toBe('Love')
  })

  it('strips ZWJ emoji sequences', () => {
    // 👨‍👩‍👧 = man + ZWJ + woman + ZWJ + girl
    expect(stripLeadingIcons('👨‍👩‍👧 Family')).toBe('Family')
    // 🏳️‍🌈 = white flag + VS16 + ZWJ + rainbow
    expect(stripLeadingIcons('🏳️‍🌈 Pride')).toBe('Pride')
  })

  it('strips keycap sequences', () => {
    // 1️⃣ = digit 1 + VS16 + U+20E3
    expect(stripLeadingIcons('1️⃣ First')).toBe('First')
    // #️⃣ = # + VS16 + U+20E3
    expect(stripLeadingIcons('#️⃣ Hash')).toBe('Hash')
  })

  it('strips text-presented symbols like ©️', () => {
    // ©️ = U+00A9 + U+FE0F
    expect(stripLeadingIcons('©️ Copyright')).toBe('Copyright')
  })

  it('handles null/undefined/empty input', () => {
    expect(stripLeadingIcons(null)).toBe('')
    expect(stripLeadingIcons(undefined)).toBe('')
    expect(stripLeadingIcons('')).toBe('')
  })

  it('strips multiple leading emoji', () => {
    expect(stripLeadingIcons('🚀⚠️ Alert')).toBe('Alert')
  })

  it('strips emoji followed by various separators', () => {
    expect(stripLeadingIcons('🚀: Launch')).toBe('Launch')
    expect(stripLeadingIcons('🚀 - Launch')).toBe('Launch')
  })
})
