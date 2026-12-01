package adanos

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompareContractUTCWindow(t *testing.T) {
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"tokens":[]}`))
	}))
	defer server.Close()
	before := time.Now().UTC()
	_, err := NewClient(Config{BaseURL: server.URL, APIKey: "fixture", Days: 3}).Compare(context.Background(), []string{"BTC"})
	if err != nil {
		t.Fatal(err)
	}
	after := time.Now().UTC()
	if strings.Contains(query, "days=") || !strings.Contains(query, "from="+before.AddDate(0, 0, -2).Format("2006-01-02")) || !strings.Contains(query, "to="+after.Format("2006-01-02")) {
		t.Fatalf("expected explicit inclusive 3-day UTC window without days, got %s", query)
	}
}

func TestCompareContractSourceIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"stocks":[{"ticker":"AAPL","source":"reddit","trade_count":12,"buzz_score":null,"sentiment_score":null,"bullish_pct":null,"bearish_pct":null,"trend":null},{"ticker":"MSFT","trade_count":99}]}`))
	}))
	defer server.Close()
	result, err := NewClient(Config{BaseURL: server.URL, APIKey: "fixture", Source: SourcePolymarketStocks}).Compare(context.Background(), []string{"AAPL"})
	if err != nil {
		t.Fatal(err)
	}
	item := result["AAPL"]
	if item == nil || item.Source != SourcePolymarketStocks || item.Mentions != nil || len(result) != 1 {
		t.Fatalf("source, count meaning or requested identity changed: %#v; rows=%d", item, len(result))
	}
	if item.TradeCount == nil || *item.TradeCount != 12 {
		t.Fatalf("Polymarket trade count lost: %#v", item)
	}
	if item.BuzzScore != nil || item.SentimentScore != nil || item.BullishPct != nil || item.BearishPct != nil || item.Trend != "" {
		t.Fatalf("null metrics must remain absent: %#v", item)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCompareContractNativeSources(t *testing.T) {
	for _, tc := range []struct{ source, path, param, symbol, body string }{
		{SourceRedditCrypto, "/reddit/crypto/v1/compare", "symbols", "BTC", `{"tokens":[{"symbol":"BTC","buzz_score":0,"mentions":0}]}`},
		{SourceRedditStocks, "/reddit/stocks/v1/compare", "tickers", "AAPL", `{"stocks":[{"ticker":"AAPL","buzz_score":0,"mentions":0}]}`},
		{SourceXStocks, "/x/stocks/v1/compare", "tickers", "AAPL", `{"stocks":[{"ticker":"AAPL","buzz_score":0,"mentions":0}]}`},
		{SourceNewsStocks, "/news/stocks/v1/compare", "tickers", "AAPL", `{"stocks":[{"ticker":"AAPL","buzz_score":0,"mentions":0}]}`},
		{SourcePolymarketStocks, "/polymarket/stocks/v1/compare", "tickers", "AAPL", `{"stocks":[{"ticker":"AAPL","buzz_score":0,"trade_count":0}]}`},
	} {
		t.Run(tc.source, func(t *testing.T) {
			transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Scheme != "https" || req.URL.Host != "api.adanos.com" || req.URL.Path != tc.path || req.URL.Query().Get(tc.param) != tc.symbol {
					t.Errorf("wrong source request %s", req.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
			})
			result, err := NewClient(Config{APIKey: "fixture", Source: tc.source, HTTPClient: &http.Client{Transport: transport}}).Compare(context.Background(), []string{tc.symbol})
			if err != nil {
				t.Fatal(err)
			}
			item := result[tc.symbol]
			if item == nil || item.Source != tc.source || item.BuzzScore == nil || *item.BuzzScore != 0 {
				t.Fatalf("zero metric or source lost: %#v", item)
			}
			if tc.source == SourcePolymarketStocks {
				if item.Mentions != nil || item.TradeCount == nil || *item.TradeCount != 0 {
					t.Fatalf("invalid trade count: %#v", item)
				}
			} else if item.Mentions == nil || *item.Mentions != 0 || item.TradeCount != nil {
				t.Fatalf("invalid mentions: %#v", item)
			}
		})
	}
}

func TestCompareContractUnknownSource(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; _, _ = w.Write([]byte(`{"tokens":[]}`)) }))
	defer server.Close()
	_, err := NewClient(Config{BaseURL: server.URL, APIKey: "fixture", Source: "x_crypto"}).Compare(context.Background(), []string{"BTC"})
	if err == nil || calls != 0 {
		t.Fatalf("unsupported source must fail before HTTP, err=%v calls=%d", err, calls)
	}
}

func TestCompareContractErrorRedaction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "fixture-private-payload", 429) }))
	defer server.Close()
	_, err := NewClient(Config{BaseURL: server.URL, APIKey: "fixture"}).Compare(context.Background(), []string{"BTC"})
	if err == nil || strings.Contains(err.Error(), "fixture-private-payload") || !strings.Contains(err.Error(), "429") {
		t.Fatalf("status error must not echo response payload: %v", err)
	}
}
