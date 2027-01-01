# תיעוד הארכיטקטורה של NOFX

**שפה:** [English](README.md) | [עברית](README.he.md) | [中文](README.zh-CN.md)

תיעוד טכני למפתחים שרוצים להבין את הפנים הפנימיים של NOFX.

---

## סקירה כללית

NOFX היא פלטפורמת מסחר מבוססת AI, full-stack, לקריפטו ולמניות בארה"ב:

- **Backend:** Go (Gin framework, SQLite)
- **Frontend:** React/TypeScript (Vite, TailwindCSS)
- **AI Models:** DeepSeek, Qwen, OpenAI (GPT-5.2), Claude, Gemini, Grok, Kimi
- **Exchanges:** Binance, Bybit, OKX, Hyperliquid, Aster, Lighter

---

## ארכיטקטורת המערכת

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

## תיעוד מודולים

### מודולים מרכזיים

| מודול | תיאור | תיעוד |
|--------|-------------|---------------|
| **Strategy Studio** | תצורת אסטרטגיה, בחירת מטבעות, הרכבת נתונים, הנחיות AI | [STRATEGY_MODULE.md](STRATEGY_MODULE.md) |

### סקירת מודולים

#### מודול האסטרטגיה
מערכת תצורת אסטרטגיה מלאה הכוללת:
- בחירת מקור מטבעות (רשימה סטטית, מאגר AI500, דירוג OI)
- אינדיקטורי נתוני שוק (K-lines, EMA, MACD, RSI, ATR)
- בניית הנחיות (system prompt, user prompt, sections)
- ניתוח תגובות AI וביצוע החלטות
- אכיפת בקרת סיכונים

**[קרא את התיעוד המלא ←](STRATEGY_MODULE.md)**

---

## מבנה הפרויקט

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

## תלויות ליבה

### Backend (Go)

| חבילה | מטרה |
|---------|---------|
| `gin-gonic/gin` | HTTP API framework |
| `adshao/go-binance` | Binance API client |
| `markcheno/go-talib` | Technical indicators |
| `golang-jwt/jwt` | JWT authentication |

### Frontend (React)

| חבילה | מטרה |
|---------|---------|
| `react` | UI framework |
| `recharts` | Charts and visualizations |
| `swr` | Data fetching |
| `zustand` | State management |
| `tailwindcss` | CSS framework |

---

## קישורים מהירים

- [מודול האסטרטגיה](STRATEGY_MODULE.md) - איך אסטרטגיות עובדות
- [מדריך התחלה מהירה](../getting-started/README.md) - מדריך התקנה
- [שאלות נפוצות](../faq/README.md) - שאלות נפוצות

---

## למפתחים

**רוצים לתרום?**
- קראו את תיעוד המודולים לעיל
- בדקו את [Open Issues](https://github.com/NoFxAiOS/nofx/issues)
- הצטרפו לקהילה שלנו

**מאגר הקוד:** https://github.com/NoFxAiOS/nofx

---

[→ חזרה לתיעוד](../README.md)
