# CryptoMaster API Reference

## Overview

### Basic info
- **Base URL**: `https://nofxos.ai`
- **Response format**: JSON
- **Cache time**: 15 seconds (all data endpoints)
- **Rate limit**: max 30 requests per second per IP

### Authentication
All data endpoints require authentication; two methods are supported:

#### Method 1: Query parameter (recommended)
```
GET /api/ai500/list?auth=your_api_key
```

#### Method 2: Authorization header
```
GET /api/ai500/list
Authorization: Bearer ***
```

### Response format

**Success response:**
```json
{
  "success": true,
  "data": { ... }
}
```

**Error response:**
```json
{
  "success": false,
  "error": "error message"
}
```

---

## Important: numeric format notes

### Percentage field formats

Different endpoints use different formats for percentage fields; note the difference:

| Field | Format | Example | Note |
|--------|------|------|------|
| `price_delta` (gain/loss ranking / coin detail) | **fraction** | `0.05` = 5% | multiply by 100 to get a percentage |
| `oi_delta_percent` | **already ×100** | `5.0` = 5% | use directly, no conversion |
| `price_delta_percent` (OI endpoints) | **already ×100** | `5.0` = 5% | use directly, no conversion |
| `increase_percent` (AI500) | **already ×100** | `7.14` = 7.14% | use directly, no conversion |

### Money fields

| Field | Unit | Note |
|--------|------|------|
| `oi_delta_value` | USDT | change in position value |
| `amount` / `future_flow` / `spot_flow` | USDT | money flow |
| `price` | USDT | current price |

### Open-interest fields

| Field | Unit | Note |
|--------|------|------|
| `oi_delta` | contracts/units | change in open interest |
| `current_oi` / `oi` | contracts/units | current open interest |
| `net_long` / `net_short` | contracts/units | net long / short positions |

---

## Duration parameter

Values supported by the `duration` parameter on all endpoints:

| Value | Note |
|--------|------|
| `1m` | 1 minute |
| `5m` | 5 minutes |
| `15m` | 15 minutes |
| `30m` | 30 minutes |
| `1h` | 1 hour (default) |
| `4h` | 4 hours |
| `8h` | 8 hours |
| `12h` | 12 hours |
| `24h` / `1d` | 24 hours (both spellings work) |
| `2d` | 2 days |
| `3d` | 3 days |
| `5d` | 5 days |
| `7d` | 7 days |

---

## 1. AI500 smart scoring endpoints

AI500 is a multi-factor quantitative scoring system used to filter coins with upside potential.

### 1.1 Get the AI500 recommended coin list

Get the list of quality coins that passed strict filtering.

**Request**
```
GET /api/ai500/list
```

**Filter conditions**
- AI score > 70
- Binance OI position value > 15M USDT
- current price > listing start price (only coins still rising)
- money not continuously flowing out (1h/4h/12h/24h must not all be negative)

**Response example**
```json
{
  "success": true,
  "data": {
    "count": 5,
    "coins": [
      {
        "pair": "BTCUSDT",
        "score": 85.234,
        "start_time": 1704067200,
        "start_price": 42000.5,
        "last_score": 83.5,
        "max_score": 87.2,
        "max_price": 45000.0,
        "increase_percent": 7.14
      }
    ]
  }
}
```

**Field notes**
| Field | Type | Note |
|------|------|------|
| `pair` | string | trading pair name, e.g. BTCUSDT |
| `score` | float | current AI score (0-100) |
| `start_time` | int64 | listing timestamp (Unix seconds) |
| `start_price` | float | price at listing (USDT) |
| `last_score` | float | last recorded score |
| `max_score` | float | highest score while listed |
| `max_price` | float | highest price while listed (USDT) |
| `increase_percent` | float | max gain percent (**already ×100**, 7.14 = 7.14%) |

---

### 1.2 Get AI500 info for a single coin

**Request**
```
GET /api/ai500/:symbol
```

**Path parameters**
| Param | Type | Required | Note |
|------|------|------|------|
| `symbol` | string | yes | coin symbol, `BTCUSDT` or `BTC` format |

**Example**
```
GET /api/ai500/BTC
GET /api/ai500/ETHUSDT
```

**Response example**
```json
{
  "success": true,
  "data": {
    "info": {
      "pair": "BTCUSDT",
      "score": 85.234,
      "start_time": 1704067200,
      "start_price": 42000.5,
      "last_score": 83.5,
      "max_score": 87.2,
      "max_price": 45000.0,
      "increase_percent": 7.14
    },
    "current_price": 44500.0,
    "score": 85.234
  }
}
```

---

### 1.3 Get AI500 statistics

Get overall AI500 statistics.

**Request**
```
GET /api/ai500/stats
```

**Response example**
```json
{
  "success": true,
  "data": {
    "statistics": {
      "total_count": 50,
      "average_score": 72.5,
      "max_score": 95.2,
      "min_score": 55.3,
      "average_increase": 12.5
    },
    "top_coins": [...],
    "bottom_coins": [...]
  }
}
```

---

## 2. Open interest (OI) ranking endpoints

Monitor contract open-interest changes per coin to judge market money direction.

### 2.1 Get the OI increase ranking

Returns the ranking of coins with the largest position-value increase.

**Request**
```
GET /api/oi/top-ranking
```

**Query parameters**
| Param | Type | Default | Note |
|------|------|--------|------|
| `limit` | int | 20 | number returned, max 100 |
| `duration` | string | `1h` | time range, see [duration parameter](#duration-parameter) |

**Example**
```
GET /api/oi/top-ranking?limit=50&duration=4h
```

**Response example**
```json
{
  "success": true,
  "data": {
    "count": 20,
    "exchange": "binance",
    "time_range": "4 hours",
    "time_range_param": "4h",
    "rank_type": "top",
    "limit": 50,
    "positions": [
      {
        "rank": 1,
        "symbol": "BTCUSDT",
        "price": 44500.0,
        "oi_delta": 1500.5,
        "oi_delta_value": 65000000,
        "oi_delta_percent": 2.5,
        "current_oi": 62000,
        "price_delta_percent": 1.2,
        "net_long": 35000,
        "net_short": 27000
      }
    ]
  }
}
```

**Field notes**
| Field | Type | Format | Note |
|------|------|------|------|
| `rank` | int | - | rank |
| `symbol` | string | - | trading pair name |
| `price` | float | USDT | current price |
| `oi_delta` | float | contracts/units | open-interest change |
| `oi_delta_value` | float | USDT | position-value change (**sort key**) |
| `oi_delta_percent` | float | **already ×100** | open-interest change percent, 2.5 = 2.5% |
| `current_oi` | float | contracts/units | current open interest |
| `price_delta_percent` | float | **already ×100** | price change percent, 1.2 = 1.2% |
| `net_long` | float | contracts/units | net long positions |
| `net_short` | float | contracts/units | net short positions |

---

### 2.2 Get the OI decrease ranking

Returns the ranking of coins with the largest position-value decrease.

**Request**
```
GET /api/oi/low-ranking
```

**Query parameters**
Same as [OI increase ranking](#21-get-the-oi-increase-ranking)

**Example**
```
GET /api/oi/low-ranking?limit=30&duration=24h
```

---

### 2.3 Get OI Top20 (backward compatibility)

**Request**
```
GET /api/oi/top
```

Fixed Top20 of OI increase within 1 hour, for backward compatibility.

---

## 3. Money flow (NetFlow) ranking endpoints

Monitor money direction of institutions and retail.

### 3.1 Get the money inflow ranking

**Request**
```
GET /api/netflow/top-ranking
```

**Query parameters**
| Param | Type | Default | Note |
|------|------|--------|------|
| `limit` | int | 20 | number returned, max 100 |
| `duration` | string | `1h` | time range, see [duration parameter](#duration-parameter) |
| `type` | string | `institution` | money type: `institution`, `personal` |
| `trade` | string | `future` | trade type: `future` (contract), `spot` |

**Example**
```
GET /api/netflow/top-ranking?limit=30&duration=4h&type=institution&trade=future
```

**Response example**
```json
{
  "success": true,
  "data": {
    "count": 30,
    "type": "institution",
    "trade": "future",
    "time_range": "4h",
    "rank_type": "top",
    "limit": 30,
    "netflows": [
      {
        "rank": 1,
        "symbol": "BTCUSDT",
        "amount": 15000000.5,
        "price": 44500.0
      }
    ]
  }
}
```

**Field notes**
| Field | Type | Format | Note |
|------|------|------|------|
| `rank` | int | - | rank |
| `symbol` | string | - | trading pair name |
| `amount` | float | USDT | money flow, **positive = inflow, negative = outflow** |
| `price` | float | USDT | current price |

---

### 3.2 Get the money outflow ranking

**Request**
```
GET /api/netflow/low-ranking
```

**Query parameters**
Same as [money inflow ranking](#31-get-the-money-inflow-ranking)

**Example**
```
GET /api/netflow/low-ranking?limit=20&duration=1h&type=personal&trade=spot
```

---

### 3.3 Get money inflow Top20 (backward compatibility)

**Request**
```
GET /api/netflow/top
```

Fixed Top20 of institution contract inflow within 1 hour.

---

## 4. Gain/loss ranking endpoints

### 4.1 Get the gain/loss ranking

Returns both the gain ranking (top) and loss ranking (low), with multiple time frames at once.

**Request**
```
GET /api/price/ranking
```

**Query parameters**
| Param | Type | Default | Note |
|------|------|--------|------|
| `duration` | string | `1h` | time range, comma-separated multi: `1h,4h,24h` |
| `limit` | int | 20 | per list, max 100 |
| `exchange` | string | `binance` | exchange |

**Example**
```
GET /api/price/ranking?duration=1h,4h,24h&limit=20
```

**Response example**
```json
{
  "success": true,
  "data": {
    "durations": ["1h", "4h", "24h"],
    "limit": 20,
    "data": {
      "1h": {
        "top": [
          {
            "pair": "MOGUSDT",
            "symbol": "MOG",
            "price_delta": 0.0723,
            "price": 0.00123,
            "future_flow": 201500,
            "spot_flow": 0,
            "oi": 15000000,
            "oi_delta": 500000,
            "oi_delta_value": 615
          }
        ],
        "low": [
          {
            "pair": "XYZUSDT",
            "symbol": "XYZ",
            "price_delta": -0.0512,
            "price": 1.234,
            "future_flow": -50000,
            "spot_flow": -10000,
            "oi": 8000000,
            "oi_delta": -200000,
            "oi_delta_value": -246800
          }
        ]
      },
      "4h": { ... },
      "24h": { ... }
    }
  }
}
```

**Field notes**
| Field | Type | Format | Note |
|------|------|------|------|
| `pair` | string | - | full trading pair name, e.g. BTCUSDT |
| `symbol` | string | - | coin symbol without USDT, e.g. BTC |
| `price_delta` | float | **fraction** | price change ratio, **0.0723 = 7.23%** (×100 to display) |
| `price` | float | USDT | current price |
| `future_flow` | float | USDT | contract money flow, positive = inflow |
| `spot_flow` | float | USDT | spot money flow, positive = inflow |
| `oi` | float | contracts/units | current open interest |
| `oi_delta` | float | contracts/units | open-interest change |
| `oi_delta_value` | float | USDT | open-interest change value |

> **Note**: `price_delta` uses the fraction format, unlike `price_delta_percent` on OI endpoints!

---

## 5. Coin detail endpoints

### 5.1 Get full data for a single coin

Get all statistics for a given coin in one call.

**Request**
```
GET /api/coin/:symbol
```

**Path parameters**
| Param | Type | Required | Note |
|------|------|------|------|
| `symbol` | string | yes | coin symbol, `BTC` or `BTCUSDT` format |

**Query parameters**
| Param | Type | Default | Note |
|------|------|--------|------|
| `include` | string | `netflow,oi,price,ai500` | data types to include, comma-separated |

**include options**
| Value | Note |
|------|------|
| `netflow` | money flow data (institution/retail, contract/spot) |
| `oi` | open-interest data (Binance/Bybit) |
| `price` | price change data |
| `ai500` | AI500 score |

**Example**
```
GET /api/coin/BTC?include=netflow,oi,price,ai500
GET /api/coin/ETHUSDT?include=netflow,oi
```

**Response example**
```json
{
  "success": true,
  "data": {
    "symbol": "BTCUSDT",
    "price": 44500.0,
    "ai500": {
      "score": 85.234,
      "is_active": true,
      "start_time": 1704067200,
      "start_price": 42000.5,
      "increase_percent": 5.95
    },
    "netflow": {
      "institution": {
        "future": {
          "1m": 50000,
          "5m": 200000,
          "15m": 500000,
          "30m": 800000,
          "1h": 1500000,
          "4h": 5000000,
          "8h": 8000000,
          "12h": 10000000,
          "24h": 15000000,
          "2d": 25000000,
          "3d": 35000000,
          "5d": 50000000,
          "7d": 75000000
        },
        "spot": { ... }
      },
      "personal": {
        "future": { ... },
        "spot": { ... }
      }
    },
    "oi": {
      "binance": {
        "current_oi": 62000,
        "net_long": 35000,
        "net_short": 27000,
        "delta": {
          "1m": {
            "oi_delta": 50,
            "oi_delta_value": 2225000,
            "oi_delta_percent": 0.08
          },
          "5m": { ... },
          "1h": { ... },
          "4h": { ... },
          "24h": { ... }
        }
      },
      "bybit": { ... }
    },
    "price_change": {
      "1m": 0.001,
      "5m": 0.005,
      "15m": 0.008,
      "30m": 0.012,
      "1h": 0.015,
      "4h": 0.025,
      "8h": 0.035,
      "12h": 0.042,
      "24h": 0.055,
      "2d": 0.08,
      "3d": 0.12,
      "5d": 0.18,
      "7d": 0.25
    }
  }
}
```

**Field notes**

**price_change object**
| Field | Type | Format | Note |
|------|------|------|------|
| `{duration}` | float | **fraction** | price change ratio, **0.015 = 1.5%** (×100 to display) |

**netflow object**
| Path | Type | Format | Note |
|------|------|------|------|
| `institution.future.{duration}` | float | USDT | institution contract money flow |
| `institution.spot.{duration}` | float | USDT | institution spot money flow |
| `personal.future.{duration}` | float | USDT | retail contract money flow |
| `personal.spot.{duration}` | float | USDT | retail spot money flow |

**oi object**
| Path | Type | Format | Note |
|------|------|------|------|
| `binance.current_oi` | float | contracts/units | Binance current open interest |
| `binance.net_long` | float | contracts/units | Binance net long |
| `binance.net_short` | float | contracts/units | Binance net short |
| `binance.delta.{duration}.oi_delta` | float | contracts/units | open-interest change |
| `binance.delta.{duration}.oi_delta_value` | float | USDT | position-value change |
| `binance.delta.{duration}.oi_delta_percent` | float | **already ×100** | open-interest change percent, 0.08 = 0.08% |
| `bybit.*` | - | - | Bybit data, same structure |

**ai500 object**
| Field | Type | Format | Note |
|------|------|------|------|
| `score` | float | 0-100 | combined AI score |
| `is_active` | bool | - | whether it is an active high-score coin |
| `start_time` | int64 | Unix seconds | listing time |
| `start_price` | float | USDT | price at listing |
| `increase_percent` | float | **already ×100** | max gain, 5.95 = 5.95% |

---

## Error codes

| HTTP status | Note | Common cause |
|------------|------|----------|
| 200 | success | - |
| 400 | bad request params | wrong param format, missing required param |
| 401 | unauthorized | missing auth or invalid API key |
| 404 | not found | coin does not exist or is not tracked |
| 429 | too many requests | over the rate limit (30/s) |
| 500 | internal server error | server-side exception |

**Error response example**
```json
{
  "success": false,
  "error": "unauthorized"
}
```

---

## Usage examples

### cURL examples

```bash
# Method 1: query-parameter auth
curl "https://nofxos.ai/api/ai500/list?auth=your_api_key"

# Method 2: header auth
curl "https://nofxos.ai/api/ai500/list" \
  -H "Authorization: Bearer ***"

# 1-hour gain/loss ranking
curl "https://nofxos.ai/api/price/ranking?duration=1h&limit=20&auth=your_api_key"

# Multi-frame gain/loss ranking
curl "https://nofxos.ai/api/price/ranking?duration=1h,4h,24h&limit=10&auth=your_api_key"

# BTC detail
curl "https://nofxos.ai/api/coin/BTC?auth=your_api_key"

# Only BTC money flow and OI
curl "https://nofxos.ai/api/coin/BTC?include=netflow,oi&auth=your_api_key"

# 4-hour OI increase Top50
curl "https://nofxos.ai/api/oi/top-ranking?duration=4h&limit=50&auth=your_api_key"

# 24-hour OI decrease Top30
curl "https://nofxos.ai/api/oi/low-ranking?duration=24h&limit=30&auth=your_api_key"

# Institution contract inflow ranking
curl "https://nofxos.ai/api/netflow/top-ranking?type=institution&trade=future&duration=1h&auth=your_api_key"

# Retail spot outflow ranking
curl "https://nofxos.ai/api/netflow/low-ranking?type=personal&trade=spot&duration=4h&auth=your_api_key"
```

### Python examples

```python
import requests

BASE_URL = "https://nofxos.ai"
API_KEY = "your_api_key"

# Method 1: query-parameter auth
def get_with_query_auth(endpoint, params=None):
    if params is None:
        params = {}
    params["auth"] = API_KEY
    response = requests.get(f"{BASE_URL}{endpoint}", params=params)
    return response.json()

# Method 2: header auth
def get_with_header_auth(endpoint, params=None):
    headers = {"Authorization": f"Bearer {API_KEY}"}
    response = requests.get(f"{BASE_URL}{endpoint}", params=params, headers=headers)
    return response.json()

# AI500 list
def get_ai500_list():
    return get_with_query_auth("/api/ai500/list")

# Gain/loss ranking
def get_price_ranking(durations="1h,4h,24h", limit=20):
    return get_with_query_auth("/api/price/ranking", {
        "duration": durations,
        "limit": limit
    })

# Coin detail
def get_coin_stats(symbol, include="netflow,oi,price,ai500"):
    return get_with_query_auth(f"/api/coin/{symbol}", {
        "include": include
    })

# OI ranking
def get_oi_ranking(rank_type="top", duration="1h", limit=20):
    endpoint = f"/api/oi/{rank_type}-ranking"
    return get_with_query_auth(endpoint, {
        "duration": duration,
        "limit": limit
    })

# Money flow ranking
def get_netflow_ranking(rank_type="top", duration="1h", limit=20,
                        flow_type="institution", trade="future"):
    endpoint = f"/api/netflow/{rank_type}-ranking"
    return get_with_query_auth(endpoint, {
        "duration": duration,
        "limit": limit,
        "type": flow_type,
        "trade": trade
    })

# Usage
if __name__ == "__main__":
    ai500 = get_ai500_list()
    print(f"AI500 recommended coins: {ai500['data']['count']}")

    ranking = get_price_ranking("1h", 10)
    for coin in ranking['data']['data']['1h']['top'][:3]:
        # note: price_delta is a fraction, ×100
        pct = coin['price_delta'] * 100
        print(f"{coin['symbol']}: {pct:.2f}%")

    btc = get_coin_stats("BTC")
    # note: price_change is a fraction
    print(f"BTC 1h change: {btc['data']['price_change']['1h'] * 100:.2f}%")

    oi = get_oi_ranking("top", "4h", 20)
    for pos in oi['data']['positions'][:3]:
        # note: oi_delta_percent already ×100
        print(f"{pos['symbol']}: OI change {pos['oi_delta_percent']:.2f}%")
```

### JavaScript/TypeScript examples

```typescript
const BASE_URL = "https://nofxos.ai";
const API_KEY = "your_api_key";

// Generic request function
async function apiRequest<T>(endpoint: string, params: Record<string, any> = {}): Promise<T> {
    const url = new URL(`${BASE_URL}${endpoint}`);
    params.auth = API_KEY;
    Object.entries(params).forEach(([key, value]) => {
        url.searchParams.append(key, String(value));
    });

    const response = await fetch(url.toString());
    return response.json();
}

// Gain/loss ranking
interface PriceRankingItem {
    pair: string;
    symbol: string;
    price_delta: number;  // fraction format, 0.05 = 5%
    price: number;
    future_flow: number;
    spot_flow: number;
}

async function getPriceRanking(durations = "1h", limit = 20) {
    const data = await apiRequest<any>("/api/price/ranking", { duration: durations, limit });
    return data;
}

// Usage
async function main() {
    const ranking = await getPriceRanking("1h,4h", 10);

    for (const coin of ranking.data.data["1h"].top) {
        const pctChange = (coin.price_delta * 100).toFixed(2);
        console.log(`${coin.symbol}: ${pctChange}%`);
    }
}
```

---

## FAQ

### Q: Why do some percentage fields use different formats?

A: Historical reasons:
- **OI endpoints** `oi_delta_percent` and `price_delta_percent` are **already ×100** (5.0 = 5%)
- **Gain/loss ranking and coin detail** `price_delta` / `price_change` are **fractions** (0.05 = 5%)

Normalize on the frontend when displaying.

### Q: Which duration values are supported?

A: `1m`, `5m`, `15m`, `30m`, `1h`, `4h`, `8h`, `12h`, `24h` (or `1d`), `2d`, `3d`, `5d`, `7d`

### Q: How do I tell inflow from outflow?

A: For `amount`, `future_flow`, `spot_flow` and similar:
- **positive** = inflow
- **negative** = outflow

### Q: What is the API cache time?

A: All data endpoints cache for 15 seconds; identical requests within 15 seconds return cached data.

### Q: What is the rate limit?

A: Max 30 requests per second per IP; exceeding it returns 429.