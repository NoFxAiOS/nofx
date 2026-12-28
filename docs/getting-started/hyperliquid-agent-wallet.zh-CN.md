[English](./hyperliquid-agent-wallet.md) | 简体中文

# Hyperliquid Agent 钱包设置指南

本指南说明如何创建并配置 Agent 钱包，以便在 Hyperliquid 上安全交易。

## 为什么使用 Agent 钱包？

- ✅ **更安全**：绝不暴露主钱包私钥
- ✅ **权限受限**：Agent 仅拥有交易权限
- ✅ **可撤销**：可随时在 Hyperliquid 界面中停用
- ✅ **资金隔离**：主账户资产更安全

## 前置条件

- 一个在 Hyperliquid 上有资金的钱包
- 能访问 [Hyperliquid](https://app.hyperliquid.xyz/join/AITRADING)

## 第 1 步：连接主钱包

1. 访问 [Hyperliquid](https://app.hyperliquid.xyz/join/AITRADING)
2. 点击 **Connect Wallet**（右上角）
3. 选择 MetaMask、WalletConnect 或其他 Web3 钱包
4. 批准连接

## 第 2 步：创建 Agent 钱包

1. 点击你的钱包地址（右上角）
2. 前往 **Settings** → **API & Agents**
3. 或直接访问：[https://app.hyperliquid.xyz/agents](https://app.hyperliquid.xyz/agents)
4. 点击 **Create Agent** 或 **Add Agent**
5. 系统会自动生成一个新的 Agent 钱包

## 第 3 步：保存 Agent 凭证

创建后，请立即保存以下信息：

- **Agent Wallet Address**：`0x...`（以 0x 开头）
- **Agent Private Key**：只会显示一次！

⚠️ **重要提示**：私钥只会显示一次，请妥善保存！

## 第 4 步：在 NOFX 中配置

通过 NOFX 网页界面添加你的 Agent 钱包：

1. 打开 NOFX 控制台(http://localhost:3000)
2. 前往 **Exchange Configuration**（交易所配置）
3. 启用 **Hyperliquid**
4. 输入：
   - **Wallet Address**：你的主钱包地址（带 `0x` 前缀）
   - **Private Key**：Agent 私钥（去掉 `0x` 前缀）
5. 保存配置

## Agent 钱包详情

| 字段 | 说明 | 示例 |
|-------|-------------|---------|
| Main Wallet | 你连接的钱包（存放资金） | `0xABC123...` |
| Agent Wallet | 用于交易的子钱包 | `0xDEF456...` |
| Private Key | 仅 NOFX 需要 | `abc123...`（不带 0x） |

## 管理 Agent

### 撤销 Agent 访问权限

1. 前往 [Hyperliquid Agents](https://app.hyperliquid.xyz/agents)
2. 在列表中找到你的 Agent
3. 点击 **Revoke** 或 **Delete**

### 创建多个 Agent

你可以为不同用途创建多个 Agent：
- 一个用于 NOFX
- 一个用于其他交易机器人
- 一个用于手动 API 访问

## 安全最佳实践

- 使用 Agent 钱包，而不是主钱包私钥
- 妥善保管 Agent 私钥
- 撤销不再使用的 Agent
- 定期监控 Agent 的活动
- 将主钱包资金与交易资金分开

## 故障排查

| 问题 | 解决方案 |
|-------|----------|
| Agent 无法工作 | 检查 Agent 在 Hyperliquid 设置中是否仍处于启用状态 |
| 签名无效 | 确保私钥不带 `0x` 前缀 |
| 资金不足 | 向你的 Hyperliquid 账户转入资金 |
| 连接错误 | 检查网络设置（主网与测试网） |
