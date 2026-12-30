package kernel

import (
	"strings"
	"testing"

	"nofx/market"
	"nofx/store"
)

func TestMarketPromptDistinguishesMissingIndicators(t *testing.T) {
	cfg := store.GetDefaultStrategyConfig("en")
	cfg.Indicators.EnableEMA = true
	cfg.Indicators.EnableMACD = true
	cfg.Indicators.EnableRSI = true
	engine := NewStrategyEngine(&cfg)

	missing := engine.formatMarketData(&market.Data{Symbol: "NEWUSDT", CurrentPrice: 1})
	for _, want := range []string{
		"current_ema20 = unavailable",
		"current_macd = unavailable",
		"current_rsi7 = unavailable",
	} {
		if !strings.Contains(missing, want) {
			t.Fatalf("missing indicator must be labelled unavailable, want %q in:\n%s", want, missing)
		}
	}
	if strings.Contains(missing, "current_rsi7 = 0.000") {
		t.Fatalf("missing RSI must not be presented as zero:\n%s", missing)
	}

	zeroRSI := 0.0
	measured := engine.formatMarketData(&market.Data{Symbol: "BTCUSDT", CurrentPrice: 1, CurrentRSI7: &zeroRSI})
	if !strings.Contains(measured, "current_rsi7 = 0.000") || strings.Contains(measured, "current_rsi7 = unavailable") {
		t.Fatalf("measured RSI of 0 must stay distinguishable from unavailable:\n%s", measured)
	}
}
