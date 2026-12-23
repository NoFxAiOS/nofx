# Lighter Agent Wallet 设置指南

本指南说明如何创建并配置 Agent Wallet，以便在 Lighter 上进行安全交易。

## 为什么使用 Agent Wallet？

- ✅ **更安全**：绝不暴露主钱包私钥
- ✅ **权限受限**：Agent 只有交易权限
- ✅ **可撤销**：随时可以禁用
- ✅ **资金分离**：保住主持仓安全

## 前提条件

- 一个 Web3 钱包（MetaMask、WalletConnect 等）
- 能访问 [Lighter](https://lighter.xyz)

## 第 1 步：连接主钱包

1. 访问 [Lighter](https://lighter.xyz)
2. 点击 **Connect Wallet**
3. 选择 MetaMask、WalletConnect 或其他 Web3 钱包
4. 批准连接

## 第 2 步：创建 Agent Wallet

1. 进入 **Settings** 或 **API** 部分
2. 找到 **Agent Wallet** 或 **Trading Wallet** 选项
3. 点击 **Create Agent** 或 **Generate New Wallet**
4. 如需要则批准交易

## 第 3 步：保存 Agent 凭据

创建后立即保存以下内容：

| 字段 | 说明 |
|-------|-------------|
| **Main Wallet Address** | 你连接的钱包地址 |
| **Agent Wallet Address** | 生成的 agent 钱包地址 |
| **Agent Private Key** | agent 钱包的私钥 |

⚠️ **重要**：私钥只显示一次！请安全保存。

## 第 4 步：在 NOFX 中配置

通过 NOFX Web 界面添加你的 agent wallet：

1. 打开 NOFX dashboard（http://localhost:3000）
2. 进入 **Exchange Configuration**
3. 启用 **Lighter**
4. 输入：
   - **Wallet Address**：你的主钱包地址（带 `0x`）
   - **Private Key**：agent 私钥（去掉 `0x` 前缀）
5. 保存配置

## 管理你的 Agent

### 撤销 Agent 权限

1. 进入 Lighter Settings
2. 在列表中找到你的 agent
3. 点击 **Revoke** 或 **Delete**

### 为账户充值

1. 向 Lighter 存入支持的资产
2. Agent wallet 将使用存入的资金交易

## 安全最佳实践

- 使用 agent wallet 而非主钱包私钥
- 安全存储 agent 私钥
- 撤销未使用的 agent
- 定期监控 agent 活动
- 主钱包资金与交易资金保持分离

## 故障排查

| 问题 | 解决 |
|-------|----------|
| Agent 不工作 | 检查 agent 是否仍激活 |
| 签名无效 | 确保私钥没有 `0x` 前缀 |
| 资金不足 | 向你的 Lighter 账户存入资金 |
| 连接错误 | 检查网络设置 |