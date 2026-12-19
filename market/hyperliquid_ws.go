package market

import (
	"nofx/provider/hyperliquid"
	"strconv"
	"sync"
)

var (
	hlWSMu     sync.RWMutex
	hlWSClient *hyperliquid.WSClient
)

// SetHyperliquidWSClient attaches an optional real-time Hyperliquid WebSocket
// client used by market data fetches before falling back to REST.
// Pass nil to disable WebSocket caching and use REST exclusively.
func SetHyperliquidWSClient(client *hyperliquid.WSClient) {
	hlWSMu.Lock()
	hlWSClient = client
	hlWSMu.Unlock()
}

// GetHyperliquidWSClient returns the currently configured Hyperliquid WebSocket
// client, or nil if WebSocket caching is disabled.
func GetHyperliquidWSClient() *hyperliquid.WSClient {
	hlWSMu.RLock()
	client := hlWSClient
	hlWSMu.RUnlock()
	return client
}

// getKlinesFromHyperliquidCache returns cached real-time klines from the
// attached Hyperliquid WebSocket client when connected, fresh, and populated
// with at least limit bars. On a cache miss while connected, it ensures the
// (symbol, interval) candle stream is subscribed so subsequent calls can be
// served from the real-time stream.
func getKlinesFromHyperliquidCache(symbol, interval string, limit int) ([]Kline, bool) {
	ws := GetHyperliquidWSClient()
	if ws == nil || !ws.IsConnected() {
		return nil, false
	}

	candles, updatedAt, ok := ws.GetCandles(symbol, interval, limit)
	if ok && ws.IsFresh(updatedAt) && (limit <= 0 || len(candles) >= limit) {
		return hyperliquidCandlesToKlines(candles), true
	}

	// Best-effort subscribe so future ticks populate the real-time buffer.
	_ = ws.SubscribeCandle(symbol, interval)
	return nil, false
}

// seedHyperliquidWSCandles seeds the attached WebSocket client's rolling candle
// series with historical REST candles so live ticks merge seamlessly.
func seedHyperliquidWSCandles(symbol, interval string, candles []hyperliquid.Candle) {
	ws := GetHyperliquidWSClient()
	if ws == nil || len(candles) == 0 {
		return
	}
	ws.SeedCandles(symbol, interval, candles)
}

func hyperliquidCandlesToKlines(candles []hyperliquid.Candle) []Kline {
	klines := make([]Kline, len(candles))
	for i, c := range candles {
		open, _ := strconv.ParseFloat(c.Open, 64)
		high, _ := strconv.ParseFloat(c.High, 64)
		low, _ := strconv.ParseFloat(c.Low, 64)
		closePrice, _ := strconv.ParseFloat(c.Close, 64)
		volume, _ := strconv.ParseFloat(c.Volume, 64)

		klines[i] = Kline{
			OpenTime:  c.OpenTime,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     closePrice,
			Volume:    volume,
			CloseTime: c.CloseTime,
		}
	}
	return klines
}
