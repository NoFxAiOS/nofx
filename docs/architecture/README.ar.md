# وثائق بنية NOFX

**اللغة:** [English](README.md) | [中文](README.zh-CN.md) | [العربية](README.ar.md)

وثائق تقنية للمطورين الراغبين في فهم البنية الداخلية لـ NOFX.

---

## نظرة عامة

NOFX منصة تداول بالذكاء الاصطناعي متكاملة لأسواق العملات الرقمية والأسهم الأمريكية:

- **الواجهة الخلفية:** Go (إطار Gin، SQLite)
- **الواجهة الأمامية:** React/TypeScript (Vite، TailwindCSS)
- **نماذج الذكاء الاصطناعي:** DeepSeek، Qwen، OpenAI (GPT-5.2)، Claude، Gemini، Grok، Kimi
- **المنصات:** Binance، Bybit، OKX، Hyperliquid، Aster، Lighter

---

## بنية النظام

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

## وثائق الوحدات

### الوحدات الأساسية

| الوحدة | الوصف | الوثائق |
|--------|-------|---------|
| **Strategy Studio** | إعداد الاستراتيجية، اختيار العملات، تجميع البيانات، مطالبات الذكاء الاصطناعي | [STRATEGY_MODULE.md](STRATEGY_MODULE.md) |

### نظرة عامة على الوحدات

#### وحدة الاستراتيجية
نظام إعداد استراتيجية متكامل يشمل:
- اختيار مصدر العملات (قائمة ثابتة، مجموعة AI500، ترتيب OI)
- مؤشرات بيانات السوق (K-lines، EMA، MACD، RSI، ATR)
- بناء المطالبات (مطالبة النظام، مطالبة المستخدم، الأقسام)
- تحليل استجابة الذكاء الاصطناعي وتنفيذ القرارات
- تطبيق ضوابط المخاطر

**[اقرأ الوثائق الكاملة →](STRATEGY_MODULE.md)**

---

## بنية المشروع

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

## الاعتماديات الأساسية

### الواجهة الخلفية (Go)

| الحزمة | الغرض |
|--------|-------|
| `gin-gonic/gin` | إطار HTTP API |
| `adshao/go-binance` | عميل Binance API |
| `markcheno/go-talib` | المؤشرات الفنية |
| `golang-jwt/jwt` | مصادقة JWT |

### الواجهة الأمامية (React)

| الحزمة | الغرض |
|--------|-------|
| `react` | إطار واجهة المستخدم |
| `recharts` | الرسوم البيانية والتصورات |
| `swr` | جلب البيانات |
| `zustand` | إدارة الحالة |
| `tailwindcss` | إطار CSS |

---

## روابط سريعة

- [وحدة الاستراتيجية](STRATEGY_MODULE.md) - كيف تعمل الاستراتيجيات
- [البدء](../getting-started/README.md) - دليل الإعداد
- [الأسئلة الشائعة](../faq/README.md) - الأسئلة المتكررة

---

## للمطورين

**هل تريد المساهمة؟**
- اقرأ وثائق الوحدات أعلاه
- تحقق من [المشكلات المفتوحة](https://github.com/NoFxAiOS/nofx/issues)
- انضم إلى مجتمعنا

**المستودع:** https://github.com/NoFxAiOS/nofx

---

[← العودة إلى الوثائق](../README.md)
