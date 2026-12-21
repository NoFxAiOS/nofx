# 🚀 NOFX 快速开始

本节包含让 NOFX 运行起来所需的所有文档。

## 📋 部署选项

选择最适合您的方式：

### 🐳 Docker 部署（推荐）

**适合：** 初学者、快速部署、生产环境

**优势：**
- ✅ 一键启动
- ✅ 包含所有依赖
- ✅ 易于更新和管理
- ✅ 隔离环境

**快速开始：**
```bash
# 一键安装（基于 Docker，默认安装到 ~/nofx）
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash

# 或从源码克隆后在仓库根目录运行：
./start.sh start --build
```

---


## 🤖 AI 配置

### 自定义 AI 提供商

- **中文文档：** [custom-api.md](custom-api.md)
- **English:** [custom-api.en.md](custom-api.en.md)

使用自定义 AI 模型或第三方 OpenAI 兼容 API：
- 自定义 DeepSeek 端点
- 本地部署的模型
- 其他 LLM 提供商

---

## 🏦 交易所设置指南

创建交易所 API 密钥 / Agent 钱包后，在 Web 界面中添加凭证（以下指南为英文版）：

- **Binance** — [binance-api.md](binance-api.md)：创建和配置 Binance API 密钥
- **Bybit** — [bybit-api.md](bybit-api.md)：创建和配置 Bybit API 密钥
- **OKX** — [okx-api.md](okx-api.md)：创建和配置 OKX API 密钥
- **Hyperliquid Agent 钱包** — [hyperliquid-agent-wallet.md](hyperliquid-agent-wallet.md)：创建和配置 Hyperliquid Agent 钱包
- **Lighter Agent 钱包** — [lighter-agent-wallet.md](lighter-agent-wallet.md)：创建和配置 Lighter Agent 钱包
- **Aster DEX API 钱包** — [aster-api-wallet.md](aster-api-wallet.md)：创建和配置 Aster DEX API 钱包
- **远程访问与 HTTPS** — [https.md](https.md)：首次运行设置与 HTTPS 说明

---

## 🔑 环境要求

开始之前，请确保已安装：

### Docker 方式：
- ✅ Docker 20.10+
- ✅ Docker Compose V2

### 手动部署方式：
- ✅ Go 1.21+
- ✅ Node.js 18+
- ✅ TA-Lib 库

---

## 📚 下一步

部署完成后：

1. **配置 AI 模型** → 访问 Web 界面 http://localhost:3000
2. **设置交易所** → 添加 Binance/Hyperliquid 凭证
3. **创建交易员** → 将 AI 模型与交易所结合
4. **开始交易** → 在仪表板中监控表现

---

## ⚠️ 重要提示

**交易前：**
- ⚠️ 先在测试网测试
- ⚠️ 从小金额开始
- ⚠️ 了解风险
- ⚠️ 阅读[安全策略](../../SECURITY.md)

**API 密钥：**
- 🔑 永远不要提交 API 密钥到 git
- 🔑 使用环境变量
- 🔑 限制 IP 访问
- 🔑 在交易所启用 2FA

---

## 🆘 故障排除

**常见问题：**

1. **Docker 构建失败** → 检查 Docker 版本，更新到 20.10+
2. **找不到 TA-Lib** → `brew install ta-lib` (macOS) 或 `apt-get install libta-lib0-dev` (Ubuntu)
3. **端口 8080 被占用** → 在 .env 文件中更改 `API_PORT`
4. **前端无法连接** → 检查后端是否在端口 8080 上运行

**需要更多帮助？**
- 📖 [常见问题](../guides/faq.zh-CN.md)
- 💬 [Telegram 社区](https://t.me/nofx_dev_community)
- 🐛 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)

---

[← 返回文档首页](../README.md)
