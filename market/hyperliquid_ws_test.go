package market

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"nofx/provider/hyperliquid"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func startTestHLWSServer(t *testing.T) (*httptest.Server, <-chan hyperliquid.WSRequest) {
	t.Helper()
	reqCh := make(chan hyperliquid.WSRequest, 16)
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var req hyperliquid.WSRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				continue
			}
			if req.Method == "ping" {
				_ = conn.WriteJSON(map[string]any{"channel": "pong"})
				continue
			}
			reqCh <- req
		}
	}))
	t.Cleanup(srv.Close)
	return srv, reqCh
}

func TestHyperliquidWSCache_HitMissStaleAndNilFallback(t *testing.T) {
	// Ensure clean global state after test.
	t.Cleanup(func() { SetHyperliquidWSClient(nil) })

	// 1. Nil client returns cache miss without side effects.
	SetHyperliquidWSClient(nil)
	_, ok := getKlinesFromHyperliquidCache("BTCUSDT", "5m", 2)
	assert.False(t, ok)

	// 2. Connected client with empty cache misses and auto-subscribes.
	srv, reqCh := startTestHLWSServer(t)
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	ws := hyperliquid.NewWSClient(hyperliquid.WSConfig{
		URL:            wsURL,
		PingInterval:   5 * time.Second,
		StaleThreshold: 80 * time.Millisecond,
	})
	t.Cleanup(func() { _ = ws.Close() })
	require.NoError(t, ws.Start(context.Background()))
	SetHyperliquidWSClient(ws)

	_, ok = getKlinesFromHyperliquidCache("BTCUSDT", "5m", 2)
	assert.False(t, ok)

	select {
	case req := <-reqCh:
		assert.Equal(t, "subscribe", req.Method)
		require.NotNil(t, req.Subscription)
		assert.Equal(t, hyperliquid.WSChannelCandle, req.Subscription.Type)
		assert.Equal(t, "BTC", req.Subscription.Coin)
		assert.Equal(t, "5m", req.Subscription.Interval)
	case <-time.After(2 * time.Second):
		t.Fatal("expected auto-subscribe request on cache miss")
	}

	// 3. Seeded fresh candles >= limit produce a cache hit with accurate OHLCV conversion.
	seedHyperliquidWSCandles("BTCUSDT", "5m", []hyperliquid.Candle{
		{OpenTime: 1000, CloseTime: 1299, Symbol: "BTC", Interval: "5m", Open: "95000", High: "95100", Low: "94900", Close: "95050", Volume: "12.5"},
		{OpenTime: 2000, CloseTime: 2299, Symbol: "BTC", Interval: "5m", Open: "95050", High: "95200", Low: "95000", Close: "95180", Volume: "18.25"},
	})

	klines, ok := getKlinesFromHyperliquidCache("BTCUSDT", "5m", 2)
	require.True(t, ok)
	require.Len(t, klines, 2)
	assert.Equal(t, int64(1000), klines[0].OpenTime)
	assert.InDelta(t, 95050.0, klines[0].Close, 1e-9)
	assert.InDelta(t, 95180.0, klines[1].Close, 1e-9)
	assert.InDelta(t, 18.25, klines[1].Volume, 1e-9)

	// 4. Requesting more candles than buffered triggers a miss (REST fallback).
	_, ok = getKlinesFromHyperliquidCache("BTCUSDT", "5m", 5)
	assert.False(t, ok)

	// 5. After StaleThreshold elapses, cached candles are rejected as stale.
	time.Sleep(100 * time.Millisecond)
	_, ok = getKlinesFromHyperliquidCache("BTCUSDT", "5m", 2)
	assert.False(t, ok)
}
