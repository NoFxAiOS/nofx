package hyperliquid

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type cachedMid struct {
	price     float64
	updatedAt time.Time
}

type cachedCandleSeries struct {
	candles   []Candle
	updatedAt time.Time
}

type cachedL2Book struct {
	book      *WSL2BookData
	updatedAt time.Time
}

type cachedAssetCtx struct {
	ctx       *WSActiveAssetCtx
	updatedAt time.Time
}

// WSClient is a thread-safe, auto-reconnecting WebSocket client for Hyperliquid
// public market data streams (allMids, candle, l2Book, trades, activeAssetCtx).
type WSClient struct {
	cfg WSConfig

	// Lifecycle management
	lifeMu  sync.Mutex
	started bool
	closed  bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup

	// Active connection & serialized writer
	connMu  sync.RWMutex
	conn    *websocket.Conn
	writeMu sync.Mutex

	// Subscription registry (persisted across reconnects)
	subMu sync.RWMutex
	subs  map[string]WSSubscription

	// In-memory real-time cache
	cacheMu   sync.RWMutex
	mids      map[string]cachedMid
	candles   map[string]*cachedCandleSeries // key: coin + "|" + interval
	books     map[string]cachedL2Book
	assetCtxs map[string]cachedAssetCtx

	// Event callbacks
	cbMu       sync.RWMutex
	onAllMids  []func(map[string]float64)
	onCandle   []func(Candle)
	onL2Book   []func(*WSL2BookData)
	onTrade    []func(WSTrade)
	onAssetCtx []func(*WSActiveAssetCtx)

	// Telemetry
	connected      atomic.Bool
	reconnectCount atomic.Int64
	msgCount       atomic.Int64
	lastMsgUnixNs  atomic.Int64
}

// NewWSClient constructs a Hyperliquid WebSocket client with the given config.
func NewWSClient(cfg WSConfig) *WSClient {
	cfg = cfg.withDefaults()
	return &WSClient{
		cfg:       cfg,
		subs:      make(map[string]WSSubscription),
		mids:      make(map[string]cachedMid),
		candles:   make(map[string]*cachedCandleSeries),
		books:     make(map[string]cachedL2Book),
		assetCtxs: make(map[string]cachedAssetCtx),
	}
}

// NewMainnetWSClient constructs a WSClient targeting Hyperliquid mainnet.
func NewMainnetWSClient() *WSClient {
	return NewWSClient(WSConfig{URL: MainnetWSURL})
}

// NewTestnetWSClient constructs a WSClient targeting Hyperliquid testnet.
func NewTestnetWSClient() *WSClient {
	return NewWSClient(WSConfig{URL: TestnetWSURL})
}

// Start connects to Hyperliquid WebSocket and runs the background read/heartbeat/reconnect loop.
// It waits until the initial connection is established (or ctx is canceled) before returning.
func (c *WSClient) Start(ctx context.Context) error {
	c.lifeMu.Lock()
	if c.closed {
		c.lifeMu.Unlock()
		return errors.New("hyperliquid ws client is closed")
	}
	if c.started {
		c.lifeMu.Unlock()
		return nil
	}
	runCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	c.started = true
	c.lifeMu.Unlock()

	conn, err := c.dialAndResubscribe(runCtx)
	if err != nil {
		cancel()
		c.lifeMu.Lock()
		c.started = false
		c.cancel = nil
		c.lifeMu.Unlock()
		return err
	}

	c.wg.Add(1)
	go c.runLoop(runCtx, conn)
	return nil
}

// Close gracefully shuts down the WebSocket connection and waits for background goroutines.
// Safe to call multiple times.
func (c *WSClient) Close() error {
	c.lifeMu.Lock()
	if c.closed {
		c.lifeMu.Unlock()
		return nil
	}
	c.closed = true
	cancel := c.cancel
	c.lifeMu.Unlock()

	c.connMu.Lock()
	conn := c.conn
	c.conn = nil
	c.connMu.Unlock()

	var closeErr error
	if conn != nil {
		c.writeMu.Lock()
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
			time.Now().Add(time.Second),
		)
		c.writeMu.Unlock()
		if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			closeErr = err
		}
	}

	if cancel != nil {
		cancel()
	}

	c.wg.Wait()
	c.connected.Store(false)
	return closeErr
}

// IsConnected reports whether the underlying WebSocket connection is currently active.
func (c *WSClient) IsConnected() bool {
	return c.connected.Load()
}

// IsFresh reports whether updatedAt is within the configured StaleThreshold.
func (c *WSClient) IsFresh(updatedAt time.Time) bool {
	if updatedAt.IsZero() {
		return false
	}
	return time.Since(updatedAt) <= c.cfg.StaleThreshold
}

// Stats returns a point-in-time telemetry snapshot.
func (c *WSClient) Stats() WSStats {
	c.subMu.RLock()
	subCount := len(c.subs)
	c.subMu.RUnlock()

	var lastMsg time.Time
	if ns := c.lastMsgUnixNs.Load(); ns > 0 {
		lastMsg = time.Unix(0, ns)
	}
	return WSStats{
		Connected:           c.connected.Load(),
		ReconnectCount:      c.reconnectCount.Load(),
		MessagesReceived:    c.msgCount.Load(),
		LastMessageAt:       lastMsg,
		ActiveSubscriptions: subCount,
	}
}

// Subscribe registers a subscription and sends it immediately if connected.
// Subscriptions are automatically re-sent after any reconnect.
func (c *WSClient) Subscribe(sub WSSubscription) error {
	if sub.Type == "" {
		return errors.New("subscription type is required")
	}
	key := sub.key()
	c.subMu.Lock()
	_, exists := c.subs[key]
	c.subs[key] = sub
	c.subMu.Unlock()

	if exists {
		return nil
	}

	c.connMu.RLock()
	conn := c.conn
	c.connMu.RUnlock()
	if conn == nil {
		return nil
	}
	return c.sendJSON(conn, WSRequest{Method: "subscribe", Subscription: &sub})
}

// Unsubscribe removes a subscription from the registry and notifies the server if connected.
func (c *WSClient) Unsubscribe(sub WSSubscription) error {
	key := sub.key()
	c.subMu.Lock()
	_, exists := c.subs[key]
	delete(c.subs, key)
	c.subMu.Unlock()

	if !exists {
		return nil
	}

	c.connMu.RLock()
	conn := c.conn
	c.connMu.RUnlock()
	if conn == nil {
		return nil
	}
	return c.sendJSON(conn, WSRequest{Method: "unsubscribe", Subscription: &sub})
}

// SubscribeAllMids subscribes to the allMids mid-price stream.
// Pass dex="" for default crypto perpetuals or dex=XYZDex for xyz stock/commodity perpetuals.
func (c *WSClient) SubscribeAllMids(dex string) error {
	return c.Subscribe(WSSubscription{
		Type: WSChannelAllMids,
		Dex:  dex,
	})
}

// SubscribeCandle subscribes to real-time OHLCV candle updates for coin and interval.
// Coin is automatically formatted via FormatCoinForAPI (e.g., "BTCUSDT" -> "BTC", "TSLA" -> "xyz:TSLA").
func (c *WSClient) SubscribeCandle(coin, interval string) error {
	formattedCoin := FormatCoinForAPI(coin)
	hlInterval := MapTimeframe(interval)
	return c.Subscribe(WSSubscription{
		Type:     WSChannelCandle,
		Coin:     formattedCoin,
		Interval: hlInterval,
	})
}

// UnsubscribeCandle unsubscribes from real-time candle updates for coin and interval.
func (c *WSClient) UnsubscribeCandle(coin, interval string) error {
	formattedCoin := FormatCoinForAPI(coin)
	hlInterval := MapTimeframe(interval)
	return c.Unsubscribe(WSSubscription{
		Type:     WSChannelCandle,
		Coin:     formattedCoin,
		Interval: hlInterval,
	})
}

// SubscribeL2Book subscribes to real-time L2 order book snapshots for coin.
func (c *WSClient) SubscribeL2Book(coin string) error {
	return c.Subscribe(WSSubscription{
		Type: WSChannelL2Book,
		Coin: FormatCoinForAPI(coin),
	})
}

// SubscribeTrades subscribes to real-time public trade prints for coin.
func (c *WSClient) SubscribeTrades(coin string) error {
	return c.Subscribe(WSSubscription{
		Type: WSChannelTrades,
		Coin: FormatCoinForAPI(coin),
	})
}

// SubscribeActiveAssetCtx subscribes to real-time funding, open interest, and mark price updates.
func (c *WSClient) SubscribeActiveAssetCtx(coin string) error {
	return c.Subscribe(WSSubscription{
		Type: WSChannelActiveAssetCtx,
		Coin: FormatCoinForAPI(coin),
	})
}

// OnAllMids registers a callback invoked on each allMids update.
func (c *WSClient) OnAllMids(fn func(map[string]float64)) {
	if fn == nil {
		return
	}
	c.cbMu.Lock()
	c.onAllMids = append(c.onAllMids, fn)
	c.cbMu.Unlock()
}

// OnCandle registers a callback invoked on each candle update.
func (c *WSClient) OnCandle(fn func(Candle)) {
	if fn == nil {
		return
	}
	c.cbMu.Lock()
	c.onCandle = append(c.onCandle, fn)
	c.cbMu.Unlock()
}

// OnL2Book registers a callback invoked on each L2 order book update.
func (c *WSClient) OnL2Book(fn func(*WSL2BookData)) {
	if fn == nil {
		return
	}
	c.cbMu.Lock()
	c.onL2Book = append(c.onL2Book, fn)
	c.cbMu.Unlock()
}

// OnTrade registers a callback invoked for each trade in a trades batch.
func (c *WSClient) OnTrade(fn func(WSTrade)) {
	if fn == nil {
		return
	}
	c.cbMu.Lock()
	c.onTrade = append(c.onTrade, fn)
	c.cbMu.Unlock()
}

// OnAssetCtx registers a callback invoked on each activeAssetCtx update.
func (c *WSClient) OnAssetCtx(fn func(*WSActiveAssetCtx)) {
	if fn == nil {
		return
	}
	c.cbMu.Lock()
	c.onAssetCtx = append(c.onAssetCtx, fn)
	c.cbMu.Unlock()
}

// SeedCandles pre-populates the in-memory candle series (for example from a REST candleSnapshot)
// so live WebSocket ticks can roll seamlessly onto historical bars.
func (c *WSClient) SeedCandles(coin, interval string, candles []Candle) {
	if len(candles) == 0 {
		return
	}
	key := candleSeriesKey(FormatCoinForAPI(coin), MapTimeframe(interval))
	now := time.Now()

	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	series := c.candles[key]
	if series == nil {
		series = &cachedCandleSeries{}
		c.candles[key] = series
	}
	for _, bar := range candles {
		series.candles = upsertCandle(series.candles, bar, c.cfg.MaxCandlesPerSeries)
	}
	series.updatedAt = now
}

// GetMid returns the latest cached mid price and update timestamp for coin.
func (c *WSClient) GetMid(coin string) (float64, time.Time, bool) {
	formatted := FormatCoinForAPI(coin)
	c.cacheMu.RLock()
	entry, ok := c.mids[formatted]
	if !ok {
		entry, ok = c.mids[coin]
	}
	c.cacheMu.RUnlock()
	if !ok {
		return 0, time.Time{}, false
	}
	return entry.price, entry.updatedAt, true
}

// GetCandles returns a copy of up to limit most recent cached candles for (coin, interval).
// If limit <= 0, all buffered candles are returned.
func (c *WSClient) GetCandles(coin, interval string, limit int) ([]Candle, time.Time, bool) {
	key := candleSeriesKey(FormatCoinForAPI(coin), MapTimeframe(interval))
	c.cacheMu.RLock()
	series, ok := c.candles[key]
	if !ok || len(series.candles) == 0 {
		c.cacheMu.RUnlock()
		return nil, time.Time{}, false
	}
	src := series.candles
	if limit > 0 && len(src) > limit {
		src = src[len(src)-limit:]
	}
	out := make([]Candle, len(src))
	copy(out, src)
	updatedAt := series.updatedAt
	c.cacheMu.RUnlock()
	return out, updatedAt, true
}

// GetL2Book returns a copy of the latest cached L2 order book for coin.
func (c *WSClient) GetL2Book(coin string) (*WSL2BookData, time.Time, bool) {
	formatted := FormatCoinForAPI(coin)
	c.cacheMu.RLock()
	entry, ok := c.books[formatted]
	if !ok {
		entry, ok = c.books[coin]
	}
	c.cacheMu.RUnlock()
	if !ok || entry.book == nil {
		return nil, time.Time{}, false
	}
	return cloneL2Book(entry.book), entry.updatedAt, true
}

// GetAssetCtx returns a copy of the latest cached activeAssetCtx for coin.
func (c *WSClient) GetAssetCtx(coin string) (*WSActiveAssetCtx, time.Time, bool) {
	formatted := FormatCoinForAPI(coin)
	c.cacheMu.RLock()
	entry, ok := c.assetCtxs[formatted]
	if !ok {
		entry, ok = c.assetCtxs[coin]
	}
	c.cacheMu.RUnlock()
	if !ok || entry.ctx == nil {
		return nil, time.Time{}, false
	}
	cp := *entry.ctx
	return &cp, entry.updatedAt, true
}

func (c *WSClient) dialAndResubscribe(ctx context.Context) (*websocket.Conn, error) {
	conn, _, err := c.cfg.Dialer.DialContext(ctx, c.cfg.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("hyperliquid ws dial %s: %w", c.cfg.URL, err)
	}

	c.connMu.Lock()
	c.conn = conn
	c.connMu.Unlock()
	c.connected.Store(true)

	// Re-send all registered subscriptions.
	c.subMu.RLock()
	subs := make([]WSSubscription, 0, len(c.subs))
	for _, s := range c.subs {
		subs = append(subs, s)
	}
	c.subMu.RUnlock()

	for _, s := range subs {
		if err := c.sendJSON(conn, WSRequest{Method: "subscribe", Subscription: &s}); err != nil {
			_ = conn.Close()
			c.connMu.Lock()
			if c.conn == conn {
				c.conn = nil
			}
			c.connMu.Unlock()
			c.connected.Store(false)
			return nil, fmt.Errorf("hyperliquid ws resubscribe %s: %w", s.Type, err)
		}
	}

	if c.cfg.OnConnect != nil {
		c.cfg.OnConnect()
	}
	return conn, nil
}

func (c *WSClient) runLoop(ctx context.Context, initialConn *websocket.Conn) {
	defer c.wg.Done()

	conn := initialConn
	delay := c.cfg.ReconnectInitialDelay

	for {
		readErr := c.serveConn(ctx, conn)
		c.connected.Store(false)

		c.connMu.Lock()
		if c.conn == conn {
			c.conn = nil
		}
		c.connMu.Unlock()
		_ = conn.Close()

		if c.cfg.OnDisconnect != nil && ctx.Err() == nil {
			c.cfg.OnDisconnect(readErr)
		}

		if ctx.Err() != nil {
			return
		}

		// Reconnect with exponential backoff + jitter.
		for {
			jitter := time.Duration(rand.Int63n(int64(delay/4) + 1))
			wait := delay + jitter
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}

			nextConn, err := c.dialAndResubscribe(ctx)
			if err != nil {
				if c.cfg.OnError != nil {
					c.cfg.OnError(err)
				}
				delay *= 2
				if delay > c.cfg.ReconnectMaxDelay {
					delay = c.cfg.ReconnectMaxDelay
				}
				continue
			}

			c.reconnectCount.Add(1)
			conn = nextConn
			delay = c.cfg.ReconnectInitialDelay
			break
		}
	}
}

func (c *WSClient) serveConn(ctx context.Context, conn *websocket.Conn) error {
	// Stop reader when ctx is canceled.
	stopWatch := make(chan struct{})
	defer close(stopWatch)

	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-stopWatch:
		}
	}()

	// Application-level heartbeat loop using Hyperliquid {"method":"ping"} frames.
	pingStop := make(chan struct{})
	var pingWg sync.WaitGroup
	pingWg.Add(1)
	go func() {
		defer pingWg.Done()
		ticker := time.NewTicker(c.cfg.PingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-pingStop:
				return
			case <-ticker.C:
				if err := c.sendJSON(conn, WSRequest{Method: "ping"}); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
	}()
	defer func() {
		close(pingStop)
		pingWg.Wait()
	}()

	readDeadlineWindow := c.cfg.PingInterval + c.cfg.PongTimeout
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(readDeadlineWindow))
	})

	for {
		_ = conn.SetReadDeadline(time.Now().Add(readDeadlineWindow))
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		c.handleRawMessage(payload)
	}
}

func (c *WSClient) sendJSON(conn *websocket.Conn, v any) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteTimeout))
	return conn.WriteJSON(v)
}

func (c *WSClient) handleRawMessage(payload []byte) {
	now := time.Now()
	c.msgCount.Add(1)
	c.lastMsgUnixNs.Store(now.UnixNano())

	var env WSEnvelope
	if err := json.Unmarshal(payload, &env); err != nil {
		if c.cfg.OnError != nil {
			c.cfg.OnError(fmt.Errorf("hyperliquid ws decode envelope: %w", err))
		}
		return
	}

	switch env.Channel {
	case WSChannelPong, WSChannelSubResponse:
		return

	case WSChannelError:
		if c.cfg.OnError != nil {
			c.cfg.OnError(fmt.Errorf("hyperliquid ws server error: %s", string(env.Data)))
		}
		return

	case WSChannelAllMids:
		var msg WSAllMidsData
		if err := json.Unmarshal(env.Data, &msg); err != nil {
			c.reportError("allMids", err)
			return
		}
		parsed := make(map[string]float64, len(msg.Mids))
		c.cacheMu.Lock()
		for coin, pxStr := range msg.Mids {
			if px, err := strconv.ParseFloat(pxStr, 64); err == nil {
				c.mids[coin] = cachedMid{price: px, updatedAt: now}
				parsed[coin] = px
			}
		}
		c.cacheMu.Unlock()

		c.cbMu.RLock()
		cbs := append([]func(map[string]float64){}, c.onAllMids...)
		c.cbMu.RUnlock()
		for _, fn := range cbs {
			fn(parsed)
		}

	case WSChannelCandle:
		var bar Candle
		if err := json.Unmarshal(env.Data, &bar); err != nil {
			c.reportError("candle", err)
			return
		}
		if bar.Symbol == "" || bar.Interval == "" {
			return
		}
		key := candleSeriesKey(bar.Symbol, bar.Interval)
		c.cacheMu.Lock()
		series := c.candles[key]
		if series == nil {
			series = &cachedCandleSeries{}
			c.candles[key] = series
		}
		series.candles = upsertCandle(series.candles, bar, c.cfg.MaxCandlesPerSeries)
		series.updatedAt = now
		c.cacheMu.Unlock()

		c.cbMu.RLock()
		cbs := append([]func(Candle){}, c.onCandle...)
		c.cbMu.RUnlock()
		for _, fn := range cbs {
			fn(bar)
		}

	case WSChannelL2Book:
		var book WSL2BookData
		if err := json.Unmarshal(env.Data, &book); err != nil {
			c.reportError("l2Book", err)
			return
		}
		if book.Coin == "" {
			return
		}
		stored := cloneL2Book(&book)
		c.cacheMu.Lock()
		c.books[book.Coin] = cachedL2Book{book: stored, updatedAt: now}
		c.cacheMu.Unlock()

		c.cbMu.RLock()
		cbs := append([]func(*WSL2BookData){}, c.onL2Book...)
		c.cbMu.RUnlock()
		for _, fn := range cbs {
			fn(cloneL2Book(stored))
		}

	case WSChannelTrades:
		var trades []WSTrade
		if err := json.Unmarshal(env.Data, &trades); err != nil {
			c.reportError("trades", err)
			return
		}
		c.cbMu.RLock()
		cbs := append([]func(WSTrade){}, c.onTrade...)
		c.cbMu.RUnlock()
		for _, tr := range trades {
			for _, fn := range cbs {
				fn(tr)
			}
		}

	case WSChannelActiveAssetCtx:
		var ctxMsg WSActiveAssetCtx
		if err := json.Unmarshal(env.Data, &ctxMsg); err != nil {
			c.reportError("activeAssetCtx", err)
			return
		}
		if ctxMsg.Coin == "" {
			return
		}
		stored := ctxMsg
		c.cacheMu.Lock()
		c.assetCtxs[ctxMsg.Coin] = cachedAssetCtx{ctx: &stored, updatedAt: now}
		c.cacheMu.Unlock()

		c.cbMu.RLock()
		cbs := append([]func(*WSActiveAssetCtx){}, c.onAssetCtx...)
		c.cbMu.RUnlock()
		for _, fn := range cbs {
			cp := stored
			fn(&cp)
		}
	}
}

func (c *WSClient) reportError(channel string, err error) {
	if c.cfg.OnError != nil {
		c.cfg.OnError(fmt.Errorf("hyperliquid ws decode %s: %w", channel, err))
	}
}

func candleSeriesKey(coin, interval string) string {
	return coin + "|" + interval
}

// upsertCandle merges a forming or rolled-over candle into a time-ordered slice
// capped at maxLen. Bars with matching OpenTime replace in place; newer bars append;
// out-of-order historical bars insert in sorted position.
func upsertCandle(series []Candle, bar Candle, maxLen int) []Candle {
	n := len(series)
	if n == 0 {
		return []Candle{bar}
	}
	last := series[n-1]
	if bar.OpenTime == last.OpenTime {
		series[n-1] = bar
		return series
	}
	if bar.OpenTime > last.OpenTime {
		series = append(series, bar)
		if maxLen > 0 && len(series) > maxLen {
			series = series[len(series)-maxLen:]
		}
		return series
	}
	// Out-of-order or historical bar: find exact match or insertion index.
	for i := n - 1; i >= 0; i-- {
		if series[i].OpenTime == bar.OpenTime {
			series[i] = bar
			return series
		}
		if series[i].OpenTime < bar.OpenTime {
			series = append(series, Candle{})
			copy(series[i+2:], series[i+1:])
			series[i+1] = bar
			if maxLen > 0 && len(series) > maxLen {
				series = series[len(series)-maxLen:]
			}
			return series
		}
	}
	// Older than all existing bars.
	series = append([]Candle{bar}, series...)
	if maxLen > 0 && len(series) > maxLen {
		series = series[len(series)-maxLen:]
	}
	return series
}

func cloneL2Book(src *WSL2BookData) *WSL2BookData {
	if src == nil {
		return nil
	}
	cp := &WSL2BookData{
		Coin: src.Coin,
		Time: src.Time,
	}
	for side := 0; side < 2; side++ {
		if len(src.Levels[side]) > 0 {
			cp.Levels[side] = make([]WSL2Level, len(src.Levels[side]))
			copy(cp.Levels[side], src.Levels[side])
		}
	}
	return cp
}
