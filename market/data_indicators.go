package market

import (
	"fmt"

	talib "ta-lib.github.io/go"
)

// A Core is safe to share between goroutines once configured.
var talibCore = talib.NewCore()

// Each series below ends at the last kline and is empty when there are too few klines:
// a TA-Lib call that fails returns an empty range.

func closePrices(klines []Kline) []float64 {
	closes := make([]float64, len(klines))
	for i, k := range klines {
		closes[i] = k.Close
	}
	return closes
}

func emaSeries(values []float64, period int) []float64 {
	out := make([]float64, len(values))
	r, _ := talibCore.EMA(0, len(values)-1, values, period, out)
	return out[:r.NBElement]
}

// calculateEMA calculates the EMA series
func calculateEMA(klines []Kline, period int) []float64 {
	return emaSeries(closePrices(klines), period)
}

// calculateMACD calculates the MACD line, EMA12 - EMA26, available from 26 klines
func calculateMACD(klines []Kline) []float64 {
	slow := calculateEMA(klines, 26)
	fast := lastN(calculateEMA(klines, 12), len(slow))
	macd := make([]float64, len(slow))
	for i := range macd {
		macd[i] = fast[i] - slow[i]
	}
	return macd
}

// calculateMACDSignal calculates the signal line, the EMA9 of the MACD line
func calculateMACDSignal(macd []float64) []float64 {
	return emaSeries(macd, 9)
}

// calculateRSI calculates the RSI series
func calculateRSI(klines []Kline, period int) []float64 {
	out := make([]float64, len(klines))
	r, _ := talibCore.RSI(0, len(klines)-1, closePrices(klines), period, out)
	return out[:r.NBElement]
}

// calculateATR calculates the latest ATR, 0 when there are too few klines
func calculateATR(klines []Kline, period int) float64 {
	highs := make([]float64, len(klines))
	lows := make([]float64, len(klines))
	for i, k := range klines {
		highs[i], lows[i] = k.High, k.Low
	}
	out := make([]float64, len(klines))
	r, _ := talibCore.ATR(0, len(klines)-1, highs, lows, closePrices(klines), period, out)
	if r.NBElement == 0 {
		return 0
	}
	return out[r.NBElement-1]
}

// calculateBOLL calculates the Bollinger Bands series (upper, middle, lower)
// period: typically 20, multiplier: typically 2
func calculateBOLL(klines []Kline, period int, multiplier float64) (upper, middle, lower []float64) {
	upper = make([]float64, len(klines))
	middle = make([]float64, len(klines))
	lower = make([]float64, len(klines))
	r, _ := talibCore.BBANDS(0, len(klines)-1, closePrices(klines), period, multiplier, multiplier, talib.MATypeSMA, upper, middle, lower)
	return upper[:r.NBElement], middle[:r.NBElement], lower[:r.NBElement]
}

// lastN returns the latest n values, or all of them when there are fewer
func lastN(values []float64, n int) []float64 {
	return values[max(0, len(values)-n):]
}

// Latest returns the last value, or nil when there is none
func Latest(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	return &values[len(values)-1]
}

// FormatIndicators formats values, or reports them unavailable when one is missing
func FormatIndicators(format string, values ...*float64) string {
	args := make([]any, len(values))
	for i, v := range values {
		if v == nil {
			return "unavailable"
		}
		args[i] = *v
	}
	return fmt.Sprintf(format, args...)
}

// calculateDonchian calculates Donchian channel (highest high, lowest low) for given period
func calculateDonchian(klines []Kline, period int) (upper, lower float64) {
	if len(klines) == 0 || period <= 0 {
		return 0, 0
	}

	// Use all available klines if period > len(klines)
	start := len(klines) - period
	if start < 0 {
		start = 0
	}

	upper = klines[start].High
	lower = klines[start].Low

	for i := start + 1; i < len(klines); i++ {
		if klines[i].High > upper {
			upper = klines[i].High
		}
		if klines[i].Low < lower {
			lower = klines[i].Low
		}
	}

	return upper, lower
}

// Box period constants (in 1h candles)
const (
	ShortBoxPeriod = 72  // 3 days of 1h candles
	MidBoxPeriod   = 240 // 10 days of 1h candles
	LongBoxPeriod  = 500 // ~21 days of 1h candles
)

// calculateBoxData calculates multi-period box data from klines
func calculateBoxData(klines []Kline, currentPrice float64) *BoxData {
	box := &BoxData{
		CurrentPrice: currentPrice,
	}

	if len(klines) == 0 {
		return box
	}

	box.ShortUpper, box.ShortLower = calculateDonchian(klines, ShortBoxPeriod)
	box.MidUpper, box.MidLower = calculateDonchian(klines, MidBoxPeriod)
	box.LongUpper, box.LongLower = calculateDonchian(klines, LongBoxPeriod)

	return box
}

// ========== Exported indicator calculation functions (for testing) ==========

// ExportCalculateDonchian exports calculateDonchian for testing
func ExportCalculateDonchian(klines []Kline, period int) (float64, float64) {
	return calculateDonchian(klines, period)
}

// ExportCalculateBoxData exports calculateBoxData for testing
func ExportCalculateBoxData(klines []Kline, currentPrice float64) *BoxData {
	return calculateBoxData(klines, currentPrice)
}
