# ארכיטקטורת תשלום זרימה ב-x402

**שפה:** [English](X402_STREAMING_PAYMENT.md) | [עברית](X402_STREAMING_PAYMENT.he.md)

## סקירה

NOFX קורא למודלי AI‏ (DeepSeek, GPT, Claude ועוד) דרך שער claw402, ומשתמש ב[פרוטוקול x402](https://github.com/coinbase/x402) כדי לשלם על כל בקשה בנפרד ב-USDC על Base L2.

מסמך זה מתאר את המימוש המלא של מצב הקריאה בזרימה ב-SSE, כולל צד הלקוח, צד השרת ולוגיקת החיוב.

## מדוע נדרשת זרימה

```
NOFX (client)  ──→  Cloudflare (100s idle limit)  ──→  claw402 (gateway)  ──→  AI upstream
```

- היסק של DeepSeek אורך 60–180 שניות (עד 5 דקות)
- Cloudflare אוכף **מגבלת חומרה של 100 שניות** על חיבורים לא פעילים, ומחזיר 520/EOF בחריגה
- מצב לא-זורם: הלקוח אינו מקבל נתונים עד שההיסק מסתיים — Cloudflare מנתק לאחר 100 שניות
- מצב זורם: הבית הראשון מגיע תוך שניות, ומקטעים עוקבים זורמים ברציפות ושומרים על Cloudflare פעיל

## זרימת בקשה מקצה לקצה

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

## מימוש בצד הלקוח (NOFX)

### מבנה קבצים

| קובץ | אחריות |
|------|----------------|
| `mcp/payment/claw402.go` | Claw402Client — ניתוב מודלים, ניהול ארנק |
| `mcp/payment/x402.go` | ליבת זרימת התשלום של x402 — DoX402RequestStream, X402CallStream |
| `mcp/client.go` | ParseSSEStream — פונקציית פענוח SSE משותפת |

### שרשרת קריאה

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

### זיהוי בקשות

כל בקשה נושאת כותרת `X-Client-ID: nofx`‏ (`x402.go:473`), המאפשרת ל-claw402 לזהות את מקור הבקשה לצורך רישום וניטור.

### ניתוב מודלים

`claw402ModelEndpoints` ממפה שמות מודלים ידידותיים למשתמש לנתיבי API:

```go
"deepseek"     → "/api/v1/ai/deepseek/chat"
"gpt-5.4"      → "/api/v1/ai/openai/chat/5.4"
"claude-opus"  → "/api/v1/ai/anthropic/messages/opus"
"qwen-max"     → "/api/v1/ai/qwen/chat/max"
// ... more
```

נקודות קצה של Anthropic (המכילות `/anthropic/`) עוברות אוטומטית לפורמט Messages API.

## מימוש בצד השרת (claw402)

### הבעיה המרכזית: ginmw אינו תואם SSE

תוכנת הביניים הסטנדרטית של Coinbase ל-Gin בשם `ginmw.PaymentMiddlewareFromConfig` פועלת באופן פנימי כך:

```
1. Wrap c.Writer with responseCapture (all writes go to buffer)
2. c.Next() — handler runs, SSE chunks all go into buffer
3. Settle payment after handler completes
4. Write buffered content to client only after successful settlement
```

בעיות:
- מקטעי SSE נאגרים — הלקוח אינו מקבל נתונים במשך דקות
- Cloudflare מנתק לאחר 100 שניות → שגיאת 520
- ה-handler רץ זמן רב מדי (5 דקות), ההקשר של הסגירה פג

### הפתרון: streamAwareX402Middleware

תכנון דו-נתיבי (`internal/gateway/x402.go`):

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

#### נתיב לא-זורם

מאציל לחלוטין ל-`ginmw.PaymentMiddlewareFromConfig` ללא לוגיקה מותאמת.

#### נתיב זורם (סגירה מוקדמת)

```
1. isStreamingBody(c) — read body to check for {"stream": true}, restore body
2. streamServer.RequiresPayment(reqCtx) — does this route require payment?
3. streamServer.ProcessHTTPRequest() — verify X-Payment signature
4. handleStreamingPayment():
   a. ProcessSettlement() — settle USDC on-chain (collect payment first)
   b. c.Next() — pass to HandleAPIKeyStream
   c. SSE chunks write directly to c.Writer (no responseCapture buffer)
```

הבדלים עיקריים:

| | Standard ginmw (non-streaming) | Custom path (streaming) |
|---|---|---|
| Settlement timing | **After** handler completes | **Before** handler starts |
| Response buffer | `responseCapture` buffers everything | No buffer, writes directly to client |
| Timeout risk | Slow handler causes context expiry | Settlement uses `context.Background()` |
| SSE compatible | No | Yes |

## לוגיקת חיוב

### זרימת פרוטוקול x402

x402 הוא פרוטוקול תשלום HTTP 402 שהוצע על ידי Coinbase. תפקידים מרכזיים:

- **Resource Server** (claw402) — מספק APIs בתשלום
- **Client** (NOFX) — צרכן, מחזיק ארנק EVM
- **Facilitator** (Coinbase CDP) — מאמת חתימות, מבצע סגירה על-שרשרת

### חתימת תשלום (EIP-712)

סוג חתימת הלקוח: USDC `TransferWithAuthorization`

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

### מודלי תמחור

לכל נתיב מודל AI יש מחיר משלו המוגדר ב-claw402:

| מצב | תיאור | דוגמה |
|------|-------------|---------|
| Fixed price | מחיר קבוע דרך שדה `user_price` | `$0.003` לכל בקשה |
| Token-based dynamic pricing | מחיר דינמי לפי מספר הטוקנים בבקשה | `$0.001` לכל 1K טוקנים |
| Dispatch fallback | מחיר ברירת מחדל לנתיבים תואמי SDK | `$0.01` לכל בקשה |

```go
// Fixed price
price := fmt.Sprintf("$%s", route.UserPrice)

// Dynamic pricing
price = DynamicPriceFunc(func(ctx, reqCtx) (Price, error) {
    return resolveDynamicPrice(ctx, reqCtx, rule)
})
```

### לוגיקת ניסיונות חוזרים ומניעת חיוב כפול

```go
const X402MaxPaymentRetries = 5
const X402RetryBaseWait     = 3 * time.Second
```

- **שגיאות 5xx** → ניסיון חוזר עם backoff מעריכי (3s, 6s, 9s...), ללא חתימה מחדש (אותה הרשאת תשלום)
- **402 נוסף** → החתימה הקודמת פגה, חתימה מחדש וניסיון חוזר (הרשאה על-שרשרת מתבטלת אוטומטית, **ללא חיוב כפול**)
- **4xx (לא 402)** → לא ניתן לנסות שוב, כישלון מיידי
- ניסיון חוזר חיצוני מוגדר ל-1 (`WithMaxRetries(1)`) כדי למנוע ניסיונות חוזרים חיצוניים הגורמים לתשלומים כפולים

### תזמון סגירה: זרימה מול לא-זורם

| | Non-Streaming | Streaming |
|---|---|---|
| Settlement timing | After receiving full response | Before streaming begins |
| Risk | Low (content confirmed before charge) | Slightly higher (charge before seeing content) |
| Necessity | Standard mode | Must charge first, otherwise SSE is buffered |

## הגדרות פסק זמן

| מיקום | פסק זמן | מטרה |
|----------|---------|---------|
| NOFX `X402Timeout` | 5 min | פסק זמן כולל של לקוח HTTP |
| NOFX `x402StreamIdleTimeout` | 90s | ניתוק חוסר פעילות של SSE (מניעת תקיעות) |
| NOFX `CallWithRequestStream` idle | 60s | פסק זמן חוסר פעילות לזרימה שאינה x402 |
| claw402 `ResponseHeaderTimeout` | 120s | המתנה לבית הראשון מ-AI upstream |
| claw402 `streamingHTTP.Timeout` | 0 (ללא הגבלה) | זרם SSE יכול להימשך ללא הגבלה |
| claw402 `standardMW WithTimeout` | 10 min | פסק זמן כולל של ginmw לא-זורם |
| claw402 `x402PaymentTimeout` | 30s | פסק זמן אימות/סגירת תשלום |

## עמידות SSE בתקלות

### פענוח כפול של TeeReader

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

### שעון בקרת פסק זמן חוסר פעילות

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

כל שורת SSE נכנסת מאפסת את הטיימר. אם לא מגיעים נתונים במשך 90 שניות, ההקשר מבוטל וחיבור ה-TCP נסגר, ובכך נמנעת חסימה ללא הגבלה.

## קבצים קשורים

### NOFX (לקוח)
- `mcp/payment/claw402.go` — נקודת כניסה של Claw402Client
- `mcp/payment/x402.go` — זרימת תשלום x402 (DoX402Request, DoX402RequestStream, X402CallStream)
- `mcp/payment/x402_sign.go` — מימוש חתימת EIP-712
- `mcp/client.go` — ParseSSEStream, CallWithRequestStream

### claw402 (שרת)
- `internal/gateway/x402.go` — תוכנת ביניים של x402 (streamAwareX402Middleware)
- `internal/gateway/proxy/stream.go` — proxy של SSE (HandleAPIKeyStream)
- `internal/config/` — תצורת נתיבים (תמחור, מיפוי מודלים)
