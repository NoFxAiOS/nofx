import { describe, expect, it } from 'vitest'
import {
  buildDashboardPath,
  getCurrentPageForPath,
  LEGACY_HASH_ROUTES,
  PAGE_PATHS,
  ROUTES,
} from './paths'

describe('router paths helpers', () => {
  it('maps pathname to current navigation page', () => {
    expect(getCurrentPageForPath(ROUTES.home)).toBeUndefined()
    expect(ROUTES.planning).toBe('/frontier')
    expect(getCurrentPageForPath('/frontier')).toBe('planning')
    expect(getCurrentPageForPath('/planning')).toBe('planning')
    expect(getCurrentPageForPath(ROUTES.welcome)).toBe('traders')
    expect(getCurrentPageForPath(ROUTES.dashboard)).toBe('trader')
    expect(getCurrentPageForPath(ROUTES.strategyMarket)).toBe('strategy-market')
  })

  it('builds dashboard path with optional trader query', () => {
    expect(buildDashboardPath()).toBe(ROUTES.dashboard)
    expect(buildDashboardPath('alpha-1234')).toBe(
      '/dashboard?trader=alpha-1234'
    )
    expect(buildDashboardPath('alpha beta')).toBe(
      '/dashboard?trader=alpha%20beta'
    )
  })

  it('keeps legacy hash redirects aligned with current routes', () => {
    expect(LEGACY_HASH_ROUTES.trader).toBe(ROUTES.dashboard)
    expect(LEGACY_HASH_ROUTES.details).toBe(ROUTES.dashboard)
    expect(LEGACY_HASH_ROUTES.strategy).toBe(ROUTES.strategy)
  })

  it('normalizes trailing-slash routes to their page', () => {
    // Every PAGE_PATHS route with a trailing slash should resolve to its page
    for (const [page, path] of Object.entries(PAGE_PATHS)) {
      expect(getCurrentPageForPath(`${path}/`)).toBe(page)
    }
    // Root "/" stays undefined (no page for home)
    expect(getCurrentPageForPath('/')).toBeUndefined()
    // Unknown paths stay undefined
    expect(getCurrentPageForPath('/unknown/')).toBeUndefined()
    expect(getCurrentPageForPath('/unknown')).toBeUndefined()
  })
})
