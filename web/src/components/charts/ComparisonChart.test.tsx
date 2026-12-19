import { render, screen, waitFor } from '@testing-library/react'
import { SWRConfig } from 'swr'
import { describe, expect, it, vi } from 'vitest'
import type { CompetitionTraderData } from '../../types'
import { ComparisonChart } from './ComparisonChart'

const getEquityHistoryBatch = vi.fn()

vi.mock('../../lib/api', () => ({
  api: {
    getEquityHistoryBatch: (...args: unknown[]) =>
      getEquityHistoryBatch(...args),
  },
}))

vi.mock('../../contexts/LanguageContext', () => ({
  useLanguage: () => ({ language: 'en' }),
}))

// The chart drawing surface is not under test; render children only.
vi.mock('recharts', () => {
  const Stub = ({ children }: { children?: React.ReactNode }) => (
    <div>{children}</div>
  )
  return {
    Line: Stub,
    XAxis: Stub,
    YAxis: Stub,
    CartesianGrid: Stub,
    Tooltip: Stub,
    ResponsiveContainer: Stub,
    ReferenceLine: Stub,
    Legend: Stub,
    Area: Stub,
    ComposedChart: Stub,
  }
})

function trader(id: string, name: string): CompetitionTraderData {
  return {
    trader_id: id,
    trader_name: name,
    ai_model: 'test-model',
    exchange: 'test-exchange',
    total_equity: 100,
    total_pnl: 0,
    total_pnl_pct: 0,
    position_count: 0,
    margin_used_pct: 0,
    is_running: true,
  }
}

const alpha = trader('alpha', 'Alpha')
const beta = trader('beta', 'Beta')

describe('ComparisonChart equity history cache', () => {
  it('keeps cached histories with the correct trader after ranks reorder', async () => {
    const timestamp = '2026-12-19T12:00:00.000Z'
    getEquityHistoryBatch.mockResolvedValue({
      histories: {
        alpha: [{ timestamp, total_equity: 112, total_pnl_pct: 12 }],
        beta: [{ timestamp, total_equity: 95, total_pnl_pct: -5 }],
      },
    })

    // Fresh SWR cache per test so no state leaks between runs.
    const wrapper = ({ children }: { children: React.ReactNode }) => (
      <SWRConfig value={{ provider: () => new Map() }}>{children}</SWRConfig>
    )

    const { rerender } = render(
      <ComparisonChart traders={[alpha, beta]} />,
      { wrapper }
    )

    // Alpha leads at +12%, Beta trails at -5%.
    await waitFor(() => {
      expect(screen.getAllByText('+12.00%')[0]).toBeInTheDocument()
    })
    expect(screen.getAllByText('-5.00%')[0]).toBeInTheDocument()
    expect(getEquityHistoryBatch).toHaveBeenCalledTimes(1)

    // Leaderboard refresh swaps ranks before the 30s history refresh.
    // Same trader IDs and period, so the sorted SWR key hits the cache
    // and no second request is made.
    rerender(<ComparisonChart traders={[beta, alpha]} />)

    // Returns must stay attached to their trader IDs: Alpha is still
    // the leader at +12% and Beta still shows -5%.
    await waitFor(() => {
      expect(screen.getAllByText('+12.00%')[0]).toBeInTheDocument()
    })
    expect(screen.getAllByText('-5.00%')[0]).toBeInTheDocument()
    const chipText = (name: string) =>
      screen
        .getAllByText(name)
        .map((el) => el.closest('div')?.textContent ?? '')
        .find((text) => text.includes('%'))
    expect(chipText('Alpha')).toContain('+12.00%')
    expect(chipText('Beta')).toContain('-5.00%')
    expect(getEquityHistoryBatch).toHaveBeenCalledTimes(1)
  })
})
