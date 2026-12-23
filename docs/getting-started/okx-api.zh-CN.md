# OKX API 配置指南

**语言：** [English](okx-api.md) | [中文](okx-api.zh-CN.md)

本指南介绍如何创建并配置用于 NOFX 的 OKX API 密钥。

## 创建 API 密钥

1. 登录您的 [OKX 账户](https://www.okx.com/join/1865360)
2. 进入 **账户** → **API**
3. 点击 **创建 API 密钥**
4. 选择 **交易** 作为用途
5. 完成 2FA 验证
6. 为 API 密钥命名（例如 "NOFX Trading"）

## 配置 API 权限

启用以下权限：

- ✅ **读取** - 必需
- ✅ **交易** - 交易所需
- ❌ **提现** - 出于安全考虑保持关闭

## Passphrase

OKX 除 API Key 和 Secret 外还需要一个 Passphrase：

1. 在创建 API 时设置一个强 Passphrase
2. 妥善保存 - 配置时会用到

## IP 白名单（推荐）

为提高安全性：

1. 在 API 密钥上点击 **编辑**
2. 启用 **IP 白名单**
3. 添加您服务器的 IP 地址
4. 保存更改

## 保存您的密钥

创建完成后，您将获得：
- **API Key**：`xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`
- **Secret Key**：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Passphrase**：您创建的口令

⚠️ **重要**：请立即保存 Secret Key - 它只显示一次！

## 在 NOFX 中配置

通过 NOFX Web 界面添加 API 凭证：

1. 打开 NOFX 仪表板 (http://localhost:3000)
2. 进入 **交易所配置**
3. 启用 **OKX**
4. 输入：
   - **API Key**
   - **Secret Key**
   - **Passphrase**
5. 保存配置

## 故障排除

| 错误 | 解决方案 |
|-------|----------|
| `Invalid API key` | 检查 API Key 是否正确 |
| `Invalid signature` | 检查 Secret Key 和 Passphrase 是否正确 |
| `IP not whitelisted` | 将您的 IP 加入白名单或关闭 IP 限制 |
| `Permission denied` | 在 API 设置中启用交易权限 |

## 安全最佳实践

- 绝不分享您的 API 密钥或 Passphrase
- 使用 IP 白名单
- 不要开启提现权限
- 为不同应用创建独立的 API 密钥
- 定期轮换 API 密钥
