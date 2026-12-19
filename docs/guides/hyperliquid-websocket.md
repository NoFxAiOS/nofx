# Hyperliquid Real-Time WebSocket Market Data Stream

NOFX includes a thread-safe, auto-reconnecting Go WebSocket client for Hyperliquid's public market data streams (`provider/hyperliquid`) with transparent opt-in caching in the `market` package.

## Supported Channels

| Channel | Helper Method | Cache Accessor | Notes |
|---|---|---|---|
| `allMids` | `SubscribeAllMids(dex)` | `GetMid(coin)` | Default perp dex (`""`) or XYZ dex (`hyperliquid.XYZDex`) |
| `candle` | `SubscribeCandle(coin, interval)` | `GetCandles(coin, interval, limit)` | Merges live forming bars in place and rolls over chronologically |
| `l2Book` | `SubscribeL2Book(coin)` | `GetL2Book(coin)` | Helpers: `BestBid()`, `BestAsk()`, `MidPrice()`, `SpreadBps()` |
| `trades` | `SubscribeTrades(coin)` | `OnTrade(fn)` | Real-time public trade prints |
| `activeAssetCtx` | `SubscribeActiveAssetCtx(coin)` | `GetAssetCtx(coin)` | Real-time funding rate, open interest, mark/oracle prices |

All coin helpers automatically normalize symbols via `FormatCoinForAPI` (for example, `BTCUSDT` -> `BTC` and `TSLA` -> `xyz:TSLA`), and candle intervals normalize via `MapTimeframe`.

## Quickstart

```go
package main

import (
	"context"
	"log"
	"nofx/market"
	"nofx/provider/hyperliquid"
)

func main() {
	ws := hyperliquid.NewMainnetWSClient()
	ws.OnCandle(func(c hyperliquid.Candle) {
		log.Printf("candle %s %s close=%s", c.Symbol, c.Interval, c.Close)
	})

	_ = ws.SubscribeAllMids("")
	_ = ws.SubscribeCandle("BTCUSDT", "5m")
	_ = ws.SubscribeL2Book("BTCUSDT")

	if err := ws.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
	defer ws.Close()

	// Attach to the market package so Hyperliquid kline fetches prefer fresh
	// WebSocket data and automatically fall back to REST when cold or stale.
	market.SetHyperliquidWSClient(ws)
}
```

## Reliability Guarantees

- **Serialized Writes**: All outbound JSON frames (`subscribe`, `unsubscribe`, `ping`) are mutex-serialized with write deadlines.
- **Heartbeat & Dead-Peer Detection**: Sends Hyperliquid application-level `{"method":"ping"}` frames on `PingInterval` (default 25s) and enforces a read deadline of `PingInterval + PongTimeout`.
- **Automatic Reconnect & Re-subscribe**: Reconnects with exponential backoff and jitter (`1s` up to `30s`) and replays every active subscription upon reconnect.
- **Staleness Protection & REST Fallback**: `market.getKlinesFromHyperliquid` only serves cached WebSocket candles when the connection is live, the series has at least `limit` bars, and `ws.IsFresh(updatedAt)` holds; otherwise it falls back to Hyperliquid REST and seeds the rolling WebSocket buffer.
