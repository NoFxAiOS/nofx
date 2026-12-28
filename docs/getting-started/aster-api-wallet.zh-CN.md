[English](./aster-api-wallet.md) | 简体中文

# Aster DEX API 钱包设置指南

本指南说明如何创建并配置 API 钱包，以便在 Aster DEX 上安全交易。

## 为什么使用 API 钱包？

- ✅ **兼容币安（Binance）的 API**：可轻松从币安迁移
- ✅ **独立的交易钱包**：安全性更高
- ✅ **可撤销访问权限**：可随时停用
- ✅ **手续费更低**：交易手续费具有竞争力

## 前置条件

- 一个 Web3 钱包（MetaMask、WalletConnect 等）
- 在支持的 EVM 链上有资金（Ethereum、BSC、Polygon 等）

## 第 1 步：在 Aster DEX 注册

1. 访问 [Aster DEX](https://www.asterdex.com/en/referral/fdfc0e)（使用推荐链接可享手续费优惠）
2. 连接你的 Web3 钱包
3. 完成所需的验证

## 第 2 步：创建 API 钱包

1. 前往 [Aster API 钱包](https://www.asterdex.com/en/api-wallet)
2. 连接你的主钱包
3. 点击 **Create API Wallet**
4. 在钱包中批准交易

## 第 3 步：保存 API 钱包凭证

创建后，请**立即**保存以下信息：

| 字段 | 说明 |
|-------|-------------|
| **User Address** | 你的主钱包地址 |
| **Signer Address** | API 钱包地址 |
| **Private Key** | API 钱包私钥 |

⚠️ **重要提示**：私钥只会显示一次！请妥善保存。

## 第 4 步：在 NOFX 中配置

通过 NOFX 网页界面添加你的 API 钱包：

1. 打开 NOFX 控制台(http://localhost:3000)
2. 前往 **Exchange Configuration**（交易所配置）
3. 启用 **Aster DEX**
4. 输入：
   - **User**：你的主钱包地址（带 `0x` 前缀）
   - **Signer**：API 钱包地址（带 `0x` 前缀）
   - **Private Key**：API 钱包私钥（去掉 `0x` 前缀）
5. 保存配置

## 配置示例

```
User:        0xYOUR_MAIN_WALLET_ADDRESS
Signer:      0xYOUR_API_WALLET_SIGNER_ADDRESS
Private Key: your_api_wallet_private_key_without_0x
```

## 为账户充值

1. 将支持的资产充值到 Aster DEX
2. 转入你的交易账户
3. API 钱包将使用这些资金进行交易

## 管理 API 钱包

### 撤销访问权限

1. 前往 [Aster API 钱包](https://www.asterdex.com/en/api-wallet)
2. 找到你的 API 钱包
3. 点击 **Revoke** 或 **Delete**

### 创建新的 API 钱包

你可以创建多个 API 钱包：
- 先删除旧钱包（推荐）
- 或为不同用途另外创建钱包

## 安全最佳实践

- 切勿分享你的 API 钱包私钥
- 将凭证存放在安全的密码管理器中
- 不使用时撤销访问权限
- 为不同应用使用不同的钱包
- 定期监控 API 钱包的活动

## 故障排查

| 问题 | 解决方案 |
|-------|----------|
| 身份验证失败 | 确认 User、Signer 和 Private Key 均填写正确 |
| 签名无效 | 确保私钥不带 `0x` 前缀 |
| 余额不足 | 向 Aster DEX 充值资金 |
| 找不到 API 钱包 | 在 asterdex.com 创建新的 API 钱包 |

## 支持的链

Aster DEX 支持多条 EVM 链：
- Ethereum 主网
- BNB Smart Chain（BSC）
- Polygon
- 以及更多……

充值时选择你偏好的链即可。
