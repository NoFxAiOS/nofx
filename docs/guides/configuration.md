# ⚙️ NOFX Configuration Guide

**Language:** [English](configuration.md) | [中文](configuration.zh-CN.md)

Complete reference for configuring NOFX via environment variables (`.env`), database backends, security keys, and optional market data providers.

---

## 📋 Quick Setup

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```
2. Generate strong cryptographic secrets (required before booting):
   ```bash
   openssl rand -base64 48   # Use for JWT_SECRET (minimum 32 bytes)
   openssl rand -base64 32   # Use for DATA_ENCRYPTION_KEY (32 bytes Base64)
   ```
3. Start NOFX via Docker Compose or native binary.

> **Note:** Trading strategies, AI model endpoints, and exchange credentials are configured per-trader inside the Web UI (`http://localhost:3000`) after first-run setup. The `.env` file controls global server, security, database, and market data settings.

---

## 🌐 Server & Network Settings

| Variable | Default | Description |
|----------|---------|-------------|
| `NOFX_BIND_ADDRESS` | `127.0.0.1` | Host interface address published by Docker Compose. Keep `127.0.0.1` unless fronted by TLS. |
| `NOFX_API_BIND_ADDRESS` | `127.0.0.1` | Native Go server bind address (`Compose` overrides this inside its private container network). |
| `API_SERVER_PORT` | `8080` | Internal Go backend API port (`config/config.go`). |
| `NOFX_BACKEND_PORT` | `8080` | Host-mapped backend port in Docker Compose. |
| `NOFX_FRONTEND_PORT` | `3000` | Host-mapped frontend web UI port in Docker Compose. |
| `NOFX_DOMAIN` | *(empty)* | Public domain name used by `docker-compose.https.yml` for automatic Let's Encrypt TLS. |
| `CORS_ALLOWED_ORIGINS` | *(empty)* | Allowed frontend origin URL (e.g., `https://example.com`). |
| `NOFX_TRUSTED_PROXIES` | *(empty)* | Comma-separated list of exact reverse-proxy IPs/CIDRs permitted to send `X-Forwarded-For` / `X-Real-IP`. Leave empty unless your proxy connects directly to the API container. |
| `NOFX_TIMEZONE` | `Asia/Shanghai` | Server timezone used for scheduling and logs. |

For remote deployments, see [Remote access, HTTPS and first-run setup](../getting-started/https.md).

---

## 🔐 Authentication & Encryption (Required)

NOFX enforces strict startup validation in `config/config.go` (`MustInit()`) and refuses to boot if `JWT_SECRET` is missing, shorter than **32 bytes**, or left at the placeholder default.

| Variable | Required | Description |
|----------|----------|-------------|
| `JWT_SECRET` | **Yes** | HS256 JWT signing key. Must be at least **32 bytes** (`openssl rand -base64 48`). |
| `DATA_ENCRYPTION_KEY` | **Yes** | Base64-encoded 32-byte AES-256 key used to encrypt exchange API keys and secrets at rest (`openssl rand -base64 32`). |
| `RSA_PRIVATE_KEY` | **Yes** | PEM-formatted 2048-bit RSA private key for browser-to-server payload encryption (`openssl genrsa 2048`, escape newlines as `
`). |
| `NOFX_SETUP_TOKEN` | Optional | Custom first-run registration token (**16+ characters**). If unset, a random token is printed to server logs on startup until the owner account is created. |
| `TRANSPORT_ENCRYPTION` | Optional | Default `false`. Enables browser Web Crypto encryption for selected API-key fields before transmission. Requires HTTPS or `localhost`. Does **not** replace HTTPS. |

---

## 🗄️ Database Configuration

NOFX supports embedded **SQLite** (default) for single-node setups and **PostgreSQL** for production deployments.

### Option A: SQLite (Default)

```env
DB_TYPE=sqlite
DB_PATH=data/data.db
```

### Option B: PostgreSQL

```env
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-strong-db-password
DB_NAME=nofx
DB_SSLMODE=disable
```

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_TYPE` | `sqlite` | Database driver: `sqlite` or `postgres`. |
| `DB_PATH` | `data/data.db` | File path for SQLite database storage. |
| `DB_HOST` | `localhost` | PostgreSQL server hostname or IP. |
| `DB_PORT` | `5432` | PostgreSQL server port. |
| `DB_USER` | `postgres` | PostgreSQL username. |
| `DB_PASSWORD` | *(empty)* | PostgreSQL password. |
| `DB_NAME` | `nofx` | PostgreSQL database name. |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode (`disable`, `require`, `verify-full`). |

---

## 📊 Market Data, Payments & Telemetry (Optional)

| Variable | Default | Description |
|----------|---------|-------------|
| `ALPACA_API_KEY` | *(empty)* | Alpaca API key for US equities market data. |
| `ALPACA_SECRET_KEY` | *(empty)* | Alpaca API secret key. |
| `TWELVEDATA_API_KEY` | *(empty)* | TwelveData API key for forex and precious metals market data. |
| `NOFX_X402_RECEIPT_RPC_URL` | `https://base.org` | Read-only Base mainnet RPC endpoint used to verify Claw402 Permit2 settlement receipts. Use a dedicated RPC in production. |
| `EXPERIENCE_IMPROVEMENT` | `true` | Enables anonymous product usage and AI token telemetry. Set to `false` to opt out. |

---

## 🔗 Related Documentation

- [Getting Started](../getting-started/README.md) — Deployment walkthroughs
- [Remote Access & HTTPS](../getting-started/https.md) — SSH tunneling, Caddy TLS, and first-run setup token
- [Custom AI API](../getting-started/custom-api.en.md) — Connecting OpenAI-compatible LLM providers
- [FAQ](faq.en.md) — Frequently asked questions

---

[← Back to User Guides](README.md)
