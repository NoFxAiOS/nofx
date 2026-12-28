# Lighter Agent 钱包设置指南

**语言:** [English](lighter-agent-wallet.md) | [中文](lighter-agent-wallet.zh-CN.md)

本指南介绍如何创建和配置 Agent 钱包，以便在 Lighter 上进行安全交易。

## 为什么使用 Agent 钱包？

- ✅ **更安全**：永远不暴露您的主钱包私钥
- ✅ **权限受限**：Agent 仅拥有交易权限
- ✅ **可撤销**：可随时禁用
- ✅ **资金隔离**：保持主要资产安全

## 前提条件

- 一个 Web3 钱包（MetaMask、WalletConnect 等）
- 能够访问 [Lighter](https://lighter.xyz)

## 第 1 步：连接您的主钱包

1. 访问 [Lighter](https://lighter.xyz)
2. 点击 **Connect Wallet**
3. 选择 MetaMask、WalletConnect 或其他 Web3 钱包
4. 批准连接

## 第 2 步：创建 Agent 钱包

1. 导航到 **Settings** 或 **API** 部分
2. 查找 **Agent Wallet** 或 **Trading Wallet** 选项
3. 点击 **Create Agent** 或 **Generate New Wallet**
4. 如有需要，批准交易

## 第 3 步：保存 Agent 凭证

创建后，请立即保存以下信息：

| 字段 | 描述 |
|-------|-------------|
| **Main Wallet Address** | 您已连接的钱包地址 |
| **Agent Wallet Address** | 生成的 Agent 钱包地址 |
| **Agent Private Key** | Agent 钱包的私钥 |

⚠️ **重要提示**：私钥仅显示一次！请安全保存。

## 第 4 步：在 NOFX 中配置

通过 NOFX Web 界面添加您的 Agent 钱包：

1. 打开 NOFX 仪表板 (http://localhost:3000)
2. 进入 **Exchange Configuration**
3. 启用 **Lighter**
4. 输入：
   - **Wallet Address**：您的主钱包地址（带 `0x`）
   - **Private Key**：Agent 私钥（移除 `0x` 前缀）
5. 保存配置

## 管理您的 Agent

### 撤销 Agent 访问权限

1. 进入 Lighter Settings
2. 在列表中找到您的 Agent
3. 点击 **Revoke** 或 **Delete**

### 为您的账户充值

1. 将支持的资产存入 Lighter
2. Agent 钱包将使用存入的资金进行交易

## 安全最佳实践

- 使用 Agent 钱包而非主钱包私钥
- 安全存储 Agent 私钥
- 撤销未使用的 Agent
- 定期监控 Agent 活动
- 将主钱包资金与交易资金分开

## 故障排除

| 问题 | 解决方案 |
|-------|----------|
| Agent 无法工作 | 检查 Agent 是否仍处于活动状态 |
| 签名无效 | 确保私钥没有 `0x` 前缀 |
| 资金不足 | 将资金存入您的 Lighter 账户 |
| 连接错误 | 检查网络设置 |
