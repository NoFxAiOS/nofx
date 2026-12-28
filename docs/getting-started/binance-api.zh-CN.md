# Binance API 设置指南

此指南说明如何创建和配置 Binance API 密钥以在 NOFX 中使用。

## 创建 API 密钥

1. 登录您的 [Binance 账户](https://www.binance.com)
2. 前往 **Account** → **API Management**
3. 点击 **Create API**
4. 选择 **System Generated** API 密钥类型
5. 完成 2FA 验证
6. 为您的 API 密钥命名（例如 “NOFX Trading”）

## 配置 API 权限

启用以下权限：

- ✅ **Enable Reading** - 必需
- ✅ **Enable Futures** - 交易所必需
- ❌ **Enable Withdrawals** - 为安全起见请保持禁用

## IP 白名单（推荐）

为了提升安全性：

1. 点击 **Edit restrictions**
2. 选择 **Restrict access to trusted IPs only**
3. 添加您服务器的 IP 地址
4. 保存更改

## 保存密钥

创建后，您将看到：
- **API Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **重要**：立即保存 Secret Key —— 只会显示一次！

## 在 NOFX 中配置

通过 NOFX 网页界面添加您的 API 凭证：

1. 打开 NOFX 仪表盘 (http://localhost:3000)
2. 前往 **Exchange Configuration**
3. 启用 **Binance**
4. 输入您的 API Key 和 Secret Key
5. 保存配置

## 故障排查

| Error | Solution |
|-------|----------|
| `Invalid API-key` | 检查 API Key 是否正确 |
| `Signature verification failed` | 检查 Secret Key 是否正确 |
| `IP not whitelisted` | 将您的 IP 添加到白名单或关闭 IP 限制 |
| `Futures not enabled` | 在 API 设置中启用 Futures 权限 |

## 安全最佳实践

- 切勿共享您的 API 密钥
- 使用 IP 白名单
- 不要启用提现权限
- 为不同应用创建独立的 API 密钥
- 定期轮换您的 API 密钥
