package hyperliquid

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockWSServer is a deterministic local Hyperliquid WebSocket test server.
type mockWSServer struct {
	srv      *httptest.Server
	upgrader websocket.Upgrader

	mu         sync.Mutex
	conns      []*websocket.Conn
	requests   []WSRequest
	pingCount  atomic.Int64
	connectNum atomic.Int64
	reqCh      chan WSRequest
	connCh     chan *websocket.Conn
}

func newMockWSServer(t *testing.T) *mockWSServer {
	t.Helper()
	m := &mockWSServer{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		reqCh:  make(chan WSRequest, 64),
		connCh: make(chan *websocket.Conn, 16),
	}

	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := m.upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		m.mu.Lock()
		m.conns = append(m.conns, conn)
		m.mu.Unlock()
		m.connectNum.Add(1)
		m.connCh <- conn

		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var req WSRequest
			if err := json.Unmarshal(raw, &req); err != nil {
				continue
			}
			if req.Method == "ping" {
				m.pingCount.Add(1)
				_ = conn.WriteJSON(map[string]any{"channel": "pong"})
				continue
			}
			m.mu.Lock()
			m.requests = append(m.requests, req)
			m.mu.Unlock()
			m.reqCh <- req
		}
	}))
	t.Cleanup(func() {
		m.closeAllConns()
		m.srv.Close()
	})
	return m
}

func (m *mockWSServer) wsURL() string {
	return "ws" + strings.TrimPrefix(m.srv.URL, "http")
}

func (m *mockWSServer) waitForConn(t *testing.T) *websocket.Conn {
	t.Helper()
	select {
	case conn := <-m.connCh:
		return conn
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for mock ws connection")
		return nil
	}
}

func (m *mockWSServer) waitForRequest(t *testing.T) WSRequest {
	t.Helper()
	select {
	case req := <-m.reqCh:
		return req
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for ws request")
		return WSRequest{}
	}
}

func (m *mockWSServer) closeAllConns() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.conns {
		_ = c.Close()
	}
	m.conns = nil
}

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestWSClient_AllMidsAndNormalization(t *testing.T) {
	srv := newMockWSServer(t)
	client := NewWSClient(WSConfig{
		URL:          srv.wsURL(),
		PingInterval: 5 * time.Second,
	})
	defer func() { _ = client.Close() }()

	var cbMids map[string]float64
	cbDone := make(chan struct{}, 1)
	client.OnAllMids(func(m map[string]float64) {
		cbMids = m
		select {
		case cbDone <- struct{}{}:
		default:
		}
	})

	require.NoError(t, client.SubscribeAllMids(""))
	require.NoError(t, client.Start(context.Background()))

	conn := srv.waitForConn(t)
	req := srv.waitForRequest(t)
	assert.Equal(t, "subscribe", req.Method)
	require.NotNil(t, req.Subscription)
	assert.Equal(t, WSChannelAllMids, req.Subscription.Type)

	err := conn.WriteJSON(map[string]any{
		"channel": "allMids",
		"data": map[string]any{
			"mids": map[string]string{
				"BTC":      "95123.5",
				"ETH":      "3420.25",
				"xyz:TSLA": "412.80",
			},
		},
	})
	require.NoError(t, err)

	select {
	case <-cbDone:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for allMids callback")
	}

	assert.InDelta(t, 95123.5, cbMids["BTC"], 1e-9)

	px, updatedAt, ok := client.GetMid("BTCUSDT")
	require.True(t, ok)
	assert.InDelta(t, 95123.5, px, 1e-9)
	assert.True(t, client.IsFresh(updatedAt))

	tslaPx, _, ok := client.GetMid("TSLA")
	require.True(t, ok)
	assert.InDelta(t, 412.80, tslaPx, 1e-9)
}

func TestWSClient_CandleMergeRolloverAndRingCap(t *testing.T) {
	srv := newMockWSServer(t)
	client := NewWSClient(WSConfig{
		URL:                 srv.wsURL(),
		PingInterval:        5 * time.Second,
		MaxCandlesPerSeries: 3,
	})
	defer func() { _ = client.Close() }()

	var received atomic.Int64
	client.OnCandle(func(c Candle) {
		received.Add(1)
	})

	require.NoError(t, client.Start(context.Background()))
	conn := srv.waitForConn(t)

	// Subscribe using "BTCUSDT" and "3m" -> normalized to "BTC" and "5m".
	require.NoError(t, client.SubscribeCandle("BTCUSDT", "3m"))
	req := srv.waitForRequest(t)
	assert.Equal(t, "subscribe", req.Method)
	require.NotNil(t, req.Subscription)
	assert.Equal(t, "BTC", req.Subscription.Coin)
	assert.Equal(t, "5m", req.Subscription.Interval)

	// Push bar 1, then update bar 1 in place, then roll over to bars 2, 3, 4 (ring cap = 3).
	bars := []Candle{
		{OpenTime: 1000, CloseTime: 1299, Symbol: "BTC", Interval: "5m", Open: "100", High: "105", Low: "99", Close: "102", Volume: "10"},
		{OpenTime: 1000, CloseTime: 1299, Symbol: "BTC", Interval: "5m", Open: "100", High: "108", Low: "99", Close: "107", Volume: "25"},
		{OpenTime: 2000, CloseTime: 2299, Symbol: "BTC", Interval: "5m", Open: "107", High: "110", Low: "106", Close: "109", Volume: "15"},
		{OpenTime: 3000, CloseTime: 3299, Symbol: "BTC", Interval: "5m", Open: "109", High: "112", Low: "108", Close: "111", Volume: "20"},
		{OpenTime: 4000, CloseTime: 4299, Symbol: "BTC", Interval: "5m", Open: "111", High: "115", Low: "110", Close: "114", Volume: "30"},
	}
	for _, b := range bars {
		require.NoError(t, conn.WriteJSON(map[string]any{"channel": "candle", "data": b}))
	}

	waitUntil(t, 2*time.Second, func() bool { return received.Load() == int64(len(bars)) })

	// Cap is 3 -> bars 2000, 3000, 4000 kept in ascending order.
	got, updatedAt, ok := client.GetCandles("BTCUSDT", "5m", 0)
	require.True(t, ok)
	assert.True(t, client.IsFresh(updatedAt))
	require.Len(t, got, 3)
	assert.Equal(t, int64(2000), got[0].OpenTime)
	assert.Equal(t, int64(3000), got[1].OpenTime)
	assert.Equal(t, int64(4000), got[2].OpenTime)
	assert.Equal(t, "114", got[2].Close)

	// Limit slicing returns the last N bars.
	lastTwo, _, ok := client.GetCandles("BTC", "5m", 2)
	require.True(t, ok)
	require.Len(t, lastTwo, 2)
	assert.Equal(t, int64(3000), lastTwo[0].OpenTime)
	assert.Equal(t, int64(4000), lastTwo[1].OpenTime)
}

func TestWSClient_L2BookTradesAndActiveAssetCtx(t *testing.T) {
	srv := newMockWSServer(t)
	client := NewWSClient(WSConfig{
		URL:          srv.wsURL(),
		PingInterval: 5 * time.Second,
	})
	defer func() { _ = client.Close() }()

	tradeCh := make(chan WSTrade, 4)
	client.OnTrade(func(tr WSTrade) { tradeCh <- tr })

	require.NoError(t, client.Start(context.Background()))
	conn := srv.waitForConn(t)

	require.NoError(t, client.SubscribeL2Book("ETHUSDT"))
	require.NoError(t, client.SubscribeTrades("ETHUSDT"))
	require.NoError(t, client.SubscribeActiveAssetCtx("ETHUSDT"))

	// Drain 3 subscribe requests.
	for i := 0; i < 3; i++ {
		_ = srv.waitForRequest(t)
	}

	// Send L2 book.
	require.NoError(t, conn.WriteJSON(map[string]any{
		"channel": "l2Book",
		"data": map[string]any{
			"coin": "ETH",
			"time": 1700000000000,
			"levels": [][]map[string]any{
				{{"px": "3400.0", "sz": "12.5", "n": 4}},
				{{"px": "3401.7", "sz": "8.0", "n": 2}},
			},
		},
	}))

	// Send trades batch.
	require.NoError(t, conn.WriteJSON(map[string]any{
		"channel": "trades",
		"data": []map[string]any{
			{"coin": "ETH", "side": "B", "px": "3401.0", "sz": "0.5", "time": 1700000001000, "hash": "0xabc", "tid": 101},
			{"coin": "ETH", "side": "A", "px": "3400.5", "sz": "1.2", "time": 1700000002000, "hash": "0xdef", "tid": 102},
		},
	}))

	// Send activeAssetCtx.
	require.NoError(t, conn.WriteJSON(map[string]any{
		"channel": "activeAssetCtx",
		"data": map[string]any{
			"coin": "ETH",
			"ctx": map[string]any{
				"funding":      "0.0000125",
				"openInterest": "98765.43",
				"markPx":       "3400.85",
				"oraclePx":     "3400.80",
				"midPx":        "3400.85",
				"prevDayPx":    "3300.00",
				"dayNtlVlm":    "450000000",
			},
		},
	}))

	// Verify trades received.
	t1 := <-tradeCh
	t2 := <-tradeCh
	assert.Equal(t, int64(101), t1.Tid)
	assert.Equal(t, "B", t1.Side)
	assert.Equal(t, int64(102), t2.Tid)
	assert.Equal(t, "A", t2.Side)

	// Verify L2 book metrics.
	waitUntil(t, 2*time.Second, func() bool {
		_, _, ok := client.GetL2Book("ETH")
		return ok
	})
	book, _, ok := client.GetL2Book("ETHUSDT")
	require.True(t, ok)
	bid, okBid := book.BestBid()
	ask, okAsk := book.BestAsk()
	mid, okMid := book.MidPrice()
	spreadBps, okSpread := book.SpreadBps()
	require.True(t, okBid && okAsk && okMid && okSpread)
	assert.InDelta(t, 3400.0, bid, 1e-9)
	assert.InDelta(t, 3401.7, ask, 1e-9)
	assert.InDelta(t, 3400.85, mid, 1e-9)
	assert.InDelta(t, ((3401.7-3400.0)/3400.85)*10000.0, spreadBps, 1e-6)

	// Verify activeAssetCtx.
	waitUntil(t, 2*time.Second, func() bool {
		_, _, ok := client.GetAssetCtx("ETH")
		return ok
	})
	assetCtx, _, ok := client.GetAssetCtx("ETHUSDT")
	require.True(t, ok)
	funding, err := assetCtx.FundingRateFloat()
	require.NoError(t, err)
	oi, err := assetCtx.OpenInterestFloat()
	require.NoError(t, err)
	mark, err := assetCtx.MarkPriceFloat()
	require.NoError(t, err)
	assert.InDelta(t, 0.0000125, funding, 1e-12)
	assert.InDelta(t, 98765.43, oi, 1e-6)
	assert.InDelta(t, 3400.85, mark, 1e-6)
}

func TestWSClient_HeartbeatReconnectAndResubscribe(t *testing.T) {
	srv := newMockWSServer(t)

	var disconnects atomic.Int64
	client := NewWSClient(WSConfig{
		URL:                   srv.wsURL(),
		PingInterval:          40 * time.Millisecond,
		PongTimeout:           200 * time.Millisecond,
		ReconnectInitialDelay: 25 * time.Millisecond,
		ReconnectMaxDelay:     100 * time.Millisecond,
		OnDisconnect: func(err error) {
			disconnects.Add(1)
		},
	})
	defer func() { _ = client.Close() }()

	require.NoError(t, client.SubscribeCandle("BTC", "5m"))
	require.NoError(t, client.SubscribeL2Book("BTC"))
	require.NoError(t, client.Start(context.Background()))

	conn1 := srv.waitForConn(t)
	_ = srv.waitForRequest(t)
	_ = srv.waitForRequest(t)

	// Wait for at least one application-level heartbeat ping/pong.
	waitUntil(t, 2*time.Second, func() bool {
		return srv.pingCount.Load() >= 1
	})

	// Unsubscribe L2Book before forcing disconnect so only candle should re-subscribe.
	require.NoError(t, client.Unsubscribe(WSSubscription{Type: WSChannelL2Book, Coin: "BTC"}))
	unsubReq := srv.waitForRequest(t)
	assert.Equal(t, "unsubscribe", unsubReq.Method)

	// Force server-side disconnect.
	_ = conn1.Close()

	// Wait for reconnect and automatic re-subscription of the remaining candle channel.
	_ = srv.waitForConn(t)
	resubReq := srv.waitForRequest(t)
	assert.Equal(t, "subscribe", resubReq.Method)
	require.NotNil(t, resubReq.Subscription)
	assert.Equal(t, WSChannelCandle, resubReq.Subscription.Type)
	assert.Equal(t, "BTC", resubReq.Subscription.Coin)

	waitUntil(t, 2*time.Second, func() bool {
		return client.Stats().ReconnectCount >= 1
	})
	stats := client.Stats()
	assert.True(t, stats.Connected)
	assert.GreaterOrEqual(t, stats.ReconnectCount, int64(1))
	assert.Equal(t, 1, stats.ActiveSubscriptions)
	assert.GreaterOrEqual(t, disconnects.Load(), int64(1))
}

func TestWSClient_CloseIdempotentAndConcurrentReads(t *testing.T) {
	srv := newMockWSServer(t)
	client := NewWSClient(WSConfig{
		URL:            srv.wsURL(),
		PingInterval:   5 * time.Second,
		StaleThreshold: 50 * time.Millisecond,
	})

	require.NoError(t, client.Start(context.Background()))
	conn := srv.waitForConn(t)

	// Seed historical candles and concurrently read while server pushes ticks.
	client.SeedCandles("SOL", "5m", []Candle{
		{OpenTime: 1000, CloseTime: 1299, Symbol: "SOL", Interval: "5m", Open: "180", High: "185", Low: "179", Close: "184", Volume: "50"},
	})

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			_ = conn.WriteJSON(map[string]any{
				"channel": "candle",
				"data": Candle{
					OpenTime:  int64(2000 + i*1000),
					CloseTime: int64(2299 + i*1000),
					Symbol:    "SOL",
					Interval:  "5m",
					Open:      "184",
					High:      "190",
					Low:       "183",
					Close:     "188",
					Volume:    "12",
				},
			})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			_, _, _ = client.GetCandles("SOL", "5m", 10)
			_ = client.Stats()
		}
	}()
	wg.Wait()

	// Verify staleness detection after StaleThreshold elapses.
	time.Sleep(60 * time.Millisecond)
	_, updatedAt, ok := client.GetCandles("SOL", "5m", 1)
	require.True(t, ok)
	assert.False(t, client.IsFresh(updatedAt))

	// Double Close must be safe and idempotent.
	require.NoError(t, client.Close())
	require.NoError(t, client.Close())
	assert.False(t, client.IsConnected())
}

func TestUpsertCandle_OutOfOrderAndDuplicate(t *testing.T) {
	var s []Candle
	s = upsertCandle(s, Candle{OpenTime: 3000, Close: "3"}, 5)
	s = upsertCandle(s, Candle{OpenTime: 1000, Close: "1"}, 5)
	s = upsertCandle(s, Candle{OpenTime: 2000, Close: "2"}, 5)
	s = upsertCandle(s, Candle{OpenTime: 2000, Close: "2.5"}, 5)

	require.Len(t, s, 3)
	assert.Equal(t, int64(1000), s[0].OpenTime)
	assert.Equal(t, int64(2000), s[1].OpenTime)
	assert.Equal(t, "2.5", s[1].Close)
	assert.Equal(t, int64(3000), s[2].OpenTime)
}
