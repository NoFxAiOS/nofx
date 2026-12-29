import { afterEach, expect, it, vi } from 'vitest'
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import type { ReactNode } from 'react'
import { StrategyStudioPage } from './StrategyStudioPage'

const api = vi.hoisted(() => ({
  getStrategies: vi.fn(),
  getSymbols: vi.fn().mockResolvedValue({ symbols: [] }),
  getVergexDirectionChangeLeaderboard: vi.fn().mockResolvedValue({ items: [] }),
}))
vi.mock('../lib/api', () => ({ api }))
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({ token: 'fixture' }),
}))
vi.mock('../contexts/LanguageContext', () => ({
  useLanguage: () => ({ language: 'en' }),
}))
vi.mock('../components/common/DeepVoidBackground', () => ({
  DeepVoidBackground: ({ children }: { children: ReactNode }) => (
    <div>{children}</div>
  ),
}))
vi.mock('../lib/notify', () => ({
  notify: { success: vi.fn(), error: vi.fn() },
  confirmToast: vi.fn(),
}))
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

it('preserves explicit optional sentiment settings when loading and saving native strategies', async () => {
  api.getStrategies.mockResolvedValue([
    {
      id: 'fixture',
      name: 'Fixture strategy',
      is_active: true,
      config: {
        strategy_type: 'ai_trading',
        ai_config: {
          coin_source: { source_type: 'static', static_coins: ['xyz:AAPL'] },
          indicators: {
            klines: { primary_timeframe: '15m', primary_count: 30 },
            enable_adanos_sentiment: true,
            adanos_api_key: 'fixture-key',
            adanos_source: 'news_stocks',
            adanos_days: 3,
            adanos_max_symbols: 2,
          },
          risk_control: {},
        },
      },
    },
  ])
  const fetcher = vi.fn().mockResolvedValue({ ok: true })
  vi.stubGlobal('fetch', fetcher)
  render(
    <MemoryRouter>
      <StrategyStudioPage />
    </MemoryRouter>
  )
  fireEvent.change(await screen.findByDisplayValue('Fixture strategy'), {
    target: { value: 'Updated fixture' },
  })
  expect(screen.queryByLabelText('Adanos API Key')).toBeNull()
  expect(screen.getByRole('combobox', { name: 'Source' })).toHaveValue(
    'news_stocks'
  )
  fireEvent.change(screen.getByRole('spinbutton', { name: 'Max Symbols' }), {
    target: { value: '3' },
  })
  fireEvent.click(
    screen.getByRole('button', { name: 'Save sentiment settings' })
  )
  await waitFor(() => expect(fetcher).toHaveBeenCalledOnce())
  const body = JSON.parse(fetcher.mock.calls[0][1].body)
  expect(Object.keys(body.config)).toEqual(['ai_config'])
  expect(Object.keys(body.config.ai_config)).toEqual(['indicators'])
  expect(body.config.ai_config.indicators).toMatchObject({
    enable_adanos_sentiment: true,
    adanos_source: 'news_stocks',
    adanos_days: 3,
    adanos_max_symbols: 3,
  })
  expect(body.config.ai_config.indicators).not.toHaveProperty('adanos_api_key')
})
