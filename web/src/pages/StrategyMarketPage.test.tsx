import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  isSupportedVergexEmbedOrigin,
  StrategyMarketPage,
  VERGEX_EXPLORE_URL,
} from './StrategyMarketPage'

vi.mock('../contexts/LanguageContext', () => ({
  useLanguage: () => ({ language: 'en' }),
}))

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('StrategyMarketPage Vergex embed & fallback (#1546)', () => {
  it('detects supported Vergex frame-ancestors origins accurately', () => {
    expect(isSupportedVergexEmbedOrigin('https://nofxos.ai')).toBe(true)
    expect(isSupportedVergexEmbedOrigin('https://www.nofxos.ai')).toBe(true)
    expect(isSupportedVergexEmbedOrigin('http://localhost:3000')).toBe(true)
    expect(isSupportedVergexEmbedOrigin('http://127.0.0.1:3000')).toBe(true)
    expect(isSupportedVergexEmbedOrigin('https://nofx.humanlan.co.za')).toBe(
      false
    )
    expect(isSupportedVergexEmbedOrigin('')).toBe(false)
  })

  it('always provides a visible Open Vergex in a new tab fallback link on official origins', () => {
    render(<StrategyMarketPage originOverride="http://localhost:3000" />)
    const link = screen.getByRole('link', {
      name: /open vergex in a new tab/i,
    })
    expect(link).toHaveAttribute('href', VERGEX_EXPLORE_URL)
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')

    const iframe = screen.getByTitle('STRATEGY MARKET')
    expect(iframe).toHaveAttribute('src', VERGEX_EXPLORE_URL)
    expect(screen.queryByText(/frame-ancestors/i)).toBeNull()
  })

  it('shows custom-origin frame-ancestors guidance when self-hosted on an unrecognized domain', () => {
    render(<StrategyMarketPage originOverride="https://nofx.humanlan.co.za" />)
    expect(screen.getByText(/frame-ancestors/i)).toBeInTheDocument()
    expect(
      screen.getByText(/https:\/\/nofx\.humanlan\.co\.za/i)
    ).toBeInTheDocument()
    const link = screen.getByRole('link', {
      name: /open vergex in a new tab/i,
    })
    expect(link).toHaveAttribute('href', VERGEX_EXPLORE_URL)
  })
})
