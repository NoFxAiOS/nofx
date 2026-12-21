# Gate.io API Setup Guide

This guide explains how to create and configure Gate.io API keys for use with NOFX.

## Create API Key

1. Log in to your [Gate.io account](https://www.gate.io/)
2. Open **API Management** (API v4 keys) from your profile menu
3. Click **Create API Key**
4. Set permissions and, optionally, an IP whitelist
5. Complete verification and name your API key (e.g., "NOFX Trading")

## Configure API Permissions

Enable the following permissions:

- ✅ **Read** - Required
- ✅ **Trade** - Required for trading
- ❌ **Withdraw** - Keep disabled for security

## IP Whitelist (Recommended)

For enhanced security:

1. Click **Edit** on your API key
2. Enable **IP Whitelist**
3. Add your server's IP address
4. Save changes

## Save Your Keys

After creation, you'll have:
- **API Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`


Gate.io does **not** use a passphrase - API Key + Secret Key only.

⚠️ **Important**: Save the Secret Key immediately - it's only shown in full at creation!

## Configure in NOFX

Add your API credentials through the NOFX web interface:

1. Open NOFX dashboard (http://localhost:3000)
2. Go to **Exchange Configuration**
3. Enable **Gate.io**
4. Enter:
   - **API Key**
   - **Secret Key**
5. Save configuration

## Troubleshooting

| Error | Solution |
|-------|----------|
| `Invalid API key` | Check if API key is correct |
| `Invalid signature` | Check if Secret key is correct |
| `IP not whitelisted` | Add your IP to whitelist or disable IP restriction |
| `Permission denied` | Enable Trade permission in API settings |

## Security Best Practices

- Never share your API keys or passphrase
- Use IP whitelisting
- Don't enable withdrawal permissions
- Create separate API keys for different applications
- Regularly rotate your API keys
