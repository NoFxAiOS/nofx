/**
 * Number formatting utilities
 *
 * formatPrice: adapts display precision to the magnitude of the value,
 * avoiding very small numbers being shown as 0.0000
 */

/**
 * Clamp a requested decimal count into the range `toFixed` accepts
 * (0..100). Non-finite requests fall back to the caller's default so a
 * bad prop cannot throw a RangeError during render.
 */
function clampDecimals(decimals: number, fallback: number): number {
  if (!Number.isFinite(decimals)) {
    return fallback
  }
  return Math.min(100, Math.max(0, Math.trunc(decimals)))
}

/**
 * Expand exponential notation ("1e+21", "1.5e+21") into a plain decimal
 * string. `toFixed` switches to exponential form at 1e21, which would
 * otherwise leak into price/quantity cells for very large magnitudes.
 */
function expandExponential(value: string): string {
  const match = value.match(/^(-?)(\d+)(?:\.(\d+))?[eE]([+-]?\d+)$/)
  if (!match) {
    return value
  }
  const [, sign, intPart, fracPart = '', expPart] = match
  const digits = intPart + fracPart
  const point = intPart.length + parseInt(expPart, 10)
  let expanded: string
  if (point <= 0) {
    expanded = '0.' + '0'.repeat(-point) + digits
  } else if (point >= digits.length) {
    expanded = digits + '0'.repeat(point - digits.length)
  } else {
    expanded = digits.slice(0, point) + '.' + digits.slice(point)
  }
  return sign + expanded
}

/**
 * Format a price, adapting precision to the magnitude of the value.
 * For very small numbers (e.g. meme coin price 0.000000166), it keeps
 * enough significant digits.
 *
 * @param price the price value
 * @param minDecimals minimum number of decimal places (default 2)
 * @returns the formatted string
 */
export function formatPrice(
  price: number | undefined | null,
  minDecimals = 2
): string {
  if (price === undefined || price === null || !Number.isFinite(price)) {
    return '0'
  }

  if (price === 0) {
    return '0'
  }

  const clampedMinDecimals = clampDecimals(minDecimals, 2)
  const absPrice = Math.abs(price)

  // Determine display precision based on price magnitude
  let decimals: number
  if (absPrice < 0.000001) {
    // Extremely small price (e.g. meme coins like CHEEMS, SHIB)
    decimals = 15
  } else if (absPrice < 0.0001) {
    // Very small price (e.g. PEPE, FLOKI, BONK)
    decimals = 12
  } else if (absPrice < 0.01) {
    // Small price
    decimals = 10
  } else if (absPrice < 1) {
    // Medium price
    decimals = 8
  } else if (absPrice < 1000) {
    // Normal price
    decimals = 4
  } else {
    // Large price (e.g. BTC)
    decimals = 2
  }

  // Ensure at least minDecimals decimal places
  decimals = Math.max(decimals, clampedMinDecimals)

  // Format and strip extra trailing zeros
  let formatted = expandExponential(price.toFixed(decimals))

  // Strip trailing zeros (keep at least minDecimals decimal places)
  if (formatted.includes('.')) {
    // First remove all trailing zeros
    formatted = formatted.replace(/\.?0+$/, '')
    // Pad with zeros if there are fewer than minDecimals decimals
    const dotIndex = formatted.indexOf('.')
    if (dotIndex === -1) {
      if (clampedMinDecimals > 0) {
        formatted += '.' + '0'.repeat(clampedMinDecimals)
      }
    } else {
      const currentDecimals = formatted.length - dotIndex - 1
      if (currentDecimals < clampedMinDecimals) {
        formatted += '0'.repeat(clampedMinDecimals - currentDecimals)
      }
    }
  } else if (clampedMinDecimals > 0) {
    // Whole-number string from an expanded exponential (e.g. 1e21):
    // keep the minimum-decimals contract.
    formatted += '.' + '0'.repeat(clampedMinDecimals)
  }

  return formatted
}

/**
 * Format a quantity, adapting precision to the magnitude of the value.
 *
 * @param quantity the quantity
 * @param minDecimals minimum number of decimal places (default 2)
 * @returns the formatted string
 */
export function formatQuantity(
  quantity: number | undefined | null,
  minDecimals = 2
): string {
  if (quantity === undefined || quantity === null || !Number.isFinite(quantity)) {
    return '0'
  }

  if (quantity === 0) {
    return '0'
  }

  const clampedMinDecimals = clampDecimals(minDecimals, 2)
  const absQty = Math.abs(quantity)

  let decimals: number
  if (absQty >= 1000000) {
    decimals = 0
  } else if (absQty >= 1000) {
    decimals = 2
  } else if (absQty >= 1) {
    decimals = 4
  } else {
    decimals = 8
  }

  decimals = Math.max(decimals, clampedMinDecimals)

  let formatted = expandExponential(quantity.toFixed(decimals))
  if (formatted.includes('.')) {
    formatted = formatted.replace(/\.?0+$/, '')
    const dotIndex = formatted.indexOf('.')
    if (dotIndex === -1) {
      if (clampedMinDecimals > 0) {
        formatted += '.' + '0'.repeat(clampedMinDecimals)
      }
    } else {
      const currentDecimals = formatted.length - dotIndex - 1
      if (currentDecimals < clampedMinDecimals) {
        formatted += '0'.repeat(clampedMinDecimals - currentDecimals)
      }
    }
  } else if (clampedMinDecimals > 0) {
    formatted += '.' + '0'.repeat(clampedMinDecimals)
  }

  return formatted
}

/**
 * Format a percentage
 *
 * @param value the percentage value
 * @param decimals number of decimal places (default 2)
 * @returns the formatted string
 */
export function formatPercent(
  value: number | undefined | null,
  decimals = 2
): string {
  const clampedDecimals = clampDecimals(decimals, 2)
  if (value === undefined || value === null || !Number.isFinite(value)) {
    return (0).toFixed(clampedDecimals)
  }
  const expanded = expandExponential(value.toFixed(clampedDecimals))
  if (clampedDecimals === 0) {
    return expanded
  }
  const dotIndex = expanded.indexOf('.')
  if (dotIndex === -1) {
    return expanded + '.' + '0'.repeat(clampedDecimals)
  }
  const currentDecimals = expanded.length - dotIndex - 1
  if (currentDecimals < clampedDecimals) {
    return expanded + '0'.repeat(clampedDecimals - currentDecimals)
  }
  return expanded
}

export default { formatPrice, formatQuantity, formatPercent }
