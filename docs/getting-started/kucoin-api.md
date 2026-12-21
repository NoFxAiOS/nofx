# KuCoin API Setup Guide

This guide explains how to create and configure KuCoin API keys for use with NOFX.

## Create API Key

1. Log in to your [KuCoin account](https://www.kucoin.com/)
2. Open **API Management** (from your profile menu)
3. Click **Add API**
4. Set a passphrase (see below), enable the **Trade** permission, and keep **Withdraw** disabled
5. Optionally add an IP whitelist, then confirm and name your API key (e.g., "NOFX Trading")

## Configure API Permissions

Enable the following permissions:

- ✅ **Read** - Required
- ✅ **Trade** - Required for trading
- ❌ **Withdraw** - Keep disabled for security

## Passphrase

KuCoin requires a passphrase in addition to API Key and Secret. NOFX uses it to sign requests:

1. Create a strong passphrase during API creation
2. Save it securely - you'll need it for configuration in NOFX## IP Whitelist (Recommended)

For enhanced security:

1. Click **Edit** on your API key
2. Enable **IP Whitelist**
3. Add your server's IP address
4. Save changes

## Save Your Keys

After creation, you'll have:
- **API Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Passphrase**: Your created passphrase

⚠️ **Important**: Save the Secret Key immediately - it's only shown in full at creation!

## Configure in NOFX

Add your API credentials through the NOFX web interface:

1. Open NOFX dashboard (http://localhost:3000)
2. Go to **Exchange Configuration**
3. Enable **KuCoin**
4. Enter:
   - **API Key**
   - **Secret Key**
   - **Passphrase**
5. Save configuration

## Troubleshooting

| Error | Solution |
|-------|----------|
| `Invalid API key` | Check if API key is correct |
| `Invalid signature` / `Invalid passphrase` | Check if Secret key and Passphrase are correct |
| `IP not whitelisted` | Add your IP to whitelist or disable IP restriction |
| `Permission denied` | Enable Trade permission in API settings |

## Security Best Practices

- Never share your API keys or passphrase
- Use IP whitelisting
- Don't enable withdrawal permissions
- Create separate API keys for different applications
- Regularly rotate your API keys
