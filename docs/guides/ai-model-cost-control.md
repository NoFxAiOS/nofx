# 💸 AI model & Claw402 cost control

This guide explains how NOFX pays for AI model calls, how to choose between a
**direct AI provider** and the **Claw402** route, and how to keep that spend
predictable. It is written for a user who is about to run live trading and wants
to avoid surprise bills.

> **Why read this before you trade.** NOFX separates the money that funds your
> *trades* from the money that funds your *model calls*. A healthy trading
> balance never pays for AI, and a healthy AI balance never pays for trades.
> Getting the two confused is the most common source of surprise costs.

---

## 1. The three balances to keep separate

NOFX uses three distinct pools of money. Each pays for a different thing, each
is checked in a different place, and a healthy balance in one does **not** let
the other two pay.

| # | Balance | What it pays for | Where it lives / is checked |
|---|---------|------------------|-----------------------------|
| 1 | **Exchange (trading) funds** | Order margin, funding, and PnL on the exchange | Your exchange account / agent wallet (e.g. Hyperliquid). Checked in the exchange UI or via the exchange API. |
| 2 | **Direct provider credits** | Model calls billed by a direct provider (DeepSeek, OpenAI, Anthropic, Qwen, Gemini, Grok, Kimi, MiniMax, or a custom endpoint) | Your account with that provider. Checked on the provider's billing/credits page. |
| 3 | **Claw402 prepaid balance** | Model calls routed through Claw402's x402 payment gateway | Base USDC in your Claw402 **fee wallet**. Checked in NOFX's wallet screen (balance is read from the Base USDC contract). |

**Key rule:** balance #1 (exchange) is *only* for trading. Balances #2 and #3
*only* pay for model calls. If you fund the fee wallet thinking it will cover
margin, or top up the exchange thinking it will cover model calls, one of them
runs dry.

Verified against the codebase: the Claw402 fee wallet is explicitly separate
from the Hyperliquid trading/agent wallet
([`docs/claw402-gasless-payment.md`](../claw402-gasless-payment.md)), and the
fee wallet's USDC balance is read from the Base USDC contract
(`wallet/usdc.go`, `USDCContractBase`).

---

## 2. Route decision table: direct provider vs Claw402

NOFX supports two ways to pay for AI calls:

- **Direct provider** — you bring your own API key for a provider and that
  provider bills you directly (`mcp/providers.go`).
- **Claw402** — you select the `claw402` provider, NOFX pays per call from a
  Base USDC fee wallet using the x402 `upto` scheme (`mcp/payment/claw402.go`).

| Factor | Direct provider | Claw402 |
|--------|-----------------|---------|
| Setup effort | Sign up with the provider, paste an API key | Fund a Base EVM wallet with USDC, add its private key as the `claw402` model |
| Payment method | Provider account / credit card / prepaid credits | Base USDC deducted from your fee wallet per call |
| Cost visibility | Provider billing dashboard; NOFX logs an estimated per-call price | Verified settlement amount is recorded per call; quotes carry a ceiling (see §4) |
| Model choice | Whatever that provider exposes (e.g. DeepSeek, OpenAI, Anthropic, Qwen, Gemini, Grok, Kimi, MiniMax) | A catalog of OpenAI, Anthropic, DeepSeek and Zhipu (GLM) models routed through the gateway |
| Main trade-off | No crypto wallet needed; you manage one provider account | No per-provider accounts or API keys; one USDC wallet pays for many models |
| Failure surface | Provider key invalid / credits empty / rate limits | Fee wallet out of USDC, gateway unreachable, or an unconfirmed settlement |

**Which should you pick?**

- Choose a **direct provider** if you already have credits there, want the
  provider's own billing, or want a provider not in the Claw402 catalog.
- Choose **Claw402** if you want to pay in crypto (USDC) from one wallet, switch
  across many frontier models without signing up to each, or use the Claw402
  signal/direction-board strategies that require the Claw402 route.

The default Claw402 model is `gpt-5.6` and the default gateway is
`https://claw402.ai` (`mcp/payment/claw402.go`, `DefaultClaw402Model`,
`DefaultClaw402URL`).

---

## 3. Claw402 setup walkthrough

1. **Create or import a fee wallet.** This is a Base EVM wallet. It must be
   funded with **Base USDC**, not ETH. Gas is sponsored by the gateway when it
   advertises the standard sponsorship extension — you do not top up ETH
   (`docs/claw402-gasless-payment.md`).
2. **Add it as a `claw402` model.** In NOFX, add an AI model with provider
   `claw402` and paste the wallet's **private key** into the API-key field. The
   key is stored encrypted (`store/ai_model.go`, `AIModel.APIKey`).
3. **Check the wallet and gateway.** NOFX derives the address from the private
   key, reads the current Base USDC balance, and pings
   `https://claw402.ai/health` (`api/handler_wallet.go`,
   `handleWalletValidate` / `checkClaw402Health`).
4. **Run the checks before relying on it for live trading:**
   - Wallet address derives correctly from your private key.
   - USDC balance shows a non-zero value you expect.
   - Claw402 health reports `ok` (not `unreachable` / `error`).
   - Your chosen model is present in the gateway catalog. Unknown/newer models
     are rejected rather than silently substituted
     (`docs/claw402-gasless-payment.md`).

> **Warning — one wallet per process.** Model calls that share a fee wallet are
> serialized within a single NOFX process. Sharing the same fee wallet across
> separate NOFX processes (or a browser) can race USDC's sequential permit
> nonce. Use separate fee wallets for separate processes
> (`docs/claw402-gasless-payment.md`).

---

## 4. Cost-control worksheet

NOFX records AI charges and can estimate spend, but the *estimates are not
receipts*. Use this worksheet to plan a ceiling, then verify actuals (§6).

| Field | Your value | How to get it |
|-------|-----------|---------------|
| Model | | The model you selected in NOFX |
| Price per call (estimate) | | NOFX's flat per-call estimate (`store/ai_charge.go`, `modelPrices`) or the token-based estimate (`ComputeUsageCost`) |
| Calls per day | | `1440 ÷ scan interval (minutes)`. Default scan interval is 15 min → ~96 cycles/day |
| Expected daily cost | | price per call × calls per day |
| Expected monthly cost | | daily × ~30 |
| Budget ceiling | | The USDC / credit amount you are willing to risk |
| Review cadence | | How often you will check actual spend (§6) |

**Worked example (Claw402, DeepSeek-class model):**

- Model: `deepseek-v4-flash`; flat per-call estimate ≈ **$0.003**.
- Scan interval: **15 minutes** → `1440 ÷ 15 = 96` calls/day.
- Daily estimate: `96 × $0.003 ≈ $0.29`.
- Monthly estimate: `$0.29 × 30 ≈ $8.64`.
- Ceiling: fund the fee wallet with **$10 USDC** and review weekly.

**Worked example (a frontier model is far more expensive):**

- Model: `gpt-6`; flat per-call estimate ≈ **$0.24**.
- Same 15-minute interval → `96 × $0.24 ≈ $23.04`/day, ≈ **$691/month**.

The gap between these two examples is the whole point: **model choice dominates
cost**, far more than scan interval. The flat per-call prices live in
`modelPrices` and the more granular token prices in `modelTokenPrices`
(`store/ai_charge.go`).

### Two useful tools already in the code

- **`EstimateRunway(usdcBalance, modelName, scanIntervalMinutes)`** returns a
  daily cost and how many days a USDC balance will last
  (`store/ai_charge.go`).
- **Per-call actuals.** For Claw402, NOFX records the *verified settlement*
  amount (not a reconstructed estimate) into the `ai_charges` table via
  `RecordWithCost` (`store/ai_charge.go`).

> ⚠️ **Needs developer confirmation:** I could not find a built-in
> **hard budget cap / auto-stop** setting (a "stop trading when today's AI spend
> exceeds X") in the configuration or trader code. Cost control today is
> *manual*: choose the model, choose the scan interval, fund a small wallet, and
> review. If an automatic spending cap exists in the UI, it is not reflected in
> the `config`/`store`/`trader` code I reviewed.

---

## 5. Failure modes

This section separates what is **verified** against the current code/docs from
what needs **developer confirmation**. Do not present guesses as fact.

### Verified behaviour

- **Fee wallet runs out of USDC.** The client checks the wallet's Base USDC
  balance against the live quote *before* sending any authorization, and returns
  an "insufficient funds" error stating the balance vs. the quoted ceiling; **no
  payment is submitted** (`mcp/payment/claw402.go`, `ErrInsufficientFunds`).
- **Fee wallet missing or no private key.** Paid data routing reports an error
  and fails closed rather than silently switching to another path
  (`provider/nofxos/client_resolve.go`).
- **Unknown/newer model requested.** The selector rejects it instead of silently
  charging for a different model (`docs/claw402-gasless-payment.md`).
- **RPC failure.** A balance/chain RPC error stops the call before submission;
  it is not treated as a zero balance
  (`wallet/usdc.go`, `provider/nofxos/payment_safety_test.go`).
- **Ambiguous settlement after a paid attempt.** An unconfirmed/ambiguous
  payment must be reconciled, not blindly re-signed. NOFX never assumes a
  successful signature equals a payment, and there is no automatic paid retry
  (`docs/claw402-gasless-payment.md`; outer retry disabled in
  `NewClaw402ClientWithOptions`).
- **Cost spike from a frontier model.** Long-context input or a more expensive
  model multiplies the per-call price (see `modelTokenPrices` long-context
  multipliers in `store/ai_charge.go`). This is a *configuration* spike, not a
  hidden fee.

### Needs developer confirmation

- Whether there is any UI surface for a **global daily/monthly AI spend limit**.
- The exact **per-call price ceiling** advertised by the live Claw402 gateway
  for each model (the code uses indicative token prices, not a live quote
  table).
- Whether the **exchange-side** wallet can ever be debited for data/model fees
  in any integration path (the Claw402 doc says the fee wallet is separate, but
  confirm for non-Claw402 direct-provider setups).

---

## 6. Cost-control checklist

Use this before and after you go live.

**Before going live**

- [ ] Confirm which of the three balances (§1) pays for what.
- [ ] Choose the cheapest model that meets your accuracy needs; compare
      `modelPrices` / `modelTokenPrices`.
- [ ] Set a conservative scan interval (the default is 15 minutes; longer =
      fewer calls).
- [ ] Fund only a **small** amount (a one- or two-week runway from §4), not a
      large balance.
- [ ] For Claw402: verify the derived address, a non-zero Base USDC balance, and
      `ok` gateway health (§3).
- [ ] Record your worksheet ceiling (§4) so you have a number to compare against.

**After configuration / on review**

- [ ] Check actual spend in the `ai_charges` records (NOFX stores per-call
      cost; `GetDailyCost` / `GetSummary` aggregate by period).
- [ ] For Claw402, confirm the recorded amount is the *verified settlement*, not
      an estimate.
- [ ] Compare actuals to your worksheet; if you are over the estimate, first
      check the model, then the scan interval, then long-context usage.
- [ ] Re-check the fee-wallet USDC balance before it is expected to run dry; top
      up only to the planned ceiling.

---

## Related docs

- [Claw402 gasless payment details](../claw402-gasless-payment.md)
- [User Guides index](README.md)
- [Getting Started](../getting-started/README.md)
- [Custom API providers](../getting-started/custom-api.en.md)
