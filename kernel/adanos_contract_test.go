package kernel

import (
	"net/http"
	"net/http/httptest"
	"nofx/market"
	"nofx/provider/adanos"
	"nofx/store"
	"strings"
	"testing"
)

func TestAdanosContractRejectsWrongAssetClass(t *testing.T) {
	for _, tc := range []struct {
		source  string
		symbols []string
	}{
		{adanos.SourceXStocks, []string{"BTCUSDT", "ETH", "xyz:GOLD", "xyz:SKHX", "xyz:SMSN"}},
		{adanos.SourceRedditCrypto, []string{"xyz:AAPL", "AAPL", "GOLD"}},
	} {
		t.Run(tc.source, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; _, _ = w.Write([]byte(`[]`)) }))
			defer server.Close()
			t.Setenv("ADANOS_BASE_URL", server.URL)
			config := store.GetDefaultStrategyConfig("en")
			config.Indicators.EnableAdanosSentiment = true
			t.Setenv("ADANOS_API_KEY", "fixture")
			config.Indicators.AdanosSource = tc.source
			result := NewStrategyEngine(&config).FetchAdanosSentimentBatch(tc.symbols)
			if calls != 0 || len(result) != 0 {
				t.Fatalf("unsupported asset reached HTTP: calls=%d result=%v", calls, result)
			}
		})
	}
}

func TestAdanosContractPromptRespectsDisableAndSource(t *testing.T) {
	config := store.GetDefaultStrategyConfig("en")
	ctx := &Context{CandidateCoins: []CandidateCoin{{Symbol: "BTCUSDT"}}, MarketDataMap: map[string]*market.Data{"BTCUSDT": {Symbol: "BTCUSDT"}}, AdanosSentimentMap: map[string]*adanos.Sentiment{"BTC": {Symbol: "BTC", Source: adanos.SourceXStocks, BuzzScore: floatPtr(99)}, "BTCUSDT": {Symbol: "BTCUSDT", Source: adanos.SourceRedditCrypto, BuzzScore: floatPtr(88)}}}
	if prompt := NewStrategyEngine(&config).BuildUserPrompt(ctx); strings.Contains(prompt, "Adanos Market Sentiment") {
		t.Fatal("disabled feed leaked into prompt")
	}
	config.Indicators.EnableAdanosSentiment = true
	config.Indicators.AdanosSource = adanos.SourceXStocks
	if prompt := NewStrategyEngine(&config).BuildUserPrompt(ctx); strings.Contains(prompt, "Adanos Market Sentiment") {
		t.Fatal("crypto asset received stock or stale feed sentiment")
	}
}

func TestAdanosContractOptionalFailures(t *testing.T) {
	for _, tc := range []struct {
		name, key, body string
		status          int
		calls           int
	}{
		{"no key", "", "", 200, 0},
		{"rate limited", "fixture", "private fixture", 429, 1},
		{"bad json", "fixture", "{", 200, 1},
		{"empty", "fixture", `{"tokens":[]}`, 200, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			t.Setenv("ADANOS_API_KEY", tc.key)
			t.Setenv("ADANOS_BASE_URL", server.URL)
			config := store.GetDefaultStrategyConfig("en")
			config.Indicators.EnableAdanosSentiment = true
			result := NewStrategyEngine(&config).FetchAdanosSentimentBatch([]string{"BTCUSDT"})
			if len(result) != 0 || calls != tc.calls {
				t.Fatalf("optional failure returned data or requested without a key: result=%v calls=%d", result, calls)
			}
		})
	}
}
