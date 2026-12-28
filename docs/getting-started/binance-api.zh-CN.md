# Binance API 配置指南

**语言：** [English](binance-api.md) | [中文](binance-api.zh-CN.md)

本指南介绍如何创建并配置用于 NOFX 的 Binance API 密钥。

## 创建 API 密钥

1. 登录您的 [Binance 账户](https://www.binance.com)
2. 进入 **账户** → **API 管理**
3. 点击 **创建 API**
4. 选择 **系统生成** 的 API 密钥类型
5. 完成 2FA 验证
6. 为 API 密钥命名（例如 "NOFX Trading"）

## 配置 API 权限

启用以下权限：

- ✅ **启用读取** - 必需
- ✅ **启用合约** - 交易所需
- ❌ **启用提现** - 出于安全考虑保持关闭

## IP 白名单（推荐）

为提高安全性：

1. 点击 **编辑限制**
2. 选择 **仅允许受信任 IP 访问**
3. 添加您服务器的 IP 地址
4. 保存更改

## 保存您的密钥

创建完成后，您将看到：
- **API Key**：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **重要**：请立即保存 Secret Key - 它只显示一次！

## 在 NOFX 中配置

通过 NOFX Web 界面添加 API 凭证：

1. 打开 NOFX 仪表板 (http://localhost:3000)
2. 进入 **交易所配置**
3. 启用 **Binance**
4. 输入您的 API Key 和 Secret Key
5. 保存配置

## 故障排除

| 错误 | 解决方案 |
|-------|----------|
| `Invalid API-key` | 检查 API Key 是否正确 |
| `Signature verification failed` | 检查 Secret Key 是否正确 |
| `IP not whitelisted` | 将您的 IP 加入白名单或关闭 IP 限制 |
| `Futures not enabled` | 在 API 设置中启用合约权限 |

## 安全最佳实践

- 绝不分享您的 API 密钥
- 使用 IP 白名单
- 不要开启提现权限
- 为不同应用创建独立的 API 密钥
- 定期轮换 API 密钥
