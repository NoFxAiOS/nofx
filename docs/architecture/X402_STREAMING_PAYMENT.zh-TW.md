# x402 串流付款架構

**語言：** [English](X402_STREAMING_PAYMENT.md) | [繁體中文](X402_STREAMING_PAYMENT.zh-TW.md)

## 總覽

NOFX 透過 claw402 閘道呼叫 AI 模型（DeepSeek、GPT、Claude 等），使用 [x402 通訊協定](https://github.com/coinbase/x402) 以 Base L2 上的 USDC 逐筆請求付費。

本文件描述 SSE 串流呼叫模式的完整實作，包括用戶端、伺服器與計費邏輯。

## 為什麼需要串流

```
NOFX（用戶端）  ──→  Cloudflare（閒置 100 秒上限）  ──→  claw402（閘道）  ──→  AI 上游
```

- DeepSeek 推理需要 60–180 秒（最長 5 分鐘）
- Cloudflare 對閒置連線強制執行 **100 秒硬上限**，逾時會回傳 520/EOF
- 非串流模式：用戶端在推理完成前收不到任何資料 —— Cloudflare 會在 100 秒後中斷連線
- 串流模式：第一個位元組在數秒內送達，後續片段持續流動，讓 Cloudflare 保持連線

## 端到端請求流程

```
                       NOFX 用戶端                        claw402 閘道                     AI 上游
                            │                                    │                                │
  ── 階段 1：付款 ───────────────────────────────────────────────────────────────────────────────
                            │                                    │                                │
  1. POST /api/v1/ai/...   │ ─── body + stream:true ──────────→ │                                │
     （無付款標頭）          │                                    │                                │
                            │ ←── 402 + Payment-Required ────── │                                │
                            │     （base64 JSON：price/chain/asset）                              │
                            │                                    │                                │
  2. EIP-712 簽章           │                                    │                                │
     （USDC TransferWithAuth）│                                  │                                │
                            │                                    │                                │
  3. POST + X-Payment 標頭  │ ─── body + signature ────────────→ │                                │
                            │                                    │ ── 驗證簽章 → 協調器            │
                            │                                    │ ←── OK ──────────── 協調器     │
                            │                                    │ ── 結算 USDC ───→ 協調器       │
                            │                                    │ ←── tx hash ─────── 協調器     │
                            │                                    │                                │
  ── 階段 2：串流回應 ───────────────────────────────────────────────────────────────────────────
                            │                                    │                                │
                            │ ←── 200 OK ────────────────────── │ ─── POST stream:true ────────→ │
                            │ ←── data: {"choices":[...]} ───── │ ←── SSE 片段 ────────────────  │
                            │ ←── data: {"choices":[...]} ───── │ ←── SSE 片段 ────────────────  │
                            │ ←── ...（持續）────────────────── │ ←── ... ─────────────────────── │
                            │ ←── data: [DONE] ──────────────── │ ←── data: [DONE] ────────────── │
```

## 用戶端實作（NOFX）

### 檔案結構

| 檔案 | 職責 |
|------|------|
| `mcp/payment/claw402.go` | Claw402Client —— 模型路由、錢包管理 |
| `mcp/payment/x402.go` | x402 付款流程核心 —— DoX402RequestStream、X402CallStream |
| `mcp/client.go` | ParseSSEStream —— 共用的 SSE 解析函式 |

### 呼叫鏈

```
Claw402Client.Call()
  └→ X402CallStream()                          // x402.go:380
       ├→ 構築請求 body + 注入 stream:true
       ├→ DoX402RequestStream()                // x402.go:239
       │    ├→ 送出初始請求（無付款標頭）
       │    ├→ 收到 402 → 解析 Payment-Required 標頭
       │    ├→ signFn() → EIP-712 簽章
       │    └→ 以 X-Payment 標頭送出重試請求 → 回傳 open *http.Response
       │
       ├→ 啟動閒置逾時看門狗（90 秒無資料 → 中斷連線）
       ├→ TeeReader：同時進行 SSE 解析 + 原始位元組緩衝
       ├→ ParseSSEStream()                     // client.go:703
       │    ├→ bufio.Scanner 逐行讀取
       │    ├→ 解析 "data: {...}" → OpenAI chunk 格式
       │    └→ 累積文字 + 呼叫 onChunk 回呼
       │
       └→ 後援：若 SSE 沒有產生任何內容，改為對緩衝的 bodyBuf 嘗試 JSON 解析
```

### 請求識別

每個請求都帶有 `X-Client-ID: nofx` 標頭（`x402.go:473`），讓 claw402 能識別請求來源，供日誌與監控使用。

### 模型路由

`claw402ModelEndpoints` 將使用者易用的模型名稱對應到 API 路徑：

```go
"deepseek"     → "/api/v1/ai/deepseek/chat"
"gpt-5.4"      → "/api/v1/ai/openai/chat/5.4"
"claude-opus"  → "/api/v1/ai/anthropic/messages/opus"
"qwen-max"     → "/api/v1/ai/qwen/chat/max"
// ... 更多
```

Anthropic 端點（含 `/anthropic/`）會自動切換為 Messages API 線路格式。

## 伺服器實作（claw402）

### 核心問題：ginmw 與 SSE 不相容

Coinbase 標準的 Gin 中介層 `ginmw.PaymentMiddlewareFromConfig` 內部運作方式如下：

```
1. 用 responseCapture 包裝 c.Writer（所有寫入都進緩衝區）
2. c.Next() —— handler 執行，SSE 片段全部進緩衝區
3. handler 完成後才結算付款
4. 結算成功後才把緩衝內容寫給用戶端
```

問題：
- SSE 片段被緩衝 —— 用戶端數分鐘收不到資料
- Cloudflare 在 100 秒後中斷連線 → 520 錯誤
- Handler 執行時間過長（5 分鐘），結算的 context 過期

### 解決方案：streamAwareX402Middleware

雙路徑設計（`internal/gateway/x402.go`）：

```go
func streamAwareX402Middleware(streamServer, standardMW) {
    return func(c *gin.Context) {
        if !isStreamingBody(c) {
            standardMW(c)   // 非串流 → 標準 ginmw（經實戰驗證）
            return
        }
        // 串流 → 自訂路徑
    }
}
```

#### 非串流路徑

完全委託給 `ginmw.PaymentMiddlewareFromConfig`，没有任何自訂邏輯。

#### 串流路徑（結算前）

```
1. isStreamingBody(c) —— 讀取 body 檢查是否有 {"stream": true}，然後還原 body
2. streamServer.RequiresPayment(reqCtx) —— 這個路由需要付費嗎？
3. streamServer.ProcessHTTPRequest() —— 驗證 X-Payment 簽章
4. handleStreamingPayment()：
   a. ProcessSettlement() —— 在鏈上結算 USDC（先收款）
   b. c.Next() —— 交給 HandleAPIKeyStream
   c. SSE 片段直接寫入 c.Writer（沒有 responseCapture 緩衝）
```

主要差異：

| | 標準 ginmw（非串流） | 自訂路徑（串流） |
|---|---|---|
| 結算時機 | handler 完成**之後** | handler 開始**之前** |
| 回應緩衝 | `responseCapture` 緩衝一切 | 無緩衝，直接寫入用戶端 |
| 逾時風險 | handler 緩慢導致 context 過期 | 結算使用 `context.Background()` |
| SSE 相容 | 否 | 是 |

## 計費邏輯

### x402 通訊協定流程

x402 是 Coinbase 提出的 HTTP 402 付款通訊協定。核心角色：

- **資源伺服器**（claw402）—— 提供付費 API
- **用戶端**（NOFX）—— 消費者，持有 EVM 錢包
- **協調器（Facilitator）**（Coinbase CDP）—— 驗證簽章、執行鏈上結算

### 付款簽章（EIP-712）

用戶端簽章類型：USDC `TransferWithAuthorization`

```
1. 從 402 回應收到 Payment-Required 標頭（base64 JSON）
2. 解碼後取得：
   - scheme: "exact"
   - network: "eip155:8453"（Base L2）
   - amount: USDC 金額（例如 "3000" = $0.003）
   - asset: USDC 合約地址
   - payTo: claw402 收款地址
3. 用錢包私鑰以 EIP-712 簽章，授權從使用者錢包轉 USDC 到 payTo
4. 將簽章放入 X-Payment + Payment-Signature 標頭
```

### 定價模式

每條 AI 模型路由在 claw402 中各自設定價格：

| 模式 | 說明 | 範例 |
|------|------|------|
| 固定價格 | 直接透過 `user_price` 欄位指定 | 每筆請求 `$0.003` |
| 基於 token 的動態計價 | 依請求 token 數量計算 | 每 1K tokens `$0.001` |
| Dispatch 後援 | SDK 相容路由的預設價格 | 每筆請求 `$0.01` |

```go
// 固定價格
price := fmt.Sprintf("$%s", route.UserPrice)

// 動態計價
price = DynamicPriceFunc(func(ctx, reqCtx) (Price, error) {
    return resolveDynamicPrice(ctx, reqCtx, rule)
})
```

### 重試邏輯與防止重複扣款

```go
const X402MaxPaymentRetries = 5
const X402RetryBaseWait     = 3 * time.Second
```

- **5xx 錯誤** → 指數退避重試（3s、6s、9s……），不重新簽章（沿用同一筆付款授權）
- **又收到 402** → 前一個簽章已過期，重新簽章並重試（鏈上授權自動失效，**不會重複扣款**）
- **4xx（非 402）** → 不可重試，立即失敗
- 外層重試設為 1（`WithMaxRetries(1)`），防止外層重試造成重複付款

### 結算時機：串流 vs 非串流

| | 非串流 | 串流 |
|---|---|---|
| 結算時機 | 收到完整回應後 | 串流開始前 |
| 風險 | 低（扣款前已確認內容） | 稍高（看到內容前已扣款） |
| 必要性 | 標準模式 | 必須先扣款，否則 SSE 會被緩衝 |

## 逾時設定

| 位置 | 逾時 | 用途 |
|----------|---------|---------|
| NOFX `X402Timeout` | 5 分鐘 | HTTP 用戶端整體逾時 |
| NOFX `x402StreamIdleTimeout` | 90s | SSE 閒置中斷（防止卡死） |
| NOFX `CallWithRequestStream` 閒置 | 60s | 非 x402 串流的閒置逾時 |
| claw402 `ResponseHeaderTimeout` | 120s | 等待 AI 上游的第一個位元組 |
| claw402 `streamingHTTP.Timeout` | 0（不限制） | SSE 串流可無限持續 |
| claw402 `standardMW WithTimeout` | 10 分鐘 | 非串流 ginmw 整體逾時 |
| claw402 `x402PaymentTimeout` | 30s | 付款驗證／結算逾時 |

## SSE 容錯

### TeeReader 雙重解析

```go
var bodyBuf bytes.Buffer
tee := io.TeeReader(resp.Body, &bodyBuf)
text, sseErr := ParseSSEStream(tee, onChunk, onLine)

if text != "" {
    return text, nil  // SSE 成功
}
// SSE 沒有產生任何內容 → 對 bodyBuf 嘗試 JSON 解析（伺服器可能回傳了非串流 JSON）
jsonText, _ := ParseMCPResponse(bodyBuf.Bytes())
```

### 閒置逾時看門狗

```go
go func() {
    t := time.NewTimer(90s)
    for {
        select {
        case <-t.C:
            cancel()  // 逾時 → 取消 context → 關閉 TCP → body.Read() 回傳錯誤
        case <-resetCh:
            t.Reset(90s)  // 收到 SSE 行 → 重設計時器
        }
    }
}()
```

每收到一行 SSE 就會重設計時器。如果 90 秒內沒有任何資料送達，context 會被取消、TCP 連線會被關閉，防止無限阻塞。

## 相關檔案

### NOFX（用戶端）
- `mcp/payment/claw402.go` —— Claw402Client 進入點
- `mcp/payment/x402.go` —— x402 付款流程（DoX402Request、DoX402RequestStream、X402CallStream）
- `mcp/payment/x402_sign.go` —— EIP-712 簽章實作
- `mcp/client.go` —— ParseSSEStream、CallWithRequestStream

### claw402（伺服器）
- `internal/gateway/x402.go` —— x402 中介層（streamAwareX402Middleware）
- `internal/gateway/proxy/stream.go` —— SSE proxy（HandleAPIKeyStream）
- `internal/config/` —— 路由設定（定價、模型對應）