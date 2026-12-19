package hyperliquid

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// MainnetWSURL is the official Hyperliquid mainnet WebSocket endpoint.
	MainnetWSURL = "wss://api.hyperliquid.xyz/ws"
	// TestnetWSURL is the official Hyperliquid testnet WebSocket endpoint.
	TestnetWSURL = "wss://api.hyperliquid-testnet.xyz/ws"

	defaultWSPingInterval          = 25 * time.Second
	defaultWSPongTimeout           = 10 * time.Second
	defaultWSWriteTimeout          = 10 * time.Second
	defaultWSReconnectInitialDelay = 1 * time.Second
	defaultWSReconnectMaxDelay     = 30 * time.Second
	defaultWSMaxCandlesPerSeries   = 500
	defaultWSStaleThreshold        = 60 * time.Second
)

// WSChannel names used in Hyperliquid WebSocket subscriptions and envelopes.
const (
	WSChannelAllMids        = "allMids"
	WSChannelCandle         = "candle"
	WSChannelL2Book         = "l2Book"
	WSChannelTrades         = "trades"
	WSChannelActiveAssetCtx = "activeAssetCtx"
	WSChannelPong           = "pong"
	WSChannelSubResponse    = "subscriptionResponse"
	WSChannelError          = "error"
)

// WSSubscription describes a Hyperliquid WebSocket channel subscription.
type WSSubscription struct {
	Type     string `json:"type"`
	Coin     string `json:"coin,omitempty"`
	Interval string `json:"interval,omitempty"`
	Dex      string `json:"dex,omitempty"`
	NSigFigs *int   `json:"nSigFigs,omitempty"`
	Mantissa *int   `json:"mantissa,omitempty"`
}

// key returns a canonical map key for deduplicating subscriptions.
func (s WSSubscription) key() string {
	nSig := ""
	if s.NSigFigs != nil {
		nSig = strconv.Itoa(*s.NSigFigs)
	}
	mant := ""
	if s.Mantissa != nil {
		mant = strconv.Itoa(*s.Mantissa)
	}
	return s.Type + "|" + s.Coin + "|" + s.Interval + "|" + s.Dex + "|" + nSig + "|" + mant
}

// WSRequest is an outbound control message sent to Hyperliquid WebSocket.
type WSRequest struct {
	Method       string          `json:"method"`
	Subscription *WSSubscription `json:"subscription,omitempty"`
}

// WSEnvelope is the top-level inbound message from Hyperliquid WebSocket.
type WSEnvelope struct {
	Channel string          `json:"channel"`
	Data    json.RawMessage `json:"data"`
}

// WSAllMidsData holds the mid-price snapshot map pushed on the allMids channel.
type WSAllMidsData struct {
	Mids map[string]string `json:"mids"`
}

// WSL2Level represents one price level in a Hyperliquid L2 order book snapshot.
type WSL2Level struct {
	Px string `json:"px"` // Price
	Sz string `json:"sz"` // Aggregate size
	N  int    `json:"n"`  // Number of resting orders
}

// Price parses Px as float64.
func (l WSL2Level) Price() (float64, error) {
	return strconv.ParseFloat(l.Px, 64)
}

// Size parses Sz as float64.
func (l WSL2Level) Size() (float64, error) {
	return strconv.ParseFloat(l.Sz, 64)
}

// WSL2BookData represents a Hyperliquid L2 order book update.
// Levels[0] contains bids (highest price first) and Levels[1] contains asks (lowest price first).
type WSL2BookData struct {
	Coin   string         `json:"coin"`
	Time   int64          `json:"time"`
	Levels [2][]WSL2Level `json:"levels"`
}

// BestBid returns the best bid price and true if available.
func (b *WSL2BookData) BestBid() (float64, bool) {
	if b == nil || len(b.Levels[0]) == 0 {
		return 0, false
	}
	px, err := b.Levels[0][0].Price()
	if err != nil || px <= 0 {
		return 0, false
	}
	return px, true
}

// BestAsk returns the best ask price and true if available.
func (b *WSL2BookData) BestAsk() (float64, bool) {
	if b == nil || len(b.Levels[1]) == 0 {
		return 0, false
	}
	px, err := b.Levels[1][0].Price()
	if err != nil || px <= 0 {
		return 0, false
	}
	return px, true
}

// MidPrice returns (bestBid + bestAsk) / 2 when both sides are populated.
func (b *WSL2BookData) MidPrice() (float64, bool) {
	bid, okBid := b.BestBid()
	ask, okAsk := b.BestAsk()
	if !okBid || !okAsk {
		return 0, false
	}
	return (bid + ask) / 2.0, true
}

// SpreadBps returns the bid-ask spread in basis points relative to mid price.
func (b *WSL2BookData) SpreadBps() (float64, bool) {
	bid, okBid := b.BestBid()
	ask, okAsk := b.BestAsk()
	if !okBid || !okAsk || ask < bid {
		return 0, false
	}
	mid := (bid + ask) / 2.0
	if mid <= 0 {
		return 0, false
	}
	return ((ask - bid) / mid) * 10000.0, true
}

// WSTrade represents a single public trade pushed on the trades channel.
type WSTrade struct {
	Coin string `json:"coin"`
	Side string `json:"side"` // "B" (buy) or "A" (sell/ask)
	Px   string `json:"px"`
	Sz   string `json:"sz"`
	Time int64  `json:"time"`
	Hash string `json:"hash"`
	Tid  int64  `json:"tid"`
}

// WSAssetCtx contains real-time perpetual market context fields from activeAssetCtx.
type WSAssetCtx struct {
	Funding      string `json:"funding"`
	OpenInterest string `json:"openInterest"`
	PrevDayPx    string `json:"prevDayPx"`
	DayNtlVlm    string `json:"dayNtlVlm"`
	Premium      string `json:"premium"`
	OraclePx     string `json:"oraclePx"`
	MarkPx       string `json:"markPx"`
	MidPx        string `json:"midPx"`
}

// WSActiveAssetCtx represents an activeAssetCtx channel update.
type WSActiveAssetCtx struct {
	Coin string     `json:"coin"`
	Ctx  WSAssetCtx `json:"ctx"`
}

// FundingRateFloat parses the hourly funding rate as float64.
func (a *WSActiveAssetCtx) FundingRateFloat() (float64, error) {
	if a == nil {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(a.Ctx.Funding, 64)
}

// OpenInterestFloat parses open interest as float64.
func (a *WSActiveAssetCtx) OpenInterestFloat() (float64, error) {
	if a == nil {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(a.Ctx.OpenInterest, 64)
}

// MarkPriceFloat parses mark price as float64.
func (a *WSActiveAssetCtx) MarkPriceFloat() (float64, error) {
	if a == nil {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseFloat(a.Ctx.MarkPx, 64)
}

// WSConfig configures a Hyperliquid WebSocket client.
type WSConfig struct {
	URL                   string
	PingInterval          time.Duration
	PongTimeout           time.Duration
	WriteTimeout          time.Duration
	ReconnectInitialDelay time.Duration
	ReconnectMaxDelay     time.Duration
	MaxCandlesPerSeries   int
	StaleThreshold        time.Duration
	Dialer                *websocket.Dialer

	OnConnect    func()
	OnDisconnect func(err error)
	OnError      func(err error)
}

func (c WSConfig) withDefaults() WSConfig {
	if c.URL == "" {
		c.URL = MainnetWSURL
	}
	if c.PingInterval <= 0 {
		c.PingInterval = defaultWSPingInterval
	}
	if c.PongTimeout <= 0 {
		c.PongTimeout = defaultWSPongTimeout
	}
	if c.WriteTimeout <= 0 {
		c.WriteTimeout = defaultWSWriteTimeout
	}
	if c.ReconnectInitialDelay <= 0 {
		c.ReconnectInitialDelay = defaultWSReconnectInitialDelay
	}
	if c.ReconnectMaxDelay <= 0 {
		c.ReconnectMaxDelay = defaultWSReconnectMaxDelay
	}
	if c.ReconnectMaxDelay < c.ReconnectInitialDelay {
		c.ReconnectMaxDelay = c.ReconnectInitialDelay
	}
	if c.MaxCandlesPerSeries <= 0 {
		c.MaxCandlesPerSeries = defaultWSMaxCandlesPerSeries
	}
	if c.StaleThreshold <= 0 {
		c.StaleThreshold = defaultWSStaleThreshold
	}
	if c.Dialer == nil {
		c.Dialer = websocket.DefaultDialer
	}
	return c
}

// WSStats holds point-in-time runtime telemetry for a WSClient.
type WSStats struct {
	Connected           bool
	ReconnectCount      int64
	MessagesReceived    int64
	LastMessageAt       time.Time
	ActiveSubscriptions int
}
