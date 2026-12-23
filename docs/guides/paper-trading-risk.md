# Paper Trading & Risk Limits Guide

This guide walks a new NOFX user through running the system safely before real
money is at stake: paper/demo mode, risk limits, emergency stop, and a
pre-live checklist.

## Why paper trade first

Autopilot places real orders on the exchange you configure. Before trusting a
strategy with funds, run it on paper so you can observe decisions, fills and
drawdowns without risking capital. Paper mode uses the same market data and the
same strategy code path; only the execution target differs.

## Enabling paper / demo mode

1. Open the NOFX dashboard (default `http://127.0.0.1:3000`).
2. Go to **Config** and connect your exchange account. In paper mode the
   account is used for market data only — no order is sent.
3. Create a trader in **Strategy**, choose your model and strategy, and leave
   the execution mode on paper/demo.
4. Start the trader. The **Dashboard** shows positions, equity curve and the
   decision history exactly as a live run would.

Paper runs accumulate a decision history you can review with `/review`-style
traces in the Dashboard; use it to compare strategy variants before committing
funds.

## Risk limits

Configure these before going live, and re-check them after every strategy edit:

- **Per-trade size.** Cap the notional of a single entry (position value or
  margin) so one bad signal cannot dominate the account.
- **Max open positions.** Limit how many traders/positions may run at once.
- **Daily loss cap.** Stop new entries after a fixed drawdown from the day's
  starting equity.
- **Leverage.** Keep leverage at the low end until the strategy has survived a
  full paper cycle; leverage multiplies both gains and the size of a wrong call.
- **Venue limits.** Respect exchange minimums, tick sizes and rate limits —
  they apply in live mode even when paper mode ignored them.

## Emergency stop

- Stopping Autopilot halts new decisions but does **not** close open positions;
  close them manually on the exchange if you want flat.
- For a hard stop, revoke or disable the exchange API key used by NOFX in the
  exchange's own dashboard — this cuts execution without waiting for NOFX.
- After any stop, reconcile positions and orders on the exchange before
  restarting; a stopped process leaves its positions open.

## Pre-live checklist

- [ ] Strategy ran at least one full paper cycle (days, not minutes).
- [ ] Per-trade size, max positions, daily loss cap and leverage set and saved.
- [ ] Exchange API key permissions limited to trading (no withdrawals).
- [ ] AI wallet funded with enough USDC on Base for model + data calls.
- [ ] Emergency stop path tested (key revoke or Autopilot stop).
- [ ] `.env` and `data/` backed up; upgrade path understood (`docker compose
      pull && docker compose up -d`, keeping `.env` and `data/`).
- [ ] You know where the decision history lives and review it after each run.

## See also

- [Getting started](getting-started/README.md)
- [Frontier and trade planning](../features/trade-planning.md)
- [FAQ](faq.en.md)