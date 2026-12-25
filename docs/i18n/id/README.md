<div align="center">

<img src="../../../docs/assets/nofx-banner.svg" alt="NoFx" width="100%" />

**Asisten terminal trading AI Anda untuk saham AS, komoditas, forex, dan kripto.**

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![React](https://img.shields.io/badge/React-18-61DAFB?style=flat&logo=react)](https://reactjs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?style=flat&logo=typescript)](https://www.typescriptlang.org/)
[![License](https://img.shields.io/badge/License-AGPL--3.0-blue?style=flat)](../../../LICENSE)
[![Telegram](https://img.shields.io/badge/Telegram-Community-26A5E4?style=flat&logo=telegram)](https://t.me/nofx_ai)

[English](../../../README.md) · [中文](../zh/README.md) · [日本語](../ja/README.md) · [한국어](../ko/README.md) · [Español](../es/README.md) · [Русский](../ru/README.md) · [Tiếng Việt](../vi/README.md) · [Bahasa Indonesia](./README.md)

</div>

---

NoFx adalah terminal trading bertenaga AI yang menghadirkan kapabilitas level institusional ke trader individu. NoFx menggabungkan feed pasar real-time, grafik interaktif, agen trading AI, dan eksekusi multi-exchange dalam satu antarmuka terpadu.

## Mulai Cepat

```bash
git clone https://github.com/NoFxAiOS/nofx.git
cd nofx
cp .env.example .env   # edit .env untuk menambahkan kredensial Anda
docker compose up -d --build
```

Buka **http://localhost:3000**, daftar, lalu konfigurasikan model AI dan akun exchange Anda.

> **Pengguna di Tiongkok daratan:** jika image Docker Hub tidak dapat diunduh, gunakan `docker compose -f docker-compose.cn.yml up -d --build` sebagai gantinya.

### Panduan video

<details>
<summary><b>Video walkthrough</b> — panduan lengkap dalam 5 menit</summary>

[![NoFx Tutorial](https://img.youtube.com/vi/TrQ0tCC5QwA/maxresdefault.jpg)](https://youtu.be/TrQ0tCC5QwA)

Tonton di YouTube: https://youtu.be/TrQ0tCC5QwA

</details>

<details>
<summary><b>Panduan video lengkap</b> — konfigurasi model AI, akun exchange, strategi, dan trader</summary>

[![NoFx Full Tutorial](https://img.youtube.com/vi/0R4pXzE3E7M/maxresdefault.jpg)](https://youtu.be/0R4pXzE3E7M)

Tonton di YouTube: https://youtu.be/0R4pXzE3E7M

</details>

---

## Fitur

- **Terminal trading multi-aset** — saham AS, komoditas, forex, dan kripto dengan grafik interaktif, watchlist, dan order book real-time
- **Agen trading AI** — strategi yang dapat dikonfigurasi, didukung LLM (OpenAI, Claude, DeepSeek, Gemini, Qwen, dan model kompatibel OpenAI lainnya), dengan penalaran transparan dan memori pengalaman
- **Eksekusi multi-exchange** — Binance, Bybit, OKX, Bitget, Gate, KuCoin, Hyperliquid, Aster, Lighter, dan Alpaca (saham AS)
- **Manajemen risiko** — stop-loss, take-profit, batas posisi, dan drawdown maksimum yang dapat dikonfigurasi per trader
- **Kompetisi & analitik** — papan peringkat trader, kurva ekuitas, dan metrik performa
- **Integrasi MCP** — hubungkan alat dan sumber data eksternal melalui Model Context Protocol
- **Multi-bahasa** — antarmuka dalam 11 bahasa

---

## Arsitektur

```
┌──────────────┐   ┌──────────────────┐   ┌─────────────────┐
│   Frontend   │   │     Backend      │   │    Exchange     │
│  React + TS  │◄─►│   Go (Gin)       │◄─►│  Binance, OKX,  │
│  Vite, TW    │   │   SQLite         │   │  Hyperliquid …  │
└──────────────┘   └────────┬─────────┘   └─────────────────┘
                            │
                   ┌────────▼─────────┐
                   │   Agen Trading AI│
                   │   LLM + Strategi │
                   └──────────────────┘
```

- **Frontend** — React 18, TypeScript, Vite, Tailwind CSS, grafik Lightweight Charts
- **Backend** — Go 1.25+, Gin, GORM, SQLite
- **Data pasar** — feed WebSocket real-time dari exchange dan penyedia data

---

## Deployment

### Docker (direkomendasikan)

```bash
cp .env.example .env   # edit .env untuk menambahkan kredensial Anda
docker compose up -d --build
```

Frontend tersedia di **http://localhost:3000** dan backend di **http://localhost:8080**.

### Pengembangan lokal

```bash
# Backend
go run main.go

# Frontend (di terminal lain)
cd web
npm install
npm run dev
```

Frontend pengembangan tersedia di **http://localhost:5173**.

### Konfigurasi

Salin `.env.example` menjadi `.env` dan atur variabel yang diperlukan:

| Variabel | Deskripsi |
| --- | --- |
| `JWT_SECRET` | Rahasia yang digunakan untuk menandatangani token autentikasi |
| `ENCRYPTION_KEY` | Kunci yang digunakan untuk mengenkripsi kredensial exchange yang tersimpan |
| `DATA_ENCRYPTION_KEY` | Kunci yang digunakan untuk mengenkripsi data sensitif lainnya yang tersimpan |

Lihat [`.env.example`](../../../.env.example) untuk daftar lengkap variabel yang didukung.

---

## Exchange yang Didukung

| Exchange | Jenis | Link pendaftaran |
| --- | --- | --- |
| Binance | Kripto | [Daftar](https://www.binance.com/register?ref=NOFX) |
| Bybit | Kripto | [Daftar](https://www.bybit.com/register?affiliate_id=NOFX) |
| OKX | Kripto | [Daftar](https://www.okx.com/join/NOFX) |
| Bitget | Kripto | [Daftar](https://www.bitget.com/register?channelCode=NOFX) |
| Gate | Kripto | [Daftar](https://www.gate.io/signup/NOFX) |
| KuCoin | Kripto | [Daftar](https://www.kucoin.com/r/rf/NOFX) |
| Hyperliquid | Kripto (DEX) | [Daftar](https://app.hyperliquid.xyz/join/NOFX) |
| Aster | Kripto (DEX) | [Daftar](https://www.asterdex.com/en/referral/NOFX) |
| Lighter | Kripto (DEX) | [Daftar](https://app.lighter.xyz/?referral=NOFX) |
| Alpaca | Saham AS | [Daftar](https://alpaca.markets/) |

---

## Akses Jarak Jauh yang Aman

Jika Anda men-deploy NoFx di server, jangan mengekspos port frontend/backend secara langsung ke internet publik. Gunakan salah satu opsi berikut:

- **Tailscale** — akses instance Anda melalui jaringan pribadi
- **Cloudflare Tunnel** — ekspos instance Anda melalui tunnel terenkripsi tanpa membuka port inbound
- **Reverse proxy** — letakkan NoFx di belakang Caddy atau Nginx dengan HTTPS dan autentikasi

---

## Kontribusi

Kontribusi sangat diterima. Silakan baca [panduan kontribusi](../../../CONTRIBUTING.md) sebelum membuka pull request.

Untuk melaporkan kerentanan keamanan, lihat [kebijakan keamanan](../../../SECURITY.md).

---

## Komunitas

- Telegram: https://t.me/nofx_ai
- X (Twitter): https://x.com/NoFxAiOS

---

## Lisensi

Proyek ini dilisensikan di bawah [GNU Affero General Public License v3.0](../../../LICENSE).

---

## Penafian

NoFx adalah perangkat lunak sumber terbuka yang disediakan untuk tujuan informasi dan edukasi saja. NoFx bukan nasihat keuangan, dan tidak ada jaminan keuntungan. Trading melibatkan risiko kerugian yang substansial. Lakukan riset Anda sendiri dan jangan pernah trading dengan dana yang tidak sanggup Anda rugikan.
