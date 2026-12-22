package market

import (
	"math"
	"strings"
	"testing"
)

func TestCurrentIndicators_TooFewKlines(t *testing.T) {
	tests := []struct {
		klines          int
		ema, macd, rsi7 bool
	}{
		{klines: 7},
		{klines: 8, rsi7: true},
		{klines: 20, rsi7: true, ema: true},
		{klines: 25, rsi7: true, ema: true},
		{klines: 26, rsi7: true, ema: true, macd: true},
	}
	for _, tt := range tests {
		data, err := BuildDataFromKlines("BTCUSDT", generateTestKlines(tt.klines), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := data.CurrentRSI7 != nil; got != tt.rsi7 {
			t.Errorf("%d klines: RSI7 available = %v, want %v", tt.klines, got, tt.rsi7)
		}
		if got := data.CurrentEMA20 != nil; got != tt.ema {
			t.Errorf("%d klines: EMA20 available = %v, want %v", tt.klines, got, tt.ema)
		}
		if got := data.CurrentMACD != nil; got != tt.macd {
			t.Errorf("%d klines: MACD available = %v, want %v", tt.klines, got, tt.macd)
		}
		if formatted := Format(data); !tt.rsi7 && !strings.Contains(formatted, "current_rsi (7 period) = unavailable") {
			t.Errorf("%d klines: a missing RSI must be reported unavailable, got %q", tt.klines, formatted)
		}
	}
}

func TestCalculateRSI_FlatPriceIsNeutral(t *testing.T) {
	klines := make([]Kline, 30)
	for i := range klines {
		klines[i] = Kline{High: 100, Low: 100, Close: 100}
	}
	if rsi := Latest(calculateRSI(klines, 14)); rsi == nil || *rsi != 50 {
		t.Errorf("RSI of a flat price = %s, want 50", FormatIndicators("%.2f", rsi))
	}
}

// The expected values come from a separate implementation.
func TestCalculateTimeframeSeries_LatestValues(t *testing.T) {
	klines := generateTestKlines(200)
	for i := range klines {
		c := 100 + 10*math.Sin(float64(i)/7) + 3*math.Cos(float64(i)*2)
		klines[i].Close, klines[i].High, klines[i].Low = c, c+1+float64(i%3), c-2
	}
	data := calculateTimeframeSeries(klines, "5m", 30)
	for name, tt := range map[string]struct {
		values []float64
		want   float64
	}{
		"EMA20":       {data.EMA20Values, 103.84298505},
		"EMA50":       {data.EMA50Values, 102.37307453},
		"MACD":        {data.MACDValues, -0.04930925},
		"MACD signal": {data.MACDSignal, 1.44274116},
		"RSI7":        {data.RSI7Values, 32.45817324},
		"RSI14":       {data.RSI14Values, 41.96674319},
		"BOLL upper":  {data.BOLLUpper, 114.50798220},
		"BOLL middle": {data.BOLLMiddle, 106.40213172},
		"BOLL lower":  {data.BOLLLower, 98.29628124},
	} {
		if len(tt.values) != 30 {
			t.Errorf("%s has %d values, want 30", name, len(tt.values))
		} else if got := tt.values[29]; math.Abs(got-tt.want) > 1e-6 {
			t.Errorf("latest %s = %.8f, want %.8f", name, got, tt.want)
		}
	}
	if math.Abs(data.ATR14-5.65322874) > 1e-6 {
		t.Errorf("ATR14 = %.8f, want %.8f", data.ATR14, 5.65322874)
	}

	longer := calculateLongerTermData(klines)
	if got := *longer.EMA20; math.Abs(got-103.84298505) > 1e-6 {
		t.Errorf("longer-term EMA20 = %.8f, want %.8f", got, 103.84298505)
	}
	if got := *longer.EMA50; math.Abs(got-102.37307453) > 1e-6 {
		t.Errorf("longer-term EMA50 = %.8f, want %.8f", got, 102.37307453)
	}
}
