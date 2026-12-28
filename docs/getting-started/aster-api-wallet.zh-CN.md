# Aster DEX API 钱包配置指南

**语言：** [English](aster-api-wallet.md) | [中文](aster-api-wallet.zh-CN.md)

本指南介绍如何创建并配置 API 钱包，以便在 Aster DEX 上安全交易。

## 为什么要使用 API 钱包？

- ✅ **兼容 Binance 的 API**：可从 Binance 轻松迁移
- ✅ **独立交易钱包**：更高的安全性
- ✅ **可撤销访问**：随时可以停用
- ✅ **更低手续费**：具有竞争力的交易费率

## 环境要求

- 一个 Web3 钱包（MetaMask、WalletConnect 等）
- 受支持 EVM 链上的资金（Ethereum、BSC、Polygon 等）

## 第 1 步：注册 Aster DEX

1. 访问 [Aster DEX](https://www.asterdex.com/en/referral/fdfc0e)（使用推荐链接可享手续费折扣）
2. 连接您的 Web3 钱包
3. 完成所需的验证

## 第 2 步：创建 API 钱包

1. 进入 [Aster API 钱包](https://www.asterdex.com/en/api-wallet)
2. 连接您的主钱包
3. 点击 **创建 API 钱包**
4. 在钱包中批准该交易

## 第 3 步：保存 API 钱包凭证

创建完成后，请**立即**保存以下信息：

| 字段 | 说明 |
|-------|------|
| **User Address** | 您的主钱包地址 |
| **Signer Address** | API 钱包地址 |
| **Private Key** | API 钱包私钥 |

⚠️ **重要**：私钥只显示一次！请妥善保存。

## 第 4 步：在 NOFX 中配置

通过 NOFX Web 界面添加 API 钱包：

1. 打开 NOFX 仪表板 (http://localhost:3000)
2. 进入 **交易所配置**
3. 启用 **Aster DEX**
4. 输入：
   - **User**：您的主钱包地址（带 `0x`）
   - **Signer**：API 钱包地址（带 `0x`）
   - **Private Key**：API 钱包私钥（去掉 `0x` 前缀）
5. 保存配置

## 配置示例

```
User:        0xYOUR_MAIN_WALLET_ADDRESS
Signer:      0xYOUR_API_WALLET_SIGNER_ADDRESS
Private Key: your_api_wallet_private_key_without_0x
```

## 为账户入金

1. 向 Aster DEX 存入受支持的资产
2. 划转至您的交易账户
3. API 钱包将使用这些资金进行交易

## 管理您的 API 钱包

### 撤销访问

1. 进入 [Aster API 钱包](https://www.asterdex.com/en/api-wallet)
2. 找到您的 API 钱包
3. 点击 **撤销** 或 **删除**

### 创建新的 API 钱包

您可以创建多个 API 钱包：
- 建议先删除旧钱包
- 或为不同用途创建额外的钱包

## 安全最佳实践

- 绝不分享您的 API 钱包私钥
- 将凭证存放在安全的密码管理器中
- 不使用时撤销访问
- 为不同应用使用独立的钱包
- 定期监控 API 钱包活动

## 故障排除

| 问题 | 解决方案 |
|------|----------|
| Authentication failed | 核对 User、Signer 和 Private Key 是否正确 |
| Invalid signature | 确认私钥不带 `0x` 前缀 |
| Insufficient balance | 向 Aster DEX 存入资金 |
| API wallet not found | 在 asterdex.com 创建新的 API 钱包 |

## 支持的链

Aster DEX 支持多条 EVM 链：
- Ethereum Mainnet
- BNB Smart Chain (BSC)
- Polygon
- 以及更多...

入金时请选择您偏好的链。
