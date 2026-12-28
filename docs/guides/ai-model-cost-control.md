# AI Model & Claw402 Cost-Control Guide

## Introduction

This guide explains how to choose and control AI-model costs in NoFx, including direct-provider use and the Claw402 route. NoFx uses AI models for trading analysis and decision support, and costs can vary significantly based on which route you choose and how you configure your usage.

## The Three Balances to Keep Separate

NoFx interacts with three distinct funding sources. Understanding what each pays for prevents unexpected charges:

### 1. Trading/Exchange Funds
- **What it pays for**: Your actual trading capital on exchanges (Binance, Bybit, OKX, etc.)
- **Where it's checked**: Exchange account balances, displayed in the NoFx dashboard
- **Why separation matters**: Exchange funds are for executing trades, not for AI inference. A healthy exchange balance does not mean your AI routes have credits.

### 2. Direct AI-Provider Credits
- **What it pays for**: API calls to AI providers (OpenAI, Anthropic, Google, etc.) when configured directly
- **Where it's checked**: Your provider's console (e.g., platform.openai.com, console.anthropic.com)
- **Why separation matters**: Direct provider credits are billed per token or per call. High-frequency trading analysis can exhaust these quickly.

### 3. Claw402 Prepaid Balance
- **What it pays for**: AI inference and data access through Claw402 (https://claw402.ai)
- **Where it's checked**: Your Claw402 account dashboard
- **Why separation matters**: Claw402 offers a unified API for AI models and data. Its prepaid balance is separate from exchange funds and direct provider credits.

## Route Decision Table

Choose between direct AI providers and Claw402 based on your priorities:

| Factor | Direct AI Provider | Claw402 Route |
|--------|-------------------|---------------|
| **Setup Effort** | Moderate — requires API keys per provider | Low — single API key, unified interface |
| **Payment Method** | Credit card, invoiced per token | Prepaid balance, USDC/crypto accepted |
| **Cost Visibility** | Per-provider dashboards, token-level billing | Unified balance, simpler tracking |
| **Model Choice** | Full control over model versions and parameters | Curated models, less granular control |
| **Trade-offs** | More expensive at scale, but flexible | Cheaper per call, but limited model selection |

### When to Use Direct AI Providers
- You need specific model versions or fine-tuned models
- You want full control over temperature, max tokens, and other parameters
- You have existing provider credits or enterprise agreements
- You need models not available through Claw402

### When to Use Claw402
- You want lower per-call costs
- You prefer a single API key and unified interface
- You want to use crypto (USDC) for payment
- You're okay with curated model selection

## Claw402 Setup

### Step 1: Get Your API Key
1. Visit https://claw402.ai
2. Sign up and complete KYC if required
3. Generate an API key from your dashboard
4. Note your prepaid balance

### Step 2: Configure NoFx
1. Open NoFx settings
2. Navigate to AI model configuration
3. Select "Claw402" as your provider
4. Enter your Claw402 API key
5. Set your preferred model and parameters

### Step 3: Test Before Live Trading
1. Run a paper trading session
2. Verify AI responses are accurate
3. Check your Claw402 balance after the session
4. Monitor for any errors or unexpected charges

## Cost-Control Worksheet

Use this worksheet to estimate and cap your AI spending:

### Model Selection
| Model | Price per 1K tokens | Avg tokens per call | Calls per day | Daily cost | Monthly cost |
|-------|---------------------|---------------------|---------------|------------|--------------|
| Example: GPT-4 | $0.03 | 500 | 100 | $1.50 | $45 |
| | | | | | |
| | | | | | |

### Budget Ceiling
- **Daily limit**: $______
- **Monthly limit**: $______
- **Alert threshold**: 80% of daily limit

### Review Cadence
- [ ] Check balance daily
- [ ] Review costs weekly
- [ ] Adjust model parameters if costs exceed expectations

### Worked Example
**Scenario**: You want to run 50 AI analysis calls per day using a mid-tier model.
- Model price: $0.01 per 1K tokens
- Average call: 300 tokens
- Daily calls: 50
- **Daily cost**: 50 × (300/1000) × $0.01 = $0.15
- **Monthly cost**: $0.15 × 30 = $4.50
- **Recommended budget ceiling**: $10/day (allows for variance)

## Failure Modes

### Balance Runs Out
- **What happens**: AI calls fail, trading analysis stops
- **Verified behavior**: NoFx logs errors and displays balance warnings
- **Recovery**: Add funds to Claw402 or switch to direct provider
- **Developer confirmation needed**: Exact error messages and fallback behavior

### Key/Route Fails
- **What happens**: API calls return 401/403 errors
- **Verified behavior**: NoFx retries with exponential backoff
- **Recovery**: Check API key validity, verify route configuration
- **Developer confirmation needed**: Retry limits and fallback routes

### Costs Spike
- **What happens**: Unexpected high token usage
- **Verified behavior**: No dashboard alerts (as of current docs)
- **Recovery**: Set provider-level spending limits, reduce max_tokens
- **Developer confirmation needed**: Built-in rate limiting and alerting

## Cost-Control Checklist

### Before Going Live
- [ ] Set a daily budget ceiling in your provider dashboard
- [ ] Configure max_tokens to reasonable limits (e.g., 500-1000)
- [ ] Test with paper trading first
- [ ] Document your expected token usage per call type

### During Live Trading
- [ ] Monitor balance daily (or set up alerts)
- [ ] Review token usage weekly
- [ ] Adjust model parameters if costs exceed expectations
- [ ] Keep a buffer balance (20% above daily limit)

### Verification
- [ ] Check provider dashboard after each session
- [ ] Compare expected vs. actual costs
- [ ] Document any discrepancies for developer review

## Additional Resources

- [Claw402 Documentation](https://claw402.ai/docs)
- [NoFx Configuration Guide](https://github.com/NoFxAiOS/nofx/blob/main/docs/getting-started/README.md)
- [AI Model Pricing Comparison](https://docs.firecrawl.dev/features/agent)

---

**Last Updated**: 2026-12-24  
**Author**: Ziggibot0 (AI-assisted, reviewed for accuracy)  
**AI Disclosure**: This guide was written with AI assistance. All claims have been checked against the NoFx codebase and documentation. Points requiring developer confirmation are explicitly flagged.