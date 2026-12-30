# Documentação de Arquitetura do NOFX

**Idioma:** [English](README.md) | [中文](README.zh-CN.md) | [Português](README.pt-BR.md)

Documentação técnica para desenvolvedores que desejam entender o funcionamento interno do NOFX.

---

## Visão Geral

O NOFX é uma plataforma de negociação com IA full-stack para os mercados de criptomoedas e ações americanas:

- **Backend:** Go (framework Gin, SQLite)
- **Frontend:** React/TypeScript (Vite, TailwindCSS)
- **Modelos de IA:** DeepSeek, Qwen, OpenAI (GPT-5.2), Claude, Gemini, Grok, Kimi
- **Corretoras:** Binance, Bybit, OKX, Hyperliquid, Aster, Lighter

---

## Arquitetura do Sistema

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

## Documentação dos Módulos

### Módulos Principais

| Módulo | Descrição | Documentação |
|--------|-----------|--------------|
| **Strategy Studio** | Configuração de estratégias, seleção de moedas, montagem de dados, prompts de IA | [STRATEGY_MODULE.md](STRATEGY_MODULE.md) |

### Visão Geral dos Módulos

#### Módulo de Estratégia
Sistema completo de configuração de estratégias, incluindo:
- Seleção de fonte de moedas (lista estática, pool AI500, ranking de OI)
- Indicadores de dados de mercado (candlesticks, EMA, MACD, RSI, ATR)
- Construção de prompts (prompt de sistema, prompt de usuário, seções)
- Análise de respostas da IA e execução de decisões
- Aplicação de controle de risco

**[Ler a Documentação Completa →](STRATEGY_MODULE.md)**

---

## Estrutura do Projeto

```
nofx/
├── main.go                    # Ponto de entrada
├── api/                       # HTTP API (framework Gin)
├── trader/                    # Camada de execução de negociações
├── strategy/                  # Motor de estratégias
├── market/                    # Serviço de dados de mercado
├── mcp/                       # Clientes de modelos de IA
├── store/                     # Operações de banco de dados
├── auth/                      # Autenticação JWT
├── manager/                   # Gerenciamento de múltiplos traders
└── web/                       # Frontend React
    ├── src/pages/             # Componentes de página
    ├── src/components/        # Componentes compartilhados
    └── src/lib/api.ts         # Cliente API
```

---

## Dependências Principais

### Backend (Go)

| Pacote | Finalidade |
|---------|---------|
| `gin-gonic/gin` | Framework para API HTTP |
| `adshao/go-binance` | Cliente da API Binance |
| `markcheno/go-talib` | Indicadores técnicos |
| `golang-jwt/jwt` | Autenticação JWT |

### Frontend (React)

| Pacote | Finalidade |
|---------|---------|
| `react` | Framework de UI |
| `recharts` | Gráficos e visualizações |
| `swr` | Busca de dados |
| `zustand` | Gerenciamento de estado |
| `tailwindcss` | Framework CSS |

---

## Links Rápidos

- [Módulo de Estratégia](STRATEGY_MODULE.md) - Como as estratégias funcionam
- [Primeiros Passos](../getting-started/README.md) - Guia de configuração
- [FAQ](../faq/README.md) - Perguntas frequentes

---

## Para Desenvolvedores

**Quer contribuir?**
- Leia a documentação dos módulos acima
- Confira as [Open Issues](https://github.com/NoFxAiOS/nofx/issues)
- Junte-se à nossa comunidade

**Repositório:** https://github.com/NoFxAiOS/nofx

---

[← Voltar para a Documentação](../README.md)
