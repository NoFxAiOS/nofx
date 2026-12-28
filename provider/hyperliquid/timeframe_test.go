package hyperliquid

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMapTimeframe_PreservesSupportedIntervals(t *testing.T) {
	cases := map[string]string{
		"1m":  "1m",
		"3m":  "3m", // supported natively by candleSnapshot
		"5m":  "5m",
		"15m": "15m",
		"30m": "30m",
		"1h":  "1h",
		"2h":  "2h", // supported natively by candleSnapshot
		"4h":  "4h",
		"6h":  "4h", // 6h is not a Hyperliquid interval; keep the 4h fallback
		"8h":  "8h",
		"12h": "12h",
		"1d":  "1d",
		"3d":  "3d", // supported natively by candleSnapshot
		"1w":  "1w",
		"1M":  "1M",
		"":    "5m", // unknown intervals keep the 5m default
		"2m":  "5m",
	}
	for in, want := range cases {
		if got := MapTimeframe(in); got != want {
			t.Errorf("MapTimeframe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGetIntervalDuration_CoversPreservedIntervals(t *testing.T) {
	cases := map[string]time.Duration{
		"1m":  time.Minute,
		"3m":  3 * time.Minute,
		"5m":  5 * time.Minute,
		"15m": 15 * time.Minute,
		"30m": 30 * time.Minute,
		"1h":  time.Hour,
		"2h":  2 * time.Hour,
		"4h":  4 * time.Hour,
		"8h":  8 * time.Hour,
		"12h": 12 * time.Hour,
		"1d":  24 * time.Hour,
		"3d":  3 * 24 * time.Hour,
		"1w":  7 * 24 * time.Hour,
		"1M":  30 * 24 * time.Hour,
	}
	for in, want := range cases {
		if got := getIntervalDuration(in); got != want {
			t.Errorf("getIntervalDuration(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestGetCandles_RequestsNativeIntervalAndWindow(t *testing.T) {
	var got CandleRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	client := &Client{apiURL: srv.URL, client: srv.Client()}

	for requested, want := range map[string]struct {
		interval string
		window   time.Duration
	}{
		"3m": {"3m", 30 * time.Minute},
		"2h": {"2h", 20 * time.Hour},
		"3d": {"3d", 30 * 24 * time.Hour},
	} {
		got = CandleRequest{}
		before := time.Now()
		if _, err := client.GetCandles(context.Background(), "BTC", MapTimeframe(requested), 10); err != nil {
			t.Fatalf("GetCandles(%q): %v", requested, err)
		}
		after := time.Now()

		if got.Req.Interval != want.interval {
			t.Errorf("%s: sent interval %q, want %q", requested, got.Req.Interval, want.interval)
		}
		if got.Req.Coin != "BTC" {
			t.Errorf("%s: sent coin %q, want BTC", requested, got.Req.Coin)
		}
		window := time.Duration(got.Req.EndTime-got.Req.StartTime) * time.Millisecond
		if window != want.window {
			t.Errorf("%s: lookback window %v, want %v", requested, window, want.window)
		}
		// EndTime is "now"; StartTime must be EndTime minus the requested window.
		if got.Req.EndTime < before.UnixMilli()-1 || got.Req.EndTime > after.UnixMilli()+1 {
			t.Errorf("%s: EndTime %d not within request window", requested, got.Req.EndTime)
		}
	}
}
