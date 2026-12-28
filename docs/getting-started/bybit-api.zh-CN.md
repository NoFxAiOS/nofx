# Bybit API 配置指南

**语言：** [English](bybit-api.md) | [中文](bybit-api.zh-CN.md)

本指南介绍如何创建并配置用于 NOFX 的 Bybit API 密钥。

## 创建 API 密钥

1. 登录您的 [Bybit 账户](https://partner.bybit.com/b/83856)
2. 进入 **账户与安全** → **API 管理**
3. 点击 **创建新密钥**
4. 选择 **系统生成 API 密钥**
5. 完成 2FA 验证
6. 为 API 密钥命名（例如 "NOFX Trading"）

## 配置 API 权限

启用以下权限：

- ✅ **读写** - 交易所需
- ✅ **合约** - 期货/永续合约交易所需
- ❌ **提现** - 出于安全考虑保持关闭

## IP 白名单（推荐）

为提高安全性：

1. 在 API 密钥上点击 **编辑**
2. 将您服务器的 IP 地址添加到白名单
3. 保存更改

## 保存您的密钥

创建完成后，您将看到：
- **API Key**：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **API Secret**：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **重要**：请立即保存 API Secret - 它只显示一次！

## 在 NOFX 中配置

通过 NOFX Web 界面添加 API 凭证：

1. 打开 NOFX 仪表板 (http://localhost:3000)
2. 进入 **交易所配置**
3. 启用 **Bybit**
4. 输入您的 API Key 和 API Secret
5. 保存配置

## 故障排除

| 错误 | 解决方案 |
|-------|----------|
| `Invalid API key` | 检查 API Key 是否正确 |
| `Signature error` | 检查 API Secret 是否正确 |
| `IP not allowed` | 将您的 IP 加入白名单 |
| `Permission denied` | 启用合约交易权限 |

## 安全最佳实践

- 绝不分享您的 API 密钥
- 使用 IP 白名单
- 不要开启提现权限
- 为不同应用创建独立的 API 密钥
- 定期轮换 API 密钥
