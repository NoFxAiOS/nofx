import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  StrategyMarketPage,
  VERGEX_EMBED_URL,
  isVergexEmbedAllowed,
} from './StrategyMarketPage'

vi.mock('../contexts/LanguageContext', () => ({
  useLanguage: () => ({ language: 'en' }),
}))

const originalLocation = window.location

function setOrigin(origin: string) {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: { origin },
  })
}

afterEach(() => {
  cleanup()
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: originalLocation,
  })
})

describe('StrategyMarketPage Vergex embed', () => {
  it('accepts only the origins listed in Vergex frame-ancestors', () => {
    expect(isVergexEmbedAllowed('https://nofx.humanlan.co.za')).toBe(false)
    expect(isVergexEmbedAllowed('https://nofxos.ai')).toBe(true)
    expect(isVergexEmbedAllowed('https://www.nofxos.ai')).toBe(true)
    expect(isVergexEmbedAllowed('http://localhost:3000')).toBe(true)
    expect(isVergexEmbedAllowed('http://127.0.0.1:3000')).toBe(true)
  })

  it('replaces the blocked iframe with an explanation and a new-tab link', () => {
    setOrigin('https://nofx.humanlan.co.za')
    const { container } = render(<StrategyMarketPage />)

    expect(container.querySelector('iframe')).toBeNull()
    expect(
      screen.getByRole('heading', { name: /cannot be embedded/i })
    ).toBeInTheDocument()
    const link = screen.getByRole('link', {
      name: /open vergex in a new tab/i,
    })
    expect(link).toHaveAttribute('href', VERGEX_EMBED_URL)
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  })

  it('keeps the iframe and still offers the new-tab link on an allowed origin', () => {
    setOrigin('https://nofxos.ai')
    const { container } = render(<StrategyMarketPage />)

    const iframe = container.querySelector('iframe')
    expect(iframe).not.toBeNull()
    expect(iframe).toHaveAttribute('src', VERGEX_EMBED_URL)
    expect(
      screen.getByRole('link', { name: /open vergex in a new tab/i })
    ).toHaveAttribute('href', VERGEX_EMBED_URL)
  })
})
