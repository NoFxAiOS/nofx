# x402 流式支付架构

**语言:** [English](X402_STREAMING_PAYMENT.md) | [中文](X402_STREAMING_PAYMENT.zh-CN.md)

## 概述

NOFX 通过 claw402 网关调用 AI 模型（DeepSeek、GPT、Claude 等），使用 [x402 协议](https://github.com/coinbase/x402) 在 Base L2 上以 USDC 按请求付费。

本文档描述 SSE 流式调用模式的完整实现，包括客户端、服务端和计费逻辑。

## 为什么需要流式传输

```
NOFX (client)  ──→  Cloudflare (100s idle limit)  ──→  claw402 (gateway)  ──→  AI upstream
```

- DeepSeek 推理耗时 60–180 秒（最长 5 分钟）
- Cloudflare 对空闲连接强制执行 **100 秒硬限制**，超时返回 520/EOF
- 非流式模式：客户端在推理完成前收不到任何数据 — Cloudflare 在 100 秒后断开连接
- 流式模式：首字节在几秒内到达，后续 chunk 持续流动，保持 Cloudflare 连接存活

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
| `mcp/payment/x402.go` | x402 支付流程核心 — DoX402RequestStream, X402CallStream |
| `mcp/client.go` | ParseSSEStream — 共享 SSE 解析函数 |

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

每个请求携带 `X-Client-ID: nofx` 头（`x402.go:473`），允许 claw402 识别请求来源用于日志和监控。

### 模型路由

`claw402ModelEndpoints` 将用户友好的模型名称映射到 API 路径：

```go
"deepseek"     → "/api/v1/ai/deepseek/chat"
"gpt-5.4"      → "/api/v1/ai/openai/chat/5.4"
"claude-opus"  → "/api/v1/ai/anthropic/messages/opus"
"qwen-max"     → "/api/v1/ai/qwen/chat/max"
// ... more
```

包含 `/anthropic/` 的 Anthropic 端点自动切换到 Messages API 线路格式。

## 服务端实现（claw402）

### 核心问题：ginmw 与 SSE 不兼容

Coinbase 的标准 Gin 中间件 `ginmw.PaymentMiddlewareFromConfig` 内部工作方式如下：

```
1. Wrap c.Writer with responseCapture (all writes go to buffer)
2. c.Next() — handler runs, SSE chunks all go
3. Check payment status
4. If paid: copy buffer to real writer
```

这对普通 JSON 响应有效，但对 SSE 流式传输会失败：
- SSE chunk 写入 `responseCapture` 缓冲区，不发送到客户端
- 处理器在流式传输时不会"完成"，所以缓冲区永远不会刷新
- 客户端永远收不到数据，最终超时

### 解决方案：流式感知的 x402 中间件

自定义中间件 `streamAwareX402Middleware` 在支付处理前检测流式请求：

```go
func streamAwareX402Middleware(streamServer *x402.StreamServer, standardMW gin.HandlerFunc) gin.HandlerFunc {
    return func(c *gin.Context) {
        if isStreamingRequest(c) {
            // 流式路径：在处理器运行前结算
            handleStreamingPayment(c, streamServer)
        } else {
            // 非流式路径：使用标准 ginmw
            standardMW(c)
        }
    }
}
```

#### 流式路径（预结算）

```
1. isStreamingBody(c) — 读取 body 检查 {"stream": true}，恢复 body
2. streamServer.RequiresPayment(reqCtx) — 此路由是否需要支付？
3. streamServer.ProcessHTTPRequest() — 验证 X-Payment 签名
4. handleStreamingPayment():
   a. ProcessSettlement() — 链上结算 USDC（先收款）
   b. c.Next() — 传递给 HandleAPIKeyStream
   c. SSE chunk 直接写入 c.Writer（无 responseCapture 缓冲区）
```

关键差异：

| | 标准 ginmw（非流式） | 自定义路径（流式） |
|---|---|---|
| 结算时机 | 处理器完成**后** | 处理器启动**前** |
| 响应缓冲区 | `responseCapture` 缓冲所有内容 | 无缓冲区，直接写入客户端 |
| 超时风险 | 慢处理器导致上下文过期 | 结算使用 `context.Background()` |
| SSE 兼容 | 否 | 是 |

## 计费逻辑

### x402 协议流程

x402 是 Coinbase 提出的 HTTP 402 支付协议。核心角色：

- **资源服务器**（claw402）— 提供付费 API
- **客户端**（NOFX）— 消费者，持有 EVM 钱包
- **Facilitator**（Coinbase CDP）— 验证签名、执行链上结算

### 支付签名（EIP-712）

客户端签名类型：USDC `TransferWithAuthorization`

```
1. 从 402 响应接收 Payment-Required 头（base64 JSON）
2. 解码获取：
   - scheme: "exact"
   - network: "eip155:8453" (Base L2)
   - amount: USDC 金额（例如，"3000" = $0.003）
   - asset: USDC 合约地址
   - payTo: claw402 收款地址
3. 使用钱包私钥通过 EIP-712 签名，授权从用户钱包向 payTo 转账 USDC
4. 将签名放入 X-Payment + Payment-Signature 头
```

### 定价模型

每个 AI 模型路由在 claw402 中配置了自己的价格：

| 模式 | 描述 | 示例 |
|------|------|------|
| 固定价格 | 通过 `user_price` 字段直接指定 | 每次请求 `$0.003` |
| 基于 token 的动态定价 | 根据请求 token 数量计算 | 每 1K token `$0.001` |
| 调度回退 | SDK 兼容路由的默认价格 | 每次请求 `$0.01` |

```go
// 固定价格
price := fmt.Sprintf("$%s", route.UserPrice)

// 动态定价
price = DynamicPriceFunc(func(ctx, reqCtx) (Price, error) {
    return resolveDynamicPrice(ctx, reqCtx, rule)
})
```

### 重试逻辑与重复扣费防护

```go
const X402MaxPaymentRetries = 5
const X402RetryBaseWait     = 3 * time.Second
```

- **5xx 错误** → 指数退避重试（3s、6s、9s...），不重新签名（同一支付授权）
- **另一个 402** → 前一签名过期，重新签名并重试（链上授权自动失效，**不会重复扣费**）
- **4xx（非 402）** → 不可重试，立即失败
- 外层重试设置为 1（`WithMaxRetries(1)`）以防止外层重试导致重复支付

### 结算时机：流式 vs 非流式

| | 非流式 | 流式 |
|---|---|---|
| 结算时机 | 收到完整响应后 | 流式传输开始前 |
| 风险 | 低（收费前确认内容） | 略高（看到内容前收费） |
| 必要性 | 标准模式 | 必须先收费，否则 SSE 会被缓冲 |

## 超时配置

| 位置 | 超时 | 用途 |
|------|------|------|
| NOFX `X402Timeout` | 5 分钟 | HTTP 客户端总超时 |
| NOFX `x402StreamIdleTimeout` | 90s | SSE 空闲断开（防止挂起） |
| NOFX `CallWithRequestStream` idle | 60s | 非 x402 流式的空闲超时 |
| claw402 `ResponseHeaderTimeout` | 120s | 等待 AI 上游首字节 |
| claw402 `streamingHTTP.Timeout` | 0（无限） | SSE 流可持续无限时间 |
| claw402 `standardMW WithTimeout` | 10 分钟 | 非流式 ginmw 总超时 |
| claw402 `x402PaymentTimeout` | 30s | 支付验证/结算超时 |

## SSE 容错

### TeeReader 双重解析

```go
var bodyBuf bytes.Buffer
tee := io.TeeReader(resp.Body, &bodyBuf)
text, sseErr := ParseSSEStream(tee, onChunk, onLine)

if text != "" {
    return text, nil  // SSE 成功
}
// SSE 未产生任何内容 → 尝试对 bodyBuf 进行 JSON 解析（服务器可能返回了非流式 JSON）
jsonText, _ := ParseMCPResponse(bodyBuf.Bytes())
```

### 空闲超时常看门狗

```go
go func() {
    t := time.NewTimer(90s)
    for {
        select {
        case <-t.C:
            cancel()  // 超时 → 取消上下文 → 关闭 TCP → body.Read() 返回错误
        case <-resetCh:
            t.Reset(90s)  // 收到 SSE 行 → 重置计时器
        }
    }
}()
```

每个传入的 SSE 行重置计时器。如果 90 秒内没有数据到达，上下文被取消，TCP 连接关闭，防止无限阻塞。

## 相关文件

### NOFX（客户端）
- `mcp/payment/claw402.go` — Claw402Client 入口点
- `mcp/payment/x402.go` — x402 支付流程（DoX402Request, DoX402RequestStream, X402CallStream）
- `mcp/payment/x402_sign.go` — EIP-712 签名实现
- `mcp/client.go` — ParseSSEStream, CallWithRequestStream

### claw402（服务端）
- `internal/gateway/x402.go` — x402 中间件（streamAwareX402Middleware）
- `internal/gateway/proxy/stream.go` — SSE 代理（HandleAPIKeyStream）
- `internal/config/` — 路由配置（定价、模型映射）
