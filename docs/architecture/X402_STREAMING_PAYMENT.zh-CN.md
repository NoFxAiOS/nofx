# x402 流式付款架构

## 概览

NOFX 通过 claw402 网关调用 AI 模型（DeepSeek、GPT、Claude 等），使用 [x402 协议](https://github.com/coinbase/x402) 以 Base L2 上的 USDC 按请求付款。

本文档描述 SSE 流式调用模式的完整实现，包括客户端、服务端与计费逻辑。

## 为什么需要流式传输

```
NOFX (client)  ──→  Cloudflare (100s idle limit)  ──→  claw402 (gateway)  ──→  AI upstream
```

- DeepSeek 推理需要 60–180 秒（最长 5 分钟）
- Cloudflare 对空闲连接强制 **100 秒硬上限**，超时返回 520/EOF
- 非流式模式：推理完成前客户端收不到任何数据——Cloudflare 在 100 秒后断开
- 流式模式：首字节在数秒内到达，后续 chunk 持续流动，使 Cloudflare 保持连接

## 端到端请求流程

```
                       NOFX Client                           claw402 Gateway                    AI Upstream
                            │                                    │                                │
  ── Phase 1: Payment ──────────────────────────────────────────────────────────────────────────────
                            │                                    │                                │
  1. POST /api/v1/ai/...   │ ─── body + stream:true ──────────→ │                                │
     (no payment header)    │                                    │                                │
                            │ ←── 402 + Payment-Required ────── │                                │
                            │     (base64 JSON: price/chain/asset)                                │
                            │                                    │                                │
  2. EIP-712 signing        │                                    │                                │
     (USDC TransferWithAuth)│                                    │                                │
                            │                                    │                                │
  3. POST + X-Payment hdr  │ ─── body + signature ────────────→ │                                │
                            │                                    │ ── verify signature → Facilitator
                            │                                    │ ←── OK ──────────── Facilitator
                            │                                    │ ── settle USDC ───→ Facilitator
                            │                                    │ ←── tx hash ─────── Facilitator
                            │                                    │                                │
  ── Phase 2: Streaming Response ───────────────────────────────────────────────────────────────────
                            │                                    │                                │
                            │ ←── 200 OK ────────────────────── │ ─── POST stream:true ────────→ │
                            │ ←── data: {"choices":[...]} ───── │ ←── SSE chunk ────────────────  │
                            │ ←── data: {"choices":[...]} ───── │ ←── SSE chunk ────────────────  │
                            │ ←── ... (continuous) ──────────── │ ←── ... ─────────────────────── │
                            │ ←── data: [DONE] ──────────────── │ ←── data: [DONE] ────────────── │
```

## 客户端实现（NOFX）

### 文件结构

| 文件 | 职责 |
|------|------|
| `mcp/payment/claw402.go` | Claw402Client — 模型路由、钱包管理 |
| `mcp/payment/x402.go` | x402 付款流程核心 — DoX402RequestStream、X402CallStream |
| `mcp/client.go` | ParseSSEStream — 共享的 SSE 解析函数 |

### 调用链

```
Claw402Client.Call()
  └→ X402CallStream()                          // x402.go:380
       ├→ Build request body + inject stream:true
       ├→ DoX402RequestStream()                // x402.go:239
       │    ├→ Send initial request (no payment header)
       │    ├→ Receive 402 → parse Payment-Required header
       │    ├→ signFn() → EIP-712 signature
       │    └→ Send retry request with X-Payment header → return open *http.Response
       │
       ├→ Start idle timeout watchdog (90s with no data → disconnect)
       ├→ TeeReader: simultaneous SSE parsing + raw byte buffering
       ├→ ParseSSEStream()                     // client.go:703
       │    ├→ bufio.Scanner line-by-line read
       │    ├→ Parse "data: {...}" → OpenAI chunk format
       │    └→ Accumulate text + call onChunk callback
       │
       └→ Fallback: if SSE yields nothing, try JSON parsing on buffered bodyBuf
```

### 请求标识

每个请求都携带 `X-Client-ID: nofx` 请求头（`x402.go:473`），使 claw402 能识别请求来源以便记录日志与监控。

### 模型路由

`claw402ModelEndpoints` 将用户友好的模型名映射到 API 路径：

```go
"deepseek"     → "/api/v1/ai/deepseek/chat"
"gpt-5.4"      → "/api/v1/ai/openai/chat/5.4"
"claude-opus"  → "/api/v1/ai/anthropic/messages/opus"
"qwen-max"     → "/api/v1/ai/qwen/chat/max"
// ... more
```

Anthropic 端点（包含 `/anthropic/`）会自动切换到 Messages API wire format。

## 服务端实现（claw402）

### 核心问题：ginmw 与 SSE 不兼容

Coinbase 的标准 Gin 中间件 `ginmw.PaymentMiddlewareFromConfig` 内部工作方式如下：

```
1. Wrap c.Writer with responseCapture (all writes go to buffer)
2. c.Next() — handler runs, SSE chunks all go into buffer
3. Settle payment after handler completes
4. Write buffered content to client only after successful settlement
```

问题：
- SSE chunk 被缓冲——客户端数分钟内收不到数据
- Cloudflare 在 100 秒后断开 → 520 错误
- handler 运行时间过长（5 分钟），结算上下文过期

### 解决方案：streamAwareX402Middleware

双路径设计（`internal/gateway/x402.go`）：

```go
func streamAwareX402Middleware(streamServer, standardMW) {
    return func(c *gin.Context) {
        if !isStreamingBody(c) {
            standardMW(c)   // Non-streaming → standard ginmw (battle-tested)
            return
        }
        // Streaming → custom path
    }
}
```

#### 非流式路径

完全委托给 `ginmw.PaymentMiddlewareFromConfig`，无自定义逻辑。

#### 流式路径（预结算）

```
1. isStreamingBody(c) — read body to check for {"stream": true}, restore body
2. streamServer.RequiresPayment(reqCtx) — does this route require payment?
3. streamServer.ProcessHTTPRequest() — verify X-Payment signature
4. handleStreamingPayment():
   a. ProcessSettlement() — settle USDC on-chain (collect payment first)
   b. c.Next() — pass to HandleAPIKeyStream
   c. SSE chunks write directly to c.Writer (no responseCapture buffer)
```

关键区别：

| | 标准 ginmw（非流式） | 自定义路径（流式） |
|---|---|---|
| 结算时机 | handler 完成**之后** | handler 开始**之前** |
| 响应缓冲 | `responseCapture` 缓冲全部内容 | 无缓冲，直接写入客户端 |
| 超时风险 | handler 慢则上下文过期 | 结算使用 `context.Background()` |
| SSE 兼容 | 否 | 是 |

## 计费逻辑

### x402 协议流程

x402 是 Coinbase 提出的 HTTP 402 付款协议。核心角色：

- **Resource Server**（claw402）— 提供付费 API
- **Client**（NOFX）— 消费者，持有 EVM 钱包
- **Facilitator**（Coinbase CDP）— 校验签名，执行链上结算

### 付款签名（EIP-712）

客户端签名类型：USDC `TransferWithAuthorization`

```
1. Receive Payment-Required header from 402 response (base64 JSON)
2. Decode to get:
   - scheme: "exact"
   - network: "eip155:8453" (Base L2)
   - amount: USDC amount (e.g., "3000" = $0.003)
   - asset: USDC contract address
   - payTo: claw402 recipient address
3. Sign with wallet private key using EIP-712, authorizing USDC transfer from user wallet to payTo
4. Place signature in X-Payment + Payment-Signature headers
```

### 定价模式

claw402 中每个 AI 模型路由都有各自配置的价格：

| 模式 | 说明 | 示例 |
|------|------|------|
| 固定价格 | 由 `user_price` 字段直接指定 | 每请求 `$0.003` |
| 按 token 动态定价 | 按请求 token 数计算 | 每 1K tokens `$0.001` |
| Dispatch 回退 | SDK 兼容路由的默认价格 | 每请求 `$0.01` |

```go
// Fixed price
price := fmt.Sprintf("$%s", route.UserPrice)

// Dynamic pricing
price = DynamicPriceFunc(func(ctx, reqCtx) (Price, error) {
    return resolveDynamicPrice(ctx, reqCtx, rule)
})
```

### 重试逻辑与防重复收费

```go
const X402MaxPaymentRetries = 5
const X402RetryBaseWait     = 3 * time.Second
```

- **5xx 错误** → 指数退避重试（3s、6s、9s...），不重新签名（同一付款授权）
- **再次收到 402** → 上一份签名已过期，重新签名并重试（链上授权自动失效，**不会重复收费**）
- **4xx（非 402）** → 不可重试，立即失败
- 外层重试设为 1（`WithMaxRetries(1)`），防止外层重试导致重复付款

### 结算时机：流式 vs 非流式

| | 非流式 | 流式 |
|---|---|---|
| 结算时机 | 收到完整响应之后 | 流式传输开始之前 |
| 风险 | 低（确认内容后再收费） | 略高（看到内容前先收费） |
| 必要性 | 标准模式 | 必须先收费，否则 SSE 会被缓冲 |

## 超时配置

| 位置 | 超时 | 用途 |
|------|------|------|
| NOFX `X402Timeout` | 5 min | HTTP 客户端整体超时 |
| NOFX `x402StreamIdleTimeout` | 90s | SSE 空闲断开（防挂起） |
| NOFX `CallWithRequestStream` 空闲 | 60s | 非 x402 流式传输的空闲超时 |
| claw402 `ResponseHeaderTimeout` | 120s | 等待 AI 上游首字节 |
| claw402 `streamingHTTP.Timeout` | 0（不限） | SSE 流可持续任意时长 |
| claw402 `standardMW WithTimeout` | 10 min | 非流式 ginmw 整体超时 |
| claw402 `x402PaymentTimeout` | 30s | 付款校验/结算超时 |

## SSE 容错

### TeeReader 双重解析

```go
var bodyBuf bytes.Buffer
tee := io.TeeReader(resp.Body, &bodyBuf)
text, sseErr := ParseSSEStream(tee, onChunk, onLine)

if text != "" {
    return text, nil  // SSE succeeded
}
// SSE yielded nothing → try JSON parsing on bodyBuf (server may have returned non-streaming JSON)
jsonText, _ := ParseMCPResponse(bodyBuf.Bytes())
```

### 空闲超时看门狗

```go
go func() {
    t := time.NewTimer(90s)
    for {
        select {
        case <-t.C:
            cancel()  // timeout → cancel context → close TCP → body.Read() returns error
        case <-resetCh:
            t.Reset(90s)  // received SSE line → reset timer
        }
    }
}()
```

每个到达的 SSE 行都会重置计时器。若 90 秒内无数据，上下文被取消、TCP 连接被关闭，防止无限期阻塞。

## 相关文件

### NOFX（客户端）
- `mcp/payment/claw402.go` — Claw402Client 入口
- `mcp/payment/x402.go` — x402 付款流程（DoX402Request、DoX402RequestStream、X402CallStream）
- `mcp/payment/x402_sign.go` — EIP-712 签名实现
- `mcp/client.go` — ParseSSEStream、CallWithRequestStream

### claw402（服务端）
- `internal/gateway/x402.go` — x402 中间件（streamAwareX402Middleware）
- `internal/gateway/proxy/stream.go` — SSE 代理（HandleAPIKeyStream）
- `internal/config/` — 路由配置（定价、模型映射）
