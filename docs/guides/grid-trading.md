# Grid Trading User Guide

**Language:** [English](grid-trading.md) | [中文](grid-trading.zh-CN.md)

Grid trading in NOFX splits a price range into levels and places orders
across them, buying lower and selling higher as price oscillates inside
the range. It also watches the market regime and can pause itself when
the market stops ranging and starts trending.

> ⚠️ **Risk disclaimer:** This guide is educational only and is not
> financial advice. Grid trading can lose money, especially in a strong
> trend that leaves the grid range. Test with small amounts (or testnet
> where available) before committing real funds, and never allocate
> money you cannot afford to lose.

---

## When grid trading fits — and when it doesn't

| Market condition | Grid behavior |
|---|---|
| Sideways / ranging, price bouncing between support and resistance | Best fit: levels fill repeatedly, each round trip captures the spacing |
| Slow drift inside a wide range | Works, but fills concentrate on one side; watch position build-up |
| Strong one-direction trend | Poor fit: price leaves the range, orders stop filling on one side and the open position rides the trend. The regime auto-pause (below) exists for this case |
| Very low volatility / illiquid symbol | Spacing may never be crossed; fees and funding can exceed gains |

---

## Setup walkthrough

1. Create a trader and choose the **grid trading** strategy type
   (`strategy_type: grid_trading`) in the trader configuration UI.
2. Pick the **symbol** you want to grid. Prefer liquid symbols with a
   history of ranging rather than one-way moves.
3. Set **total investment** (`total_investment`): the capital budget
   the grid may use. Start small while you learn how the parameters
   behave.
4. Set **leverage** (`leverage`, default `5`). Remember the effective
   leverage is further capped by the current market regime (see
   [Regime behavior](#market-regime-behavior)).
5. Set the price range, either manually with **upper/lower price**
   (`upper_price` / `lower_price`) or automatically with **ATR bounds**
   (`use_atr_bounds`, default on; `atr_multiplier`, default `2.0`).
6. Choose the **grid count** (`grid_count`, default `10`) and
   **distribution** (`distribution`, default `gaussian` — more capital
   allocated near the middle of the range).
7. Review the risk limits (next section), then start the trader.
   Monitor the first hours: check that levels are being placed and that
   the regime score looks sane for the current market.

---

## Parameter reference

Defaults below are the values shipped in `store/grid.go`
(`GridConfigModel`).

### Core parameters

| Parameter | Default | Meaning |
|---|---|---|
| `grid_count` | `10` | Number of price levels across the range. More levels = smaller spacing, more frequent but smaller fills |
| `total_investment` | — (required) | Total capital budget for the grid |
| `leverage` | `5` | Requested leverage; regime caps may lower the effective value |
| `upper_price` / `lower_price` | — | Manual range bounds (used when ATR bounds are off) |
| `use_atr_bounds` | `true` | Derive the range from ATR (volatility) instead of fixed prices |
| `atr_multiplier` | `2.0` | Range width as a multiple of ATR when ATR bounds are on |
| `distribution` | `gaussian` | How capital is weighted across levels; `gaussian` concentrates near the center |

### Risk controls

| Parameter | Default | What it triggers |
|---|---|---|
| `max_drawdown_pct` | `15` | Hard stop when drawdown from peak equity reaches this percentage |
| `stop_loss_pct` | `5` | Stop-loss threshold for the grid position, in percent |
| `daily_loss_limit_pct` | `10` | Stops trading for the day once the day's loss reaches this percentage |
| `max_position_size_pct` | `30` | Caps position size as a percentage of total investment |

These are guardrails, not guarantees: gaps, slippage, and exchange
outages can cause losses beyond a threshold before an order executes.
Set them to values you are genuinely willing to lose, not values you
hope never to hit.

### Order behavior

| Parameter | Default | Meaning |
|---|---|---|
| `order_refresh_sec` | `300` | How often resting grid orders are refreshed/reconciled |
| `use_maker_only` | `true` | Place post-only (maker) orders where the exchange supports it, avoiding taker fees |
| `slippage_toler_pct` | `0.1` | Maximum acceptable slippage, in percent, when an order must execute |

---

## Market-regime behavior

NOFX scores how "ranging" the market is and adjusts the grid
automatically:

| Parameter | Default | Meaning |
|---|---|---|
| `regime_check_interval` | `30` | Seconds between regime checks |
| `auto_pause_on_trend` | `true` | Pause the grid when the market turns trending |
| `min_ranging_score` | `60` | Minimum ranging score to keep the grid active |
| `trend_resume_threshold` | `70` | Ranging score required before a paused grid resumes |

The resume threshold is deliberately higher than the pause threshold
(hysteresis), so the grid does not flap on and off around a single
score. In plain terms: the market must look *clearly* ranging again
before trading restarts.

The regime also caps effective leverage and position size:

| Regime level | Leverage cap | Position cap (% of investment) |
|---|---|---|
| Narrow | `2` | `40` |
| Standard | `4` | `70` |
| Wide | `3` | `60` |
| Volatile | `2` | `40` |

So even if you configure `leverage: 5`, a narrow or volatile regime
runs the grid at lower effective leverage. This is intentional —
conditions where the grid is least reliable get the smallest exposure.

---

## Pausing and stopping safely

- **Pause** when you want the grid to stop placing new orders but keep
  its configuration, e.g. ahead of a major news event. Existing open
  orders/positions still need your attention; check them on the
  exchange after pausing.
- **Stop** the trader to end the grid. Before stopping, note the open
  position: stopping the strategy does not by itself close exchange
  positions. Close or hedge them manually if that is your intent, and
  cancel any resting orders the grid left behind.
- After any stop, verify on the exchange (not only in NOFX) that no
  unexpected orders or positions remain.

---

## Troubleshooting

**The grid paused by itself.**
Most likely the regime check: with `auto_pause_on_trend` on, a ranging
score below `min_ranging_score` (default `60`) pauses the grid. It
resumes only when the score reaches `trend_resume_threshold` (default
`70`). Check the current regime/score in the UI before overriding —
the pause usually means the market is trending, which is exactly when
grids lose.

**Orders are placed but never fill.**
The range may be too wide for current volatility, or the spacing too
large. Consider ATR bounds (`use_atr_bounds`) so the range tracks
volatility, or increase `grid_count` for tighter spacing. Also confirm
the symbol is liquid enough for maker orders to be reached.

**Price left the range and the position keeps growing.**
This is the classic grid failure mode in a trend. The risk controls
(`max_position_size_pct`, `max_drawdown_pct`, `stop_loss_pct`) bound
the damage but do not prevent it. Widening the range after the fact
adds exposure; pausing and reassessing is usually safer.

**Orders look stale or duplicated.**
Orders refresh every `order_refresh_sec` (default `300`s). If the
exchange view disagrees with NOFX for longer than a refresh cycle,
check exchange API connectivity and rate limits first, then restart
the trader if the state does not reconcile.

---

## Related documentation

- [Guides index](README.md)
- [FAQ (English)](faq.en.md)
- [Getting Started](../getting-started/README.md)
- [Prompt Writing Guide](../prompt-guide.md)
