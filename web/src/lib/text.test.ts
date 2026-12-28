import { describe, it, expect } from 'vitest'
import { stripLeadingIcons } from './text'

describe('stripLeadingIcons', () => {
  it('returns empty string for null/undefined/empty input', () => {
    expect(stripLeadingIcons(null)).toBe('')
    expect(stripLeadingIcons(undefined)).toBe('')
    expect(stripLeadingIcons('')).toBe('')
  })

  it('strips leading emoji/symbols and preserves digits', () => {
    expect(stripLeadingIcons('0.5 BTC')).toBe('0.5 BTC')
    expect(stripLeadingIcons('A100')).toBe('A100')
    expect(stripLeadingIcons('BTC/USDT')).toBe('BTC/USDT')
  })

  it('strips leading emoji and separators', () => {
    expect(stripLeadingIcons('🚀 Rocket')).toBe('Rocket')
    expect(stripLeadingIcons('📈 Chart')).toBe('Chart')
    expect(stripLeadingIcons('⚡ Fast')).toBe('Fast')
    expect(stripLeadingIcons('🔥 Hot')).toBe('Hot')
  })

  it('strips leading whitespace and separators', () => {
    expect(stripLeadingIcons('  hello')).toBe('hello')
    expect(stripLeadingIcons('- hello')).toBe('hello')
    expect(stripLeadingIcons(': hello')).toBe('hello')
  })

  it('preserves ASCII letters and digits', () => {
    expect(stripLeadingIcons('abc123')).toBe('abc123')
    expect(stripLeadingIcons('123abc')).toBe('123abc')
    expect(stripLeadingIcons('Hello World')).toBe('Hello World')
  })

  it('handles mixed emoji and text correctly', () => {
    expect(stripLeadingIcons('🎯 Target Price')).toBe('Target Price')
    expect(stripLeadingIcons('💰 Wallet')).toBe('Wallet')
    expect(stripLeadingIcons('📊 Statistics')).toBe('Statistics')
  })

  it('does not strip emoji in the middle of text', () => {
    expect(stripLeadingIcons('Hello 🌍 World')).toBe('Hello 🌍 World')
  })
})
