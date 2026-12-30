# NOFX — Архитектура

**Язык:** [English](README.md) | [中文](README.zh-CN.md) | [Русский](README.ru.md)

Техническая документация для разработчиков, которым нужно понимать внутреннее устройство NOFX.

---

## Обзор

NOFX — полнофункциональная AI-платформа для торговли криптовалютами и акциями США:

- **Backend:** Go (фреймворк Gin, SQLite)
- **Frontend:** React/TypeScript (Vite, TailwindCSS)
- **AI-модели:** DeepSeek, Qwen, OpenAI (GPT-5.2), Claude, Gemini, Grok, Kimi
- **Биржи:** Binance, Bybit, OKX, Hyperliquid, Aster, Lighter

---

## Архитектура системы

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              NOFX Platform                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────┐  ┌─────────────────────────────────────┐│
│  │  Strategy   │  │         Live Trading                ││
│  │   Studio    │  │        (Auto Trader)                ││
│  └──────┬──────┘  └──────────────────┬──────────────────┘│
│         │                            │                   │
│         └────────────────────────────┘                   │
│                                    │                                        │
│                          ┌─────────▼─────────┐                              │
│                          │   Core Services   │                              │
│                          │  - Market Data    │                              │
│                          │  - AI Providers   │                              │
│                          │  - Risk Control   │                              │
│                          └─────────┬─────────┘                              │
│                                    │                                        │
│         ┌──────────────────────────┼──────────────────────────┐            │
│         │                          │                          │            │
│  ┌──────▼──────┐         ┌─────────▼─────────┐      ┌────────▼────────┐   │
│  │  Exchanges  │         │     Database      │      │   Frontend UI   │   │
│  │  (CEX/DEX)  │         │    (SQLite)       │      │   (React SPA)   │   │
│  └─────────────┘         └───────────────────┘      └─────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Документация модулей

### Основные модули

| Модуль | Описание | Документация |
|--------|-------------|---------------|
| **Strategy Studio** | Конфигурация стратегий, выбор монет, подготовка данных, AI-промпты | [STRATEGY_MODULE.md](STRATEGY_MODULE.md) |

### Обзор модулей

#### Модуль стратегий
Полная система конфигурации стратегий, включающая:
- выбор источников монет (статический список, пул AI500, рейтинг OI);
- рыночные индикаторы (свечи, EMA, MACD, RSI, ATR);
- формирование промпта (системный промпт, пользовательский промпт, секции);
- разбор ответов AI и выполнение решений;
- применение контроля рисков.

**[Читать полную документацию →](STRATEGY_MODULE.md)**

---

## Структура проекта

```
nofx/
├── main.go                    # Entry point
├── api/                       # HTTP API (Gin framework)
├── trader/                    # Trading execution layer
├── strategy/                  # Strategy engine
├── market/                    # Market data service
├── mcp/                       # AI model clients
├── store/                     # Database operations
├── auth/                      # JWT authentication
├── manager/                   # Multi-trader management
└── web/                       # React frontend
    ├── src/pages/             # Page components
    ├── src/components/        # Shared components
    └── src/lib/api.ts         # API client
```

---

## Основные зависимости

### Backend (Go)

| Пакет | Назначение |
|---------|---------------|
| `gin-gonic/gin` | HTTP API framework |
| `adshao/go-binance` | Binance API client |
| `markcheno/go-talib` | Technical indicators |
| `golang-jwt/jwt` | JWT authentication |

### Frontend (React)

| Пакет | Назначение |
|---------|---------------|
| `react` | UI framework |
| `recharts` | Charts and visualizations |
| `swr` | Data fetching |
| `zustand` | State management |
| `tailwindcss` | CSS framework |

---

## Быстрые ссылки

- [Модуль стратегий](STRATEGY_MODULE.md) — как работают стратегии
- [Начало работы](../getting-started/README.md) — руководство по настройке
- [FAQ](../faq/README.md) — часто задаваемые вопросы

---

## Разработчикам

**Хотите внести вклад?**
- Прочитайте документацию модулей выше
- Посмотрите [открытые вопросы](https://github.com/NoFxAiOS/nofx/issues)
- Присоединяйтесь к сообществу

**Репозиторий:** https://github.com/NoFxAiOS/nofx

---

[← Вернуться к документации](../README.md)
