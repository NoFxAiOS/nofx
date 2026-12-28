# Indodax API Setup Guide

This guide explains how to create and configure Indodax API keys for use with NOFX.

Indodax is Indonesia's largest crypto exchange. It is a **spot-only** exchange with pairs priced in Indonesian Rupiah (IDR) and USDT. NOFX connects to Indodax through its **Trade API V1** (`https://indodax.com/tapi`), so make sure you create a V1 key — a V2 key will not work with NOFX.

## Create API Key

The Trade API is only available on the Indodax website (not the mobile app).

1. Log in to your [Indodax account](https://indodax.com)
2. Go to **Menu** → **Trade API**, or open https://indodax.com/trade_api
3. Select **Trade API V1** (NOFX uses the V1 `/tapi` endpoint)
4. Enter a **Label** for the key (e.g., "NOFX Trading")
5. Select the permissions described below
6. Read and agree to the Terms & Conditions
7. Enter your SMS PIN or Google Authenticator PIN
8. Click **Activate Trade API**
9. Open the confirmation email from Indodax and click the confirmation link — the key is not active until you do

## Configure API Permissions

Enable the following permissions:

- ✅ **View / Enable Reading** — Required (balances, open orders, trade history)
- ✅ **Trade / Enable Spot Trading** — Required for trading (create and cancel orders)
- ❌ **Deposit & Withdraw** — Keep disabled. NOFX never needs to move funds out of your account, and a leaked key with withdrawal permission can drain it.

## IP Restriction (Recommended)

Indodax lets you bind a key to specific IP addresses. IP Permission is mandatory only when the withdrawal permission is enabled; for a View + Trade key it is optional but still recommended:

1. On the Trade API page, open your key's IP settings
2. Add your NOFX server's public IP address
3. Save and confirm

If your server's IP changes (for example, a home connection without a static IP), update the whitelist or leave the key unrestricted and rely on the disabled withdrawal permission for protection.

## Save Your Keys

After email confirmation, Indodax displays:

- **API Key**
- **Secret Key**

⚠️ **Important**: The Secret Key is shown only once. Save it immediately in a password manager — if you lose it, you must create a new key. Indodax needs only these two values; there is **no passphrase** (unlike OKX, Bitget, or KuCoin).

## Configure in NOFX

Add your API credentials through the NOFX web interface:

1. Open the NOFX dashboard (http://localhost:3000)
2. Go to **Exchange Configuration**
3. Enable **Indodax**
4. Enter your API Key and Secret Key
5. Save configuration

NOFX signs private requests with HMAC-SHA512 and an incrementing nonce, so no further setup is needed. If the balance loads in the dashboard, the connection works.

## Spot-Only Notes

- Indodax has no futures or margin. In NOFX, Indodax traders can only **buy and sell spot**; short selling, leverage, and margin mode are not supported and return an error if a strategy requests them.
- Pairs are quoted in IDR (for example `btc_idr`) or USDT. Make sure the trader's coin selection matches pairs that exist on Indodax.
- Each pair has minimum trade amounts (in both the coin and the quoted currency). Orders below the pair minimum are rejected by Indodax; fund the account with enough IDR/USDT for your configured position sizes.
- "Positions" on Indodax are simply your coin balances — closing a long sells the balance back to IDR/USDT.

## Troubleshooting

| Error | Solution |
|-------|----------|
| `failed to get account info` | Check the API Key is correct and the email confirmation was completed |
| Signature / `Sign not match` errors | Check the Secret Key is correct and was copied without extra spaces; keys are case-sensitive |
| Nonce errors | Usually a stale key state — recreate the key, or restart NOFX so its nonce counter resets |
| `short selling is not supported on Indodax` | Expected: Indodax is spot-only. Use a long-only strategy or a futures exchange for shorts |
| Order rejected for minimum amount | Increase the order size above the pair's minimum (see Spot-Only Notes) |
| Key works on the website but not in NOFX | You probably created a **V2** key. Create a **Trade API V1** key instead |
| IP-related rejection | Your server IP is not on the key's IP Permission list — add it or remove the restriction |

## Security Best Practices

- Never share your API keys or commit them to Git
- Keep the Deposit & Withdraw permission disabled
- Use IP restriction when your server has a static IP
- Create a separate API key for NOFX; don't reuse keys across applications
- Rotate keys periodically, and delete a key immediately if it may have leaked
- Enable 2FA (Google Authenticator) on your Indodax account
