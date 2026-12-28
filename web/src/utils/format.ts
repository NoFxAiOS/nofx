/**
 * Number formatting utilities
 *
 * formatPrice: adapts display precision to the magnitude of the value,
 * avoiding very small numbers being shown as 0.0000
 */

/**
 * Clamp a decimals value into the range accepted by `toFixed` ([0, 100]).
 * Non-finite or non-integer inputs are coerced to a safe integer first.
 */
function clampDecimals(decimals: number): number {
  if (!Number.isFinite(decimals)) return 0
  const d = Math.trunc(decimals)
  if (d < 0) return 0
  if (d > 100) return 100
  return d
}

/**
 * If `toFixed` produced exponential notation (e.g. "1e+21" for values
 * >= 1e21), expand it back to a plain decimal string so the fixed-decimal
 * display contract is preserved.
 *
 * @param s the string from toFixed (may be in exponential form)
 * @param targetDecimals the number of decimal places that were requested
 */
function expandExponential(s: string, targetDecimals: number): string {
  const eIdx = s.search(/e/i)
  if (eIdx === -1) return s

  const mantissa = s.slice(0, eIdx)
  const exp = parseInt(s.slice(eIdx + 1), 10)
  const negative = mantissa.startsWith('-')
  const absMantissa = negative ? mantissa.slice(1) : mantissa
  const dotIdx = absMantissa.indexOf('.')

  // Extract the integer and fractional parts
  let intPart: string
  let fracPart: string
  if (dotIdx === -1) {
    intPart = absMantissa
    fracPart = ''
  } else {
    intPart = absMantissa.slice(0, dotIdx)
    fracPart = absMantissa.slice(dotIdx + 1)
  }

  const digits = intPart + fracPart

  // Effective position of the decimal point within `digits` after applying
  // the exponent. The original decimal sat after `intPart.length` digits;
  // shifting by `exp` moves it further right (or left if negative).
  const origDotPos = intPart.length
  const newDotPos = origDotPos + exp

  let result: string
  if (newDotPos <= 0) {
    result = '0.' + '0'.repeat(-newDotPos) + digits
  } else if (newDotPos >= digits.length) {
    result = digits + '0'.repeat(newDotPos - digits.length)
  } else {
    result = digits.slice(0, newDotPos) + '.' + digits.slice(newDotPos)
  }

  // Ensure the result has exactly targetDecimals decimal places
  const resultDotIdx = result.indexOf('.')
  if (resultDotIdx === -1) {
    if (targetDecimals > 0) {
      result += '.' + '0'.repeat(targetDecimals)
    }
  } else {
    const currentDecimals = result.length - resultDotIdx - 1
    if (currentDecimals < targetDecimals) {
      result += '0'.repeat(targetDecimals - currentDecimals)
    }
  }

  return (negative ? '-' : '') + result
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
  if (
    price === undefined ||
    price === null ||
    !Number.isFinite(price)
  ) {
    return '0'
  }

  if (price === 0) {
    return '0'
  }

  const safeMinDecimals = clampDecimals(minDecimals)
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
  decimals = Math.max(decimals, safeMinDecimals)

  // Format and strip extra trailing zeros
  let formatted = expandExponential(price.toFixed(decimals), decimals)

  // Strip trailing zeros (keep at least minDecimals decimal places)
  if (formatted.includes('.')) {
    // First remove all trailing zeros
    formatted = formatted.replace(/\.?0+$/, '')
    // Pad with zeros if there are fewer than minDecimals decimals
    const dotIndex = formatted.indexOf('.')
    if (dotIndex === -1) {
      if (safeMinDecimals > 0) {
        formatted += '.' + '0'.repeat(safeMinDecimals)
      }
    } else {
      const currentDecimals = formatted.length - dotIndex - 1
      if (currentDecimals < safeMinDecimals) {
        formatted += '0'.repeat(safeMinDecimals - currentDecimals)
      }
    }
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
  if (
    quantity === undefined ||
    quantity === null ||
    !Number.isFinite(quantity)
  ) {
    return '0'
  }

  if (quantity === 0) {
    return '0'
  }

  const safeMinDecimals = clampDecimals(minDecimals)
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

  decimals = Math.max(decimals, safeMinDecimals)

  let formatted = expandExponential(quantity.toFixed(decimals), decimals)
  if (formatted.includes('.')) {
    formatted = formatted.replace(/\.?0+$/, '')
    const dotIndex = formatted.indexOf('.')
    if (dotIndex === -1) {
      if (safeMinDecimals > 0) {
        formatted += '.' + '0'.repeat(safeMinDecimals)
      }
    } else {
      const currentDecimals = formatted.length - dotIndex - 1
      if (currentDecimals < safeMinDecimals) {
        formatted += '0'.repeat(safeMinDecimals - currentDecimals)
      }
    }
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
  const safeDecimals = clampDecimals(decimals)
  if (
    value === undefined ||
    value === null ||
    !Number.isFinite(value)
  ) {
    return (0).toFixed(safeDecimals)
  }
  return value.toFixed(safeDecimals)
}

export default { formatPrice, formatQuantity, formatPercent }
