# Binance API Setup Guide

This guide explains how to create and configure Binance API keys for use with NOFX.

## Create API Key

1. Log in to your [Binance account](https://www.binance.com)
2. Go to **Account** → **API Management**
3. Click **Create API**
4. Select **System Generated** API key type
5. Complete 2FA verification
6. Name your API key (e.g., "NOFX Trading")

## Configure API Permissions

Enable the following permissions:

- ✅ **Enable Reading** - Required
- ✅ **Enable Futures** - Required for trading
- ❌ **Enable Withdrawals** - Keep disabled for security

## IP Whitelist (Recommended)

For enhanced security:

1. Click **Edit restrictions**
2. Select **Restrict access to trusted IPs only**
3. Add your server's IP address
4. Save changes

## Save Your Keys

After creation, you'll see:
- **API Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **Important**: Save the Secret Key immediately - it's only shown once!

## Configure in NOFX

Add your API credentials through the NOFX web interface:

1. Open NOFX dashboard (http://localhost:3000)
2. Go to **Exchange Configuration**
3. Enable **Binance**
4. Enter your API Key and Secret Key
5. Save configuration

## Troubleshooting

| Error | Solution |
|-------|----------|
| `Invalid API-key` | Check if API key is correct |
| `Signature verification failed` | Check if Secret key is correct |
| `IP not whitelisted` | Add your IP to whitelist or disable IP restriction |
| `Futures not enabled` | Enable Futures permission in API settings |

## Security Best Practices

- Never share your API keys
- Use IP whitelisting
- Don't enable withdrawal permissions
- Create separate API keys for different applications
- Regularly rotate your API keys

# Binance API 设置指南 (zh-CN)

本指南介绍了如何为 NOFX 创建和配置 Binance API 密钥。

## 创建 API 密钥

1. 登录您的 [Binance 账户](https://www.binance.com)
2. 进入 **账户 (Account)** → **API 管理 (API Management)**
3. 点击 **创建 API (Create API)**
4. 选择 **系统生成 (System Generated)** 的 API 密钥类型
5. 完成双重身份验证 (2FA)
6. 为您的 API 密钥命名 (例如 "NOFX Trading")

## 配置 API 权限

启用以下权限：

- ✅ **启用读取 (Enable Reading)** - 必需
- ✅ **启用合约 (Enable Futures)** - 交易必需
- ❌ **启用提现 (Enable Withdrawals)** - 出于安全考虑，请保持禁用

## IP 白名单 (推荐)

为了增强安全性：

1. 点击 **编辑限制 (Edit restrictions)**
2. 选择 **仅限受信任 IP 的访问限制 (Restrict access to trusted IPs only)**
3. 添加您服务器的 IP 地址
4. 保存更改

## 保存您的密钥

创建后，您将看到：
- **API Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **重要**: 请立即保存 Secret Key - 它只会在创建时显示一次！

## 在 NOFX 中配置

通过 NOFX Web 界面添加您的 API 凭据：

1. 打开 NOFX 面板 (http://localhost:3000)
2. 进入 **交易所配置 (Exchange Configuration)**
3. 启用 **Binance**
4. 输入您的 API Key 和 Secret Key
5. 保存配置

## 故障排除

| 错误 | 解决方案 |
|-------|----------|
| `Invalid API-key` | 检查 API 密钥是否正确 |
| `Signature verification failed` | 检查 Secret 密钥是否正确 |
| `IP not whitelisted` | 将您的 IP 添加到白名单或禁用 IP 限制 |
| `Futures not enabled` | 在 API 设置中启用合约权限 |

## 安全最佳实践

- 严禁分享您的 API 密钥
- 使用 IP 白名单
- 不要启用提现权限
- 为不同的应用程序创建独立的 API 密钥
- 定期轮换您的 API 密钥
