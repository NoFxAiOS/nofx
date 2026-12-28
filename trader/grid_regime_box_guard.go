package trader

import "math"

// isValidBoxPrice reports whether p is a finite, strictly positive price or
// box bound. NaN fails every comparison, and +Inf satisfies "price > Upper",
// so both are rejected explicitly to avoid false breakouts or recoveries.
func isValidBoxPrice(p float64) bool {
	return p > 0 && !math.IsNaN(p) && !math.IsInf(p, 0)
}

// validBoxTier reports whether a box tier has usable, well-ordered bounds.
// Uninitialized (zero), zero-width (upper == lower), inverted and non-finite
// bounds must never be used for breakout or recovery decisions, otherwise a
// positive price looks like a breakout or price 0 looks "inside" a zero-width box.
func validBoxTier(upper, lower float64) bool {
	return isValidBoxPrice(upper) && isValidBoxPrice(lower) && upper > lower
}
