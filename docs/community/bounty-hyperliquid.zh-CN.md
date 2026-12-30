# 🚀 [BOUNTY] 集成 Hyperliquid 交易所支持

**语言：** [English](bounty-hyperliquid.md) | [中文](bounty-hyperliquid.zh-CN.md)

## 💰 悬赏奖励
**待商议** - 欢迎贡献者提出方案

## 📋 概述
我们正在寻找贡献者，为 NOFX AI 交易系统添加 Hyperliquid 交易所支持。目前系统支持 Binance Futures，现希望扩展到 Hyperliquid 永续合约。

## 🎯 任务要求

### 需要实现的核心功能

#### 1. **Hyperliquid API 集成**
- [ ] 账户管理（余额、持仓、保证金）
- [ ] 行情数据获取（K 线、订单簿、成交）
- [ ] 订单执行（市价单/限价单）
- [ ] 持仓管理（开仓、平仓、修改）
- [ ] WebSocket 实时数据流

#### 2. **适配器层**
- [ ] 创建 `trader/hyperliquid_perpetual.go` 适配器
- [ ] 实现与现有 `BinanceFuturesClient` 兼容的统一接口
- [ ] 处理 Hyperliquid 特有功能（如有）

#### 3. **配置支持**
```json
{
  "traders": [
    {
      "id": "hyperliquid_trader",
      "name": "Hyperliquid AI Trader",
      "exchange": "hyperliquid",  // NEW
      "hyperliquid_api_key": "xxx",
      "hyperliquid_secret_key": "xxx",
      "ai_model": "deepseek",
      "initial_balance": 1000.0
    }
  ]
}
```

#### 4. **风控适配**
- [ ] 根据 Hyperliquid 规格调整持仓限制
- [ ] 处理杠杆规则（可能与 Binance 不同）
- [ ] 实现强平价格计算
- [ ] 资金费率集成

#### 5. **测试与文档**
- [ ] API 封装层的单元测试
- [ ] 与测试网的集成测试
- [ ] 更新 README，添加 Hyperliquid 设置指南
- [ ] 添加 Hyperliquid 专属故障排查文档

## 📚 技术参考

**Hyperliquid 资源：**
- 官方文档：https://hyperliquid.gitbook.io/hyperliquid-docs
- API 文档：https://hyperliquid.gitbook.io/hyperliquid-docs/for-developers/api
- SDK 示例：https://github.com/hyperliquid-dex

**NOFX 架构：**
- 参考实现见 `trader/binance_futures.go`
- 主交易逻辑：`trader/auto_trader.go`
- 配置：`config.json` 结构

## 🔧 实现指南

### 文件结构
```
trader/
├── binance_futures.go     (existing reference)
├── hyperliquid_perpetual.go  (NEW - to implement)
└── exchange_interface.go  (NEW - unified interface)

config/
└── config.go              (UPDATE - add Hyperliquid config)
```

### 需要实现的接口
```go
type ExchangeClient interface {
    // Account
    GetAccount() (*AccountInfo, error)
    GetPositions() ([]*Position, error)

    // Market Data
    GetKlines(symbol, interval string, limit int) ([]*Kline, error)
    GetTicker(symbol string) (*Ticker, error)

    // Trading
    CreateOrder(params *OrderParams) (*Order, error)
    ClosePosition(symbol, side string) error

    // Risk Management
    SetLeverage(symbol string, leverage int) error
    GetLiquidationPrice(position *Position) (float64, error)
}
```

## ✅ 验收标准

**最低要求：**
- [ ] 能够连接 Hyperliquid 测试网/主网
- [ ] 获取实时账户余额和持仓
- [ ] 成功执行市价单
- [ ] 正确平仓
- [ ] 准确计算盈亏（P/L）
- [ ] 对现有 Binance 集成无破坏性变更

**加分项：**
- [ ] WebSocket 实时数据流
- [ ] 支持限价单和止损/止盈
- [ ] 多交易所竞争模式（Binance 对比 Hyperliquid）
- [ ] 性能对比仪表盘

## 📝 如何贡献

1. **在此 issue 下评论** 表达意向
2. **Fork 仓库** 并创建功能分支
3. **实现集成**，遵循上述指南
4. 在测试网上**充分测试**后再上主网
5. **提交 Pull Request**，包含：
   - 代码改动
   - 测试
   - 文档更新
   - 演示视频/截图

## 🤝 支持与提问

- 在本 issue 的评论中提问
- 加入我们的 Telegram：[NOFX 开发者社区](https://t.me/nofx_dev_community)
- 参考现有代码：`trader/binance_futures.go`

## ⚠️ 重要提示

- **先在测试网上测试** - 初始阶段不要用真实资金测试
- **保持向后兼容** - 现有 Binance 用户不应受影响
- **代码质量** - 遵循现有代码风格和模式
- **安全** - 妥善保管 API 密钥，不要硬编码凭据

---

**准备贡献了吗？** 在下方评论，或直接开始工作并提交 PR！

**有疑问？** 欢迎在评论中或 Telegram 上提问。
