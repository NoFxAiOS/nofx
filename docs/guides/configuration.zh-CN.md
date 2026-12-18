# ⚙️ NOFX 配置指南

**语言:** [English](configuration.md) | [中文](configuration.zh-CN.md)

通过环境变量（`.env`）、数据库后端、安全密钥以及可选行情数据源配置 NOFX 的完整参考手册。

---

## 📋 快速配置

1. 复制环境变量示例文件：
   ```bash
   cp .env.example .env
   ```
2. 生成高强度加密密钥（启动前必填）：
   ```bash
   openssl rand -base64 48   # 用于 JWT_SECRET（不少于 32 字节）
   openssl rand -base64 32   # 用于 DATA_ENCRYPTION_KEY（32 字节 Base64）
   ```
3. 通过 Docker Compose 或原生二进制文件启动 NOFX。

> **说明：** 交易策略、AI 模型接口以及交易所 API 凭证均在首次登录后通过 Web 界面（`http://localhost:3000`）按交易员单独配置。`.env` 文件用于管理全局服务、安全加密、数据库和行情数据源设置。

---

## 🌐 服务器与网络配置

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `NOFX_BIND_ADDRESS` | `127.0.0.1` | Docker Compose 发布的宿主机监听地址。除非前端配置了 TLS 反向代理，否则请保持 `127.0.0.1`。 |
| NOFX_API_BIND_ADDRESS | 127.0.0.1 | 原生 Go 后端监听地址（Docker Compose 会在私有容器网络内部自动覆盖此值）。 |
| API_SERVER_PORT | 8080 | Go 后端 API 内部监听端口（对应 config/config.go）。 |
| NOFX_BACKEND_PORT | 8080 | Docker Compose 映射的宿主机后端端口。 |
| NOFX_FRONTEND_PORT | 3000 | Docker Compose 映射的宿主机前端 Web 界面端口。 |
| CORS_ALLOWED_ORIGINS | (空) | 允许跨域访问的前端源地址（例如 https://example.com）。 |
| NOFX_TRUSTED_PROXIES | (空) | 允许传递 X-Forwarded-For / X-Real-IP 请求头的反向代理精确 IP/CIDR（逗号分隔）。除非代理直连 API 容器，否则请留空。 |
| NOFX_TIMEZONE | Asia/Shanghai | 用于定时任务与日志记录的服务器时区。 |

远程部署与 TLS 配置详情请参阅远程访问、HTTPS 与首次运行设置。

---

## 🔐 身份认证与加密密钥（必填）

NOFX 在 config/config.go（MustInit()）中执行严格的启动校验：如果 JWT_SECRET 缺失、长度不足 32 字节 或仍为默认占位符，服务将拒绝启动。

| 环境变量 | 是否必填 | 说明 |
|----------|----------|------|
| JWT_SECRET | 必填 | HS256 JWT 签名密钥，长度必须不少于 32 字节（可通过 openssl rand -base64 48 生成）。 |
| DATA_ENCRYPTION_KEY | 必填 | 32 字节 Base64 编码的 AES-256 数据加密密钥，用于静态加密存储交易所 API 密钥（openssl rand -base64 32）。 |
| RSA_PRIVATE_KEY | 必填 | PEM 格式的 2048 位 RSA 私钥，用于浏览器与服务端之间的端到端敏感数据加密（openssl genrsa 2048，单行配置需将换行符替换为 
）。 |
| NOFX_SETUP_TOKEN | 可选 | 自定义首次运行注册令牌（16 个字符以上）。未设置时，服务器每次启动都会生成随机令牌并打印在日志中，直到创建首个所有者账户为止。 |
| TRANSPORT_ENCRYPTION | 可选 | 默认 false。开启后浏览器会使用 Web Crypto API 在传输前加密特定 API 密钥字段，仅支持 HTTPS 或 localhost，不能替代 HTTPS。 |

---

## 🗄️ 数据库配置

NOFX 默认使用内置 SQLite（适合单机快速部署），同时支持 PostgreSQL（适合生产环境）。

### 方式一：SQLite（默认）

env

### 方式二：PostgreSQL

env

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| DB_TYPE | sqlite | 数据库类型：sqlite 或 postgres。 |
| DB_PATH | data/data.db | SQLite 数据库文件路径。 |
| DB_HOST | localhost | PostgreSQL 服务器主机名或 IP。 |
| DB_PORT | 5432 | PostgreSQL 端口。 |
| DB_USER | postgres | PostgreSQL 用户名。 |
| DB_PASSWORD | (空) | PostgreSQL 密码。 |
| DB_NAME | nofx | PostgreSQL 数据库名称。 |
| DB_SSLMODE | disable | PostgreSQL SSL 模式（disable、require、verify-full）。 |

---

## 📊 行情数据、支付与匿名统计（可选）

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| ALPACA_API_KEY | (空) | 用于获取美股行情数据的 Alpaca API Key。 |
| ALPACA_SECRET_KEY | (空) | Alpaca API Secret Key。 |
| TWELVEDATA_API_KEY | (空) | 用于获取外汇及贵金属行情数据的 TwelveData API Key。 |
| NOFX_X402_RECEIPT_RPC_URL | https://base.org | 用于独立只读验证 Claw402 Permit2 结算回执的 Base 主网 RPC 地址，生产环境建议使用专用 RPC。 |
| EXPERIENCE_IMPROVEMENT | true | 是否启用匿名产品使用与 AI Token 统计以改进产品体验，设为 false 可关闭。 |

---

## 🔗 相关文档

- 快速开始 — 部署与初始化指南
- 远程访问与 HTTPS — SSH 隧道、Caddy 自动 TLS 与首次运行令牌
- 自定义 AI API — 连接兼容 OpenAI 格式的自定义模型接口
- 常见问题 — 常见配置与运行问题解答

---

← 返回使用指南
