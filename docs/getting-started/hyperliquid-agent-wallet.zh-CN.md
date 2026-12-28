# Hyperliquid 代理钱包配置指南

**语言：** [English](hyperliquid-agent-wallet.md) | [中文](hyperliquid-agent-wallet.zh-CN.md)

本指南介绍如何创建并配置代理钱包（Agent Wallet），以便在 Hyperliquid 上安全交易。

## 为什么要使用代理钱包？

- ✅ **更安全**：绝不暴露主钱包私钥
- ✅ **权限受限**：代理仅拥有交易权限
- ✅ **可撤销**：随时可在 Hyperliquid 界面停用
- ✅ **资金隔离**：保障主钱包持仓安全

## 环境要求

- 一个在 Hyperliquid 上有资金的钱包
- 可访问 [Hyperliquid](https://app.hyperliquid.xyz/join/AITRADING)

## 第 1 步：连接主钱包

1. 访问 [Hyperliquid](https://app.hyperliquid.xyz/join/AITRADING)
2. 点击 **连接钱包**（右上角）
3. 选择 MetaMask、WalletConnect 或其他 Web3 钱包
4. 批准连接

## 第 2 步：创建代理钱包

1. 点击您的钱包地址（右上角）
2. 进入 **设置** → **API 与代理**
3. 或直接访问：[https://app.hyperliquid.xyz/agents](https://app.hyperliquid.xyz/agents)
4. 点击 **创建代理** 或 **添加代理**
5. 系统会自动生成一个新的代理钱包

## 第 3 步：保存代理凭证

创建完成后，请立即保存以下信息：

- **Agent Wallet Address**：`0x...`（以 0x 开头）
- **Agent Private Key**：仅显示一次！

⚠️ **重要**：私钥只显示一次。请妥善保存！

## 第 4 步：在 NOFX 中配置

通过 NOFX Web 界面添加代理钱包：

1. 打开 NOFX 仪表板 (http://localhost:3000)
2. 进入 **交易所配置**
3. 启用 **Hyperliquid**
4. 输入：
   - **Wallet Address**：您的主钱包地址（带 `0x`）
   - **Private Key**：代理私钥（去掉 `0x` 前缀）
5. 保存配置

## 代理钱包详情

| 字段 | 说明 | 示例 |
|------|------|------|
| Main Wallet | 您连接的钱包（持有资金） | `0xABC123...` |
| Agent Wallet | 用于交易的子钱包 | `0xDEF456...` |
| Private Key | 仅 NOFX 需要 | `abc123...`（不含 0x） |

## 管理您的代理

### 撤销代理访问

1. 进入 [Hyperliquid 代理页面](https://app.hyperliquid.xyz/agents)
2. 在列表中找到您的代理
3. 点击 **撤销** 或 **删除**

### 创建多个代理

您可以为不同用途创建多个代理：
- 一个用于 NOFX
- 一个用于其他交易机器人
- 一个用于手动 API 访问

## 安全最佳实践

- 使用代理钱包而非主钱包私钥
- 妥善保管代理私钥
- 撤销不再使用的代理
- 定期监控代理活动
- 将主钱包资金与交易资金分开存放

## 故障排除

| 问题 | 解决方案 |
|------|----------|
| Agent not working | 检查代理在 Hyperliquid 设置中是否仍处于激活状态 |
| Invalid signature | 确认私钥不带 `0x` 前缀 |
| Insufficient funds | 向您的 Hyperliquid 账户转入资金 |
| Connection error | 检查网络（主网 vs 测试网）设置 |
