# Documentação de Arquitetura do NOFX

**Idioma:** [English](README.md) | [中文](README.zh-CN.md) | [Русский](README.ru.md) | [Português (BR)](README.pt-BR.md)

Documentação técnica para desenvolvedores que desejam entender os detalhes internos do NOFX.

---

## Visão geral

O NOFX é uma plataforma completa de trading com IA para mercados de criptomoedas e ações dos EUA:

- **Backend:** Go (framework Gin, SQLite)
- **Frontend:** React/TypeScript (Vite, TailwindCSS)
- **Modelos de IA:** DeepSeek, Qwen, OpenAI (GPT-5.2), Claude, Gemini, Grok, Kimi
- **Exchanges:** Binance, Bybit, OKX, Hyperliquid, Aster, Lighter

---

## Arquitetura do sistema

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Plataforma NOFX                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────┐  ┌─────────────────────────────────────┐│
│  │  Strategy   │  │              Live Trading           ││
│  │   Studio    │  │              (Auto Trader)          ││
│  └──────┬──────┘  └──────────────────┬──────────────────┘│
│         │                            │                   │
│         └────────────────────────────┘                   │
│                                    │                                        │
│                          ┌─────────▼─────────┐                              │
│                          │   Core Services   │                              │
│                          │  - Market Data    │                              │
│                          │  - AI Providers   │                              │
│                          │  - Risk Control   │                              │
│                          └─────────┬─────────┐                              │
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

## Documentação dos módulos

### Módulos principais

| Módulo | Descrição | Documentação |
|--------|-------------|---------------|
| **Strategy Studio** | Configuração de estratégias, seleção de moedas, montagem de dados e prompts de IA | [STRATEGY_MODULE.md](STRATEGY_MODULE.md) |

### Visão dos módulos

#### Módulo de estratégia
Sistema completo de configuração de estratégias, incluindo:
- Seleção de fontes de moedas (lista estática, pool AI500, ranking de OI)
- Indicadores de dados de mercado (candles, EMA, MACD, RSI, ATR)
- Construção de prompts (prompt de sistema, prompt do usuário, seções)
- Análise das respostas da IA e execução das decisões
- Aplicação dos controles de risco

**[Ver documentação completa →](STRATEGY_MODULE.md)**

---

## Estrutura do projeto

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

## Dependências principais

### Backend (Go)

| Pacote | Finalidade |
|---------|-------------|
| `gin-gonic/gin` | Framework de API HTTP |
| `adshao/go-binance` | Cliente da API da Binance |
| `markcheno/go-talib` | Indicadores técnicos |
| `golang-jwt/jwt` | Autenticação JWT |

### Frontend (React)

| Pacote | Finalidade |
|---------|-------------|
| `react` | Framework de UI |
| `recharts` | Gráficos e visualizações |
| `swr` | Requisição de dados |
| `zustand` | Gerenciamento de estado |
| `tailwindcss` | Framework de CSS |

---

## Links rápidos

- [Módulo de estratégia](STRATEGY_MODULE.md) - Como as estratégias funcionam
- [Primeiros passos](../getting-started/README.md) - Guia de configuração
- [FAQ](../faq/README.md) - Perguntas frequentes

---

## Para desenvolvedores

**Quer contribuir?**
- Leia a documentação dos módulos acima
- Consulte as [issues abertas](https://github.com/NoFxAiOS/nofx/issues)
- Participe da nossa comunidade

**Repositório:** https://github.com/NoFxAiOS/nofx

---

[← Voltar para a documentação](../README.md)
