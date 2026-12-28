package kernel

import (
	"strings"
	"testing"

	"nofx/market"
	"nofx/store"
)

func TestGridPromptIndicators(t *testing.T) {
	full := &market.TimeframeSeriesData{
		EMA20Values: []float64{1, 102}, EMA50Values: []float64{1, 100},
		MACDValues: []float64{1, 3}, MACDSignal: []float64{1, 2.5},
		RSI14Values: []float64{1, 60}, ATR14: 2,
		BOLLUpper: []float64{1, 110}, BOLLMiddle: []float64{1, 100}, BOLLLower: []float64{1, 90},
	}
	tests := []struct {
		name   string
		series *market.TimeframeSeriesData
		want   []string
	}{
		{"enough klines", full, []string{
			"EMA20: $102.00, EMA50: $100.00, Distance: 2.00%",
			"MACD: 3.0000, Signal: 2.5000, Histogram: 0.5000",
			"RSI14: 60.0", "Upper $110.00, Middle $100.00, Lower $90.00", "Bollinger Width: 20.00%", "ATR14: $2.00 (2.00%)",
		}},
		{"too few klines", &market.TimeframeSeriesData{}, []string{
			"EMA20: unavailable, EMA50: unavailable, Distance: unavailable",
			"MACD: unavailable, Signal: unavailable, Histogram: unavailable",
			"RSI14: unavailable", "Bollinger Width: unavailable", "ATR14: unavailable",
		}},
	}
	for _, tt := range tests {
		data := &market.Data{CurrentPrice: 100, TimeframeData: map[string]*market.TimeframeSeriesData{"5m": tt.series}}
		ctx := BuildGridContextFromMarketData(data, &store.GridStrategyConfig{Symbol: "BTCUSDT"})
		for _, lang := range []string{"en", "zh"} {
			prompt := BuildGridUserPrompt(ctx, lang)
			for _, want := range tt.want {
				if !strings.Contains(prompt, want) {
					t.Errorf("%s, %s: prompt is missing %q", tt.name, lang, want)
				}
			}
		}
	}
}
