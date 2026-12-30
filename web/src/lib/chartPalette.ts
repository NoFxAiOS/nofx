import type { Theme } from '../contexts/ThemeContext'

/**
 * Canvas-based chart libraries (lightweight-charts, TradingView) parse colours
 * in JavaScript and cannot read CSS custom properties, so they use this
 * resolved palette keyed by the active theme.
 */
export const chartPalette: Record<Theme, ChartPalette> = {
  light: {
    background: '#f6f8fc',
    text: '#192434',
    textMuted: '#637087',
    grid: 'rgba(25, 36, 52, 0.08)',
    border: 'rgba(25, 36, 52, 0.14)',
    accent: '#295be8',
    accentFill: 'rgba(41, 91, 232, 0.5)',
    up: '#2E8B57',
    down: '#D6433A',
    upFill: 'rgba(46, 139, 87, 0.5)',
    downFill: 'rgba(214, 67, 58, 0.5)',
    tooltip: 'rgba(255, 255, 255, 0.95)',
    overlay: 'rgba(241, 236, 226, 0.9)',
  },
  dark: {
    background: '#0b1322',
    text: '#e8eef9',
    textMuted: '#93a3bb',
    grid: 'rgba(148, 163, 196, 0.14)',
    border: 'rgba(148, 163, 196, 0.18)',
    accent: '#7aa2ff',
    accentFill: 'rgba(122, 162, 255, 0.5)',
    up: '#4dd49a',
    down: '#ff7b70',
    upFill: 'rgba(77, 212, 154, 0.5)',
    downFill: 'rgba(255, 123, 112, 0.5)',
    tooltip: 'rgba(16, 26, 44, 0.95)',
    overlay: 'rgba(11, 19, 34, 0.9)',
  },
}

export interface ChartPalette {
  background: string
  text: string
  textMuted: string
  grid: string
  border: string
  accent: string
  accentFill: string
  up: string
  down: string
  upFill: string
  downFill: string
  tooltip: string
  overlay: string
}

/** Resolve a `var(--token)` string to the active theme's concrete colour. */
export function resolveCssColor(value: string): string {
  if (typeof document === 'undefined' || !value.startsWith('var(')) return value
  const match = value.match(/^var\((--[\w-]+)\)$/)
  if (!match) return value
  const resolved = getComputedStyle(document.documentElement)
    .getPropertyValue(match[1])
    .trim()
  return resolved || value
}
