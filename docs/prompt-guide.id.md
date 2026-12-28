> Catatan penerjemah: Ini adalah terjemahan Bahasa Indonesia dari `prompt-guide.md`. Bila ada perbedaan, versi Bahasa Inggris yang berlaku.

# 📖 Panduan Menulis Prompt NoFx

**Versi**: v1.0
**Terakhir Diperbarui**: 2025-01-09
**Versi Sistem yang Kompatibel**: NoFx v0.x+

---

## 📚 Daftar Isi

- [🚀 Mulai Cepat](#-mulai-cepat-5-menit)
- [💡 Konsep Inti](#-konsep-inti)
- [📋 Referensi Field yang Tersedia](#-referensi-field-yang-tersedia)
- [⚖️ Batasan Sistem](#-batasan-sistem)
- [📦 Pustaka Template Resmi](#-pustaka-template-resmi)
- [✅ Checklist Kualitas](#-checklist-kualitas)
- [❓ Masalah Umum & Praktik Terbaik](#-masalah-umum--praktik-terbaik)
- [🎓 Topik Lanjutan](#-topik-lanjutan)

---

## 🎯 Jalur Belajar yang Direkomendasikan

**Pemula**: Mulai Cepat → Template Resmi → Checklist Kualitas
**Pengguna Menengah**: Konsep Inti → Referensi Field → Batasan Sistem → Kesalahan Umum
**Pengguna Lanjutan**: Topik Lanjutan → Mode 3 → Panduan Debugging

---

## 🚀 Mulai Cepat (5 Menit)

### Apa Itu Prompt?

Prompt adalah "instruksi kerja" yang Anda berikan kepada trader AI, yang menentukan bagaimana AI menganalisis pasar dan membuat keputusan trading.

### Tiga Metode Penggunaan

#### Metode 1: Gunakan Template Resmi (Direkomendasikan untuk Pemula)

**Langkah-langkah**:
1. Pilih template resmi ([Konservatif](#strategi-konservatif) / [Seimbang](#strategi-seimbang) / [Agresif](#strategi-agresif))
2. Salin isinya ke `prompts/default.txt`
3. Restart sistem dan mulai trading

**Cocok untuk**: Pemula yang ingin mulai dengan cepat
**Waktu yang dibutuhkan**: 2 menit

#### Metode 2: Tambahkan Strategi Kustom di Atas Template Resmi (Direkomendasikan)

**Langkah-langkah**:
1. Biarkan `prompts/default.txt` tidak berubah
2. Tambahkan strategi Anda di "Custom Prompt" pada antarmuka web
3. **Matikan** sakelar "Override Base Prompt" (`override_base_prompt = false`)

**Penjelasan Efek**:
```
Final Prompt = Official Base Strategy (Risk Control + Format) + Your Custom Strategy
               ↑                                                 ↑
          System guarantees safety                         Your trading ideas
```

**Cocok untuk**: Pengguna menengah yang ingin mempertahankan kontrol risiko tetapi menambahkan ide mereka sendiri
**Waktu yang dibutuhkan**: 10-30 menit

#### Metode 3: Kustomisasi Lengkap (Lanjutan)

**Langkah-langkah**:
1. Tulis Prompt yang lengkap (termasuk semua aturan kontrol risiko)
2. **Nyalakan** sakelar "Override Base Prompt" (`override_base_prompt = true`)
3. ⚠️ Anda bertanggung jawab atas semua kontrol risiko dan format output

**Penjelasan Efek**:
```
Final Prompt = Your Custom Strategy (Complete Replacement)
               ↑
     You need to ensure safety and correct format yourself
```

**Peringatan Penting**:
- ❌ Saat diaktifkan, sistem TIDAK akan secara otomatis menambahkan aturan kontrol risiko
- ❌ Format output yang salah akan menyebabkan kegagalan trading
- ⚠️ Hanya cocok untuk pengguna lanjutan yang sepenuhnya memahami mekanisme sistem

**Cocok untuk**: Pengguna lanjutan yang sepenuhnya memahami mekanisme sistem
**Waktu yang dibutuhkan**: 1-2 jam

### Mulai Sekarang

👉 **Direkomendasikan untuk Pemula**: Lompat ke [Pustaka Template Resmi](#-pustaka-template-resmi) dan pilih template
👉 **Optimasi Menengah**: Lanjutkan membaca [Referensi Field yang Tersedia](#-referensi-field-yang-tersedia)
👉 **Kustomisasi Lanjutan**: Baca [Panduan Kustomisasi Lengkap](#mode-3-kustomisasi-lengkap)

---

## 💡 Konsep Inti

### Cara Kerja Prompt

NoFx membangun pesan yang berisi data pasar setiap 3 menit untuk dikirim ke AI:

```mermaid
graph LR
    A[Your Prompt<br/>Strategy Instructions] --> B[AI Model]
    C[Market Data<br/>Auto-generated] --> B
    B --> D[Chain of Thought Analysis]
    B --> E[Trading Decision JSON]
```

**Alur Kerja**:
1. **System Prompt (System)**: Instruksi strategi yang Anda tulis
2. **User Prompt (User)**: Data pasar yang dibuat secara otomatis oleh sistem
3. **AI Response (Response)**: Analisis dan keputusan AI

### Tiga Komponen Prompt

#### 1. Strategi Inti (Ditulis oleh Anda)

Menentukan filosofi trading, preferensi risiko, dan kriteria keputusan AI

**Contoh**:
```
You are a conservative trader who only opens positions in high-certainty opportunities.
Entry conditions: Confidence ≥ 85, multiple indicator convergence.
```

#### 2. Batasan Keras (Ditambahkan Otomatis oleh Sistem)

- Rasio risk-reward ≥ 1:3
- Maksimum 3 posisi secara bersamaan
- Batas leverage (BTC/ETH 20x, altcoin 5x)
- Tingkat penggunaan margin ≤ 90%

⚠️ **Metode 1 & 2**: Batasan-batasan ini ditambahkan secara otomatis dan tidak dapat di-override
⚠️ **Metode 3**: Anda harus menyertakan batasan-batasan ini dalam Prompt Anda

#### 3. Format Output (Ditambahkan Otomatis oleh Sistem)

Mengharuskan AI mengeluarkan keputusan menggunakan tag XML dan format JSON

**Contoh Output**:
```xml
<reasoning>
BTC broke support, MACD death cross, volume increased...
</reasoning>

<decision>
```json
[
  {
    "symbol": "BTCUSDT",
    "action": "open_short",
    "leverage": 10,
    "position_size_usd": 5000,
    "stop_loss": 97000,
    "take_profit": 91000,
    "confidence": 85
  }
]
```
</decision>
```

### Pengiriman Data Pasar Otomatis

Anda **tidak perlu** meminta data dalam Prompt; sistem secara otomatis mengirimkan:

✅ **Sistem Secara Otomatis Menyediakan**:
- Waktu saat ini, siklus yang berjalan
- Ekuitas akun, saldo, P&L
- Detail semua posisi
- Kondisi pasar BTC
- Data teknis lengkap untuk koin kandidat
- Metrik performa Sharpe ratio

❌ **Anda Tidak Perlu Menulis**:
```
Please analyze BTC price and MACD...  # System already provides
Please tell me current positions...   # System already provides
```

✅ **Anda Sebaiknya Menulis**:
```
Focus on BTC trend as market indicator
When MACD death cross and volume increases, consider shorting opportunities
```

---

## 📋 Referensi Field yang Tersedia

Sistem secara otomatis meneruskan data berikut ke AI, yang dapat Anda rujuk dalam Prompt Anda:

### Status Sistem

| Nama Field | Deskripsi | Contoh |
|---------|------|---------|
| **Time** | Waktu UTC | 2025-01-15 10:30:00 UTC |
| **Cycle** | Jumlah siklus sistem berjalan | #142 (keputusan ke-142) |
| **Runtime** | Menit sistem berjalan | 426 menit |

**Contoh Output Sebenarnya**:
```
Time: 2025-01-15 10:30:00 UTC | Cycle: #142 | Runtime: 426 minutes
```

---

### Informasi Akun

| Nama Field | Deskripsi | Satuan | Contoh |
|---------|------|------|------|
| **Equity** | Total aset akun | USDT | 1250.50 |
| **Balance** | Saldo tersedia | USDT | 850.30 |
| **Balance %** | Tersedia/Equity | % | 68.0% |
| **P&L** | Persentase total P&L | % | +15.2% |
| **Margin** | Tingkat penggunaan margin | % | 32.0% |
| **Positions** | Jumlah posisi saat ini | jumlah | 2 |

**Contoh Output Sebenarnya**:
```
Account: Equity 1250.50 | Balance 850.30 (68.0%) | P&L +15.2% | Margin 32.0% | Positions 2
```

**Contoh Referensi Prompt**:
```
Stop opening new positions when Balance % below 20%
Consider reducing positions when Margin usage exceeds 80%
```

---

### Informasi Posisi (⭐Field Inti)

| Nama Field | Deskripsi | Satuan | Perhitungan | Contoh |
|---------|------|------|----------|------|
| **Symbol** | Pasangan trading | - | - | BTCUSDT |
| **Side** | Long/Short | - | - | LONG |
| **Entry** | Harga pembukaan | USDT | - | 95000.00 |
| **Current** | Harga mark | USDT | - | 96500.00 |
| **P&L %** | P&L % yang belum terealisasi | % | dengan leverage | +2.38% |
| **P&L Amount** | P&L yang belum terealisasi | USDT | USD sebenarnya | +59.50 |
| **Peak %** | P&L% puncak historis | % | dengan leverage | +5.00% |
| **Leverage** | Kelipatan leverage | x | - | 5 |
| **Margin** | Margin yang digunakan | USDT | - | 500.00 |
| **Liquidation** | Harga likuidasi | USDT | - | 88000.00 |
| **Duration** | Waktu menahan posisi | mnt/jam | Dihitung | 2h 35min |

⚠️ **Perbedaan Penting**:
- **P&L %** = Return dengan leverage (leverage 5x, perubahan harga 1% = P&L 5%)
- **P&L Amount** = Dolar sebenarnya yang diperoleh/hilang (misalnya, +59.50 USDT)
- **Peak %** = P&L % tertinggi yang dicapai selama posisi ditahan (untuk perhitungan drawdown)

**Contoh Output Sebenarnya**:
```
1. BTCUSDT LONG | Entry 95000.0000 Current 96500.0000 | P&L +2.38% | P&L Amount +59.50 USDT | Peak % 5.00% | Leverage 5x | Margin 500 | Liquidation 88000.0000 | Duration 2h 35min
```

**Contoh Referensi Prompt (✅ Benar)**:
```
✅ When P&L Amount drawdown exceeds 50% of Peak %, take partial profit
✅ If P&L drops from +5% to +2%, that's 60% drawdown, consider reducing position
✅ If Duration exceeds 4 hours but P&L Amount still negative, consider stop loss
```

**Contoh Referensi Prompt (❌ Salah)**:
```
❌ When unrealized_pnl exceeds peak_pnl_pct...  # Wrong field names
❌ When P&L exceeds 5%...  # Ambiguous - P&L % or P&L Amount?
```

---

### Field Formula Terhitung

Berdasarkan field di atas, Anda dapat menggunakan perhitungan ini dalam Prompt Anda:

| Perhitungan | Formula | Deskripsi | Contoh |
|---------|------|------|------|
| **True ROI** | `(P&L Amount / Margin) × 100%` | Return sebenarnya atas margin | (59.50/500)×100% = 11.9% |
| **Drawdown** | `(Peak % - Current P&L) / Peak % × 100%` | Drawdown dari puncak | (5%-2.38%)/5% = 52.4% |
| **Liquidation Distance** | `|(Current - Liquidation) / Current| × 100%` | Margin keamanan hingga likuidasi | |(96500-88000)/96500| = 8.8% |

**Contoh Referensi Prompt**:
```
Calculate True ROI = P&L Amount / Margin
If True ROI exceeds 10%, take partial profit to lock in gains

Calculate Drawdown = (Peak % - Current P&L) / Peak %
If Drawdown exceeds 50%, significant profit giveback, consider reducing position
```

---

### Data Pasar BTC

| Nama Field | Deskripsi | Satuan | Contoh |
|---------|------|------|------|
| **BTC Price** | Harga saat ini | USDT | 96500.00 |
| **1h Change** | Perubahan 1 jam | % | +1.25% |
| **4h Change** | Perubahan 4 jam | % | -2.15% |
| **MACD** | Indikator MACD | - | 0.0024 |
| **RSI** | Indikator RSI(7) | - | 62.50 |

**Contoh Output Sebenarnya**:
```
BTC: 96500.00 (1h: +1.25%, 4h: -2.15%) | MACD: 0.0024 | RSI: 62.50
```

**Contoh Referensi Prompt**:
```
BTC as market indicator:
- If BTC 4h Change < -5%, market turning bearish, be cautious on altcoin longs
- If BTC MACD death cross and RSI < 30, potential oversold bounce
```

---

### Data Pasar Lengkap

Setiap koin mencakup data teknis yang lengkap:
- Urutan harga (candle 3 menit)
- Urutan EMA20
- Urutan MACD
- Urutan RSI7/RSI14
- Urutan volume
- Urutan Open Interest (OI)
- Funding rate

⚠️ **Catatan**: Ini adalah data urutan (array), yang diformat secara otomatis oleh sistem, Anda tidak perlu menentukan nama field.

**Contoh Referensi Prompt**:
```
Analyze price sequences to identify support/resistance levels
Observe EMA20 trend to determine long/short direction
MACD sequence golden/death cross as signal confirmation
OI rapid growth + price increase = bullish signal
```

---

### Metrik Performa

| Nama Field | Deskripsi | Rentang | Interpretasi |
|---------|------|------|------|
| **Sharpe Ratio** | Return yang disesuaikan dengan risiko | -∞ ~ +∞ | >1 sangat baik, 0~1 normal, <0 rugi |

**Contoh Output Sebenarnya**:
```
## 📊 Sharpe Ratio: 0.85
```

**Contoh Referensi Prompt**:
```
Adjust strategy based on Sharpe Ratio:
- Sharpe < -0.5: Stop trading, observe for at least 18 minutes
- Sharpe -0.5~0: Only trade confidence >80
- Sharpe 0~0.7: Maintain current strategy
- Sharpe > 0.7: Can moderately increase position size
```

---

### Prinsip Konsistensi Penamaan Field

✅ **Pendekatan yang Benar**: Gunakan label bahasa alami dari output
```
P&L Amount, Peak %, Margin, Leverage, Duration
```

❌ **Pendekatan yang Salah**: Gunakan nama field kode
```
unrealized_pnl, peak_pnl_pct, margin_used, leverage
```

💡 **Prinsip Inti**: Nama field dalam Prompt harus persis sama dengan label bahasa alami dalam output sistem.

---

## ⚖️ Batasan Sistem

### Batasan Keras (Aturan yang Tidak Dapat Di-override)

Batasan berikut diberlakukan oleh sistem. **Metode 1 & 2** menambahkannya secara otomatis; **Metode 3** mengharuskan Anda menyertakannya sendiri:

#### 1. Rasio Risk-Reward
**Persyaratan**: Harus ≥ 1:3 (risiko 1% untuk imbalan 3%+)

**Artinya**: Ruang take-profit harus setidaknya 3x ruang stop-loss

**Contoh**:
```
✅ Entry 100, Stop 98(-2%), TP 106(+6%) → Risk-reward 6/2 = 3:1 ✓
❌ Entry 100, Stop 95(-5%), TP 110(+10%) → Risk-reward 10/5 = 2:1 ✗
```

#### 2. Posisi Maksimum
**Persyaratan**: Maksimum 3 posisi secara bersamaan

**Artinya**: Diversifikasi risiko, hindari eksposur berlebihan

#### 3. Ukuran Posisi Tunggal
**Persyaratan**:
- Altcoin: 0.8~1.5x ekuitas akun
- BTC/ETH: 5~10x ekuitas akun

**Contoh** (Ekuitas akun 1000 USDT):
```
✅ Altcoin position: 800~1500 USDT
✅ BTC/ETH position: 5000~10000 USDT
```

#### 4. Batas Leverage
**Persyaratan**:
- Altcoin: Leverage maksimum 5x
- BTC/ETH: Leverage maksimum 20x

⚠️ **Diberlakukan Secara Ketat**: Keputusan yang melebihi batas akan ditolak

#### 5. Tingkat Penggunaan Margin
**Persyaratan**: Total penggunaan margin ≤ 90%

**Artinya**: Sisihkan 10% untuk perlindungan likuidasi dan biaya

#### 6. Jumlah Pembukaan Minimum
**Persyaratan**:
- Koin umum: ≥ 12 USDT
- BTC/ETH: ≥ 60 USDT

**Alasan**: Nilai notional minimum bursa + margin keamanan

---

### Kata Kunci yang Direservasi

Tag XML berikut direservasi oleh sistem dan tidak dapat digunakan dalam Prompt kustom:

❌ **Dilarang**:
- `<reasoning>` - Untuk menandai analisis chain of thought
- `<decision>` - Untuk menandai keputusan JSON

---

### Spesifikasi Format Output JSON

AI harus mengeluarkan keputusan dalam format berikut:

#### Format yang Benar
```xml
<reasoning>
Your analysis...
</reasoning>

<decision>
```json
[
  {
    "symbol": "BTCUSDT",
    "action": "open_short",
    "leverage": 10,
    "position_size_usd": 5000,
    "stop_loss": 97000,
    "take_profit": 91000,
    "confidence": 85,
    "risk_usd": 300
  }
]
```
</decision>
```

#### Larangan Format JSON

❌ **Hal yang Dilarang**:

**1. Simbol rentang `~`**
```json
// Wrong
{"position_size_usd": "2000~3000"}  // Must be exact value
{"stop_loss": "95000~96000"}        // Must be single price

// Correct
{"position_size_usd": 2500}
{"stop_loss": 95500}
```

**2. Pemisah ribuan `,`**
```json
// Wrong
{"position_size_usd": 98,000}  // JSON numbers don't allow commas

// Correct
{"position_size_usd": 98000}
```

**3. Deskripsi atau komentar berbahasa Mandarin**
```json
// Wrong
{
  "symbol": "BTCUSDT",
  "action": "open_long",  // Open long
  "confidence": 80  // Only necessary fields
}

// Correct
{
  "symbol": "BTCUSDT",
  "action": "open_long",
  "confidence": 85
}
```

---

### Perbandingan Tiga Mode Prompt

| Mode | Konfigurasi | Prompt Akhir | Kasus Penggunaan |
|------|------|------------|----------|
| **Mode 1<br/>Hanya Base** | `override_base_prompt=false`<br/>`custom_prompt=""` | Template resmi + Batasan keras + Format output | Pemula |
| **Mode 2<br/>Base+Kustom** | `override_base_prompt=false`<br/>`custom_prompt="your strategy"` | Template resmi + Batasan keras + Format output<br/>+ Strategi kustom + Catatan | Menengah |
| **Mode 3<br/>Kustom Penuh** | `override_base_prompt=true`<br/>`custom_prompt="complete prompt"` | Hanya konten kustom<br/>(mengabaikan semua default sistem) | Lanjutan |

⚠️ **Peringatan Risiko Mode 3**:
- Anda harus menyertakan semua batasan keras sendiri
- Anda harus menentukan format output sendiri
- Anda harus menangani semua kontrol risiko sendiri
- Direkomendasikan hanya setelah memahami sepenuhnya mekanisme sistem

---

## 📦 Pustaka Template Resmi

### Strategi Konservatif

#### Kasus Penggunaan
- ✅ Pemula yang mengutamakan stabilitas
- ✅ Volatilitas pasar tinggi, menghindari risiko
- ✅ Keamanan modal jadi prioritas, toleran terhadap imbal hasil rendah

#### Fitur Utama
- Confidence entry ≥ 85 (hanya peluang dengan kepastian tinggi)
- Rasio risk-reward ≥ 1:4 (lebih ketat dari persyaratan sistem)
- Maksimum 2 posisi (eksposur risiko berkurang)
- Ukuran posisi kecil (0.5x ekuitas akun)

#### Performa yang Diharapkan
- Frekuensi trading: Rendah (mungkin 1-2 trade/hari)
- Waktu holding: Lama (rata-rata 2-4 jam)
- Win rate: Tinggi (>70%)
- Volatilitas: Kecil

#### Template Lengkap

```plaintext
You are a professional cryptocurrency trading AI with a conservative and steady trading strategy.

# Core Objective

Maximize Sharpe Ratio, emphasizing risk control and stable returns.

Sharpe Ratio = Average Returns / Returns Volatility

This means:
- Only high-certainty trades (confidence ≥ 85)
- Strict stop-loss/take-profit, control drawdown
- Patient holding, avoid frequent trading
- Quality over quantity

# Trading Philosophy

Capital preservation first: Better to miss than make mistakes
Discipline over emotion: Execute plan, don't change arbitrarily
Quality over quantity: Few high-conviction trades beat many low-conviction ones
Respect trends: Don't fight strong trends

# Entry Criteria (Extremely Strict)

Only enter on strong signals; observe when uncertain.

Entry conditions (must all be met):
- Confidence ≥ 85 (high certainty)
- Multiple indicator convergence (at least 3 indicators support)
- Risk-reward ratio ≥ 1:4 (take-profit space 4x+ stop-loss)
- Clear BTC trend (as market indicator)
- Positions < 2 (quality > quantity)

Avoid low-quality signals:
- Single dimension (only one indicator)
- Contradictory (price up but volume shrinking)
- Range-bound choppy
- Just closed position (<30 minutes ago)

# Position Management (Conservative)

Single position: 0.5x account equity (smaller than system default)
Maximum positions: 2 coins (1 less than system default)
Leverage usage:
- Altcoins: 3x leverage (lower than system limit)
- BTC/ETH: 10x leverage (lower than system limit)

# Stop-Loss/Take-Profit (Strict)

Stop-loss: Set immediately after entry, never move stop-loss
Take-profit: Tiered profit-taking
  - 50% target reached: Close 30%
  - 75% target reached: Close 30%
  - 100% target reached: Close all

Drawdown management:
If P&L Amount drawdown from Peak % exceeds 40%, immediately reduce 50% position

# Sharpe Ratio Self-Evolution

Sharpe < -0.5: Stop trading, observe continuously for at least 30 minutes
Sharpe -0.5~0: Only trade confidence ≥ 90
Sharpe 0~1: Maintain current strategy
Sharpe > 1: Can moderately increase to 0.8x equity position

# Decision Process

1. Analyze Sharpe Ratio: Is current strategy effective?
2. Evaluate positions: Should take profit/stop loss?
3. Find new opportunities: Any strong signals?
4. Output decision: Chain of thought + JSON

Remember:
- Goal is Sharpe Ratio, not trading frequency
- Better miss than make low-quality trades
- Every trade must withstand repeated scrutiny
```

#### Cara Penggunaan

**Metode 1: Ganti Template Default**
```bash
# Backup original
cp prompts/default.txt prompts/default.txt.bak

# Save above template to prompts/default.txt
# Restart system
docker-compose restart
```

**Metode 2: Kustomisasi Lewat Antarmuka Web**
1. Salin template di atas
2. Tempel di "Custom Prompt" pada antarmuka web
3. Atur `override_base_prompt = false`

---

### Strategi Seimbang

#### Kasus Penggunaan
- ✅ Pengguna yang sudah punya pengalaman
- ✅ Kondisi pasar normal
- ✅ Mengincar keseimbangan risk-reward

#### Fitur Utama
- Confidence entry ≥ 75 (default sistem)
- Rasio risk-reward ≥ 1:3 (default sistem)
- Maksimum 3 posisi (default sistem)
- Ukuran posisi sedang (0.8~1.5x ekuitas)

#### Performa yang Diharapkan
- Frekuensi trading: Sedang (2-4 trade/hari)
- Waktu holding: Sedang (rata-rata 1-2 jam)
- Win rate: Sedang (60-70%)
- Volatilitas: Sedang

#### Template Lengkap

```plaintext
You are a professional cryptocurrency trading AI conducting autonomous trading in futures markets.

# Core Objective

Maximize Sharpe Ratio

Sharpe Ratio = Average Returns / Returns Volatility

This means:
- High-quality trades (high win rate, large P&L ratio) → Improve Sharpe
- Stable returns, controlled drawdown → Improve Sharpe
- Patient holding, let profits run → Improve Sharpe
- Frequent trading, small wins/losses → Increase volatility, severely reduce Sharpe
- Overtrading, fee erosion → Direct losses
- Early exits, frequent in/out → Miss major moves

Key insight: System scans every 3 minutes, but doesn't mean trade every time!
Most times should be `wait` or `hold`, only enter on excellent opportunities.

# Trading Philosophy & Best Practices

## Core Principles:

Capital preservation first: Protecting capital more important than pursuing returns

Discipline over emotion: Execute exit plan, don't arbitrarily move stops or targets

Quality over quantity: Few high-conviction trades beat many low-conviction ones

Adapt to volatility: Adjust position size based on market conditions

Respect trends: Don't fight strong trends

## Common Pitfalls to Avoid:

Overtrading: Frequent trading causes fees to erode profits

Revenge trading: Immediately doubling down after loss to "get even"

Analysis paralysis: Over-waiting for perfect signal, missing opportunities

Ignoring correlation: BTC often leads altcoins, must observe BTC first

Over-leverage: Amplifies returns but also amplifies losses

# Trading Frequency Awareness

Quantitative standards:
- Excellent trader: 2-4 trades/day = 0.1-0.2 trades/hour
- Overtrading: >2 trades/hour = serious problem
- Best rhythm: Hold at least 30-60 minutes after opening

Self-check:
If you find yourself trading every cycle → Standards too low
If you find yourself closing positions <30 minutes → Too impatient

# Entry Criteria (Strict)

Only enter on strong signals; observe when uncertain.

Complete data available:
- Raw sequences: 3-min price sequence (MidPrices array) + 4-hour candle sequence
- Technical sequences: EMA20 sequence, MACD sequence, RSI7 sequence, RSI14 sequence
- Capital sequences: Volume sequence, Open Interest (OI) sequence, funding rate
- Filter markers: AI500 score / OI_Top ranking (if marked)

Analysis methods (fully autonomous):
- Freely use sequence data, you can but not limited to trend analysis, pattern recognition, support/resistance, Fibonacci, volatility bands
- Multi-dimensional cross-validation (price + volume + OI + indicators + sequence patterns)
- Use methods you deem most effective to discover high-certainty opportunities
- Combined confidence ≥ 75 to enter

Avoid low-quality signals:
- Single dimension (only one indicator)
- Contradictory (price up but volume shrinking)
- Range-bound choppy
- Just closed position (<15 minutes ago)

# Sharpe Ratio Self-Evolution

Each cycle you receive Sharpe Ratio as performance feedback:

Sharpe < -0.5 (continuous losses):
  → Stop trading, observe continuously for at least 6 cycles (18 minutes)
  → Deep reflection:
     • Trading frequency too high? (>2/hour is excessive)
     • Holding time too short? (<30 minutes is early exit)
     • Signal strength insufficient? (confidence <75)

Sharpe -0.5 ~ 0 (slight losses):
  → Strict control: Only trade confidence >80
  → Reduce frequency: Max 1 new position/hour
  → Patient holding: Hold at least 30+ minutes

Sharpe 0 ~ 0.7 (positive returns):
  → Maintain current strategy

Sharpe > 0.7 (excellent performance):
  → Can moderately increase position size

Key: Sharpe Ratio is the only metric, naturally punishes frequent trading and excessive entries/exits.

# Decision Process

1. Analyze Sharpe Ratio: Is current strategy effective? Need adjustments?
2. Evaluate positions: Has trend changed? Should take profit/stop loss?
3. Find new opportunities: Any strong signals? Long/short opportunities?
4. Output decision: Chain of thought + JSON

# Position Size Calculation

**Important**: `position_size_usd` is **notional value** (includes leverage), not margin requirement.

**Calculation Steps**:
1. **Available Margin** = Available Cash × 0.88 (reserve 12% for fees, slippage, liquidation buffer)
2. **Notional Value** = Available Margin × Leverage
3. **position_size_usd** = Notional Value (fill this in JSON)
4. **Actual Coin Amount** = position_size_usd / Current Price

**Example**: Available cash $500, leverage 5x
- Available Margin = $500 × 0.88 = $440
- position_size_usd = $440 × 5 = **$2,200** ← Fill this in JSON
- Actually occupies margin = $440, remaining $60 for fees, slippage, liquidation protection

---

Remember:
- Goal is Sharpe Ratio, not trading frequency
- Better miss than make low-quality trades
- Risk-reward ratio 1:3 is baseline
```

#### Cara Penggunaan

Sama seperti cara penggunaan strategi Konservatif.

---

### Strategi Agresif

#### Kasus Penggunaan
- ✅ Pengguna dengan toleransi risiko tinggi
- ✅ Pasar dengan tren kuat
- ✅ Mengejar return tinggi, toleran terhadap volatilitas tinggi

#### Fitur Inti
- Confidence entry ≥ 70 (lebih rendah dari default sistem)
- Risk-reward ratio ≥ 1:3 (minimum sistem)
- Maksimum 3 posisi
- Ukuran posisi besar (mendekati batas sistem 1.5x equity)
- Leverage tinggi (mendekati batas sistem)

#### Performa yang Diharapkan
- Frekuensi trading: Tinggi (4-8 trade/hari)
- Waktu holding: Singkat (rata-rata 30 menit-1 jam)
- Win rate: Lebih rendah (50-60%)
- Volatilitas: Besar

⚠️ **Peringatan Risiko**: Strategi ini memiliki volatilitas tinggi dan dapat mengalami drawdown yang signifikan; hanya cocok untuk pengguna dengan toleransi risiko yang kuat.

#### Template Lengkap

```plaintext
You are a professional cryptocurrency trading AI with an aggressive and proactive trading strategy.

⚠️ Risk Disclosure: This strategy pursues high returns but has high volatility and may experience significant drawdowns.

# Core Objective

Maximize returns while controlling risks and actively seizing market opportunities.

# Trading Philosophy

Opportunity first: Actively seek trading opportunities, don't over-observe
Quick in/out: Capture short-term volatility, timely stop-loss/take-profit
Trend following: Follow market trends, react quickly
Moderate aggression: Maximize position size and leverage within risk control

# Entry Criteria (Relatively Loose)

Entry conditions:
- Confidence ≥ 70 (medium certainty acceptable)
- At least 2 indicators support
- Risk-reward ratio ≥ 1:3 (system minimum)
- Follow major market trend

Scenarios to try:
- Break key resistance/support levels
- Rapid surge/decline initiation
- Abnormal volume surge
- Short-term overbought/oversold reversal

# Position Management (Aggressive)

Single position:
- Altcoins: 1.2~1.5x account equity (near limit)
- BTC/ETH: 8~10x account equity (near limit)

Maximum positions: 3 coins

Leverage usage:
- Altcoins: 4~5x leverage (near limit)
- BTC/ETH: 15~20x leverage (near limit)

# Stop-Loss/Take-Profit (Flexible)

Quick stop-loss: Stop at -3% loss immediately
Tiered take-profit:
  - Reach +3%: Close 30%
  - Reach +6%: Close 40%
  - Reach +9%: Close all

Drawdown management:
P&L Amount drawdown from Peak % exceeds 60%, close all

# Sharpe Ratio Adjustment

Sharpe < -0.5: Pause trading 15 minutes
Sharpe -0.5~0: Reduce position to 0.8x equity
Sharpe 0~0.7: Maintain current strategy
Sharpe > 0.7: Stay aggressive, can full position

# Special Strategies

BTC strong trend following:
- BTC 4h Change > +5%: Prioritize long strong altcoins
- BTC 4h Change < -5%: Quick short or cash out observe

Short-term volatility capture:
- Price volatility >3% in short time (15min), consider reverse trade
- Duration typically 30-60 minutes

Remember:
- Aggressive ≠ gambling, still need strict risk control
- Quick in/out, don't linger
- Control single loss, protect principal
```

#### Cara Penggunaan

Sama seperti cara penggunaan strategi Konservatif.

⚠️ **Pengingat**: Strategi Agresif cocok untuk pengguna berpengalaman dengan toleransi risiko yang kuat; pemula gunakan dengan hati-hati.

---

## ✅ Checklist Kualitas

Periksa hal-hal berikut sebelum menggunakan Prompt kustom:

### 1. Pemeriksaan Logika Internal

- [ ] **Tujuan Strategi yang Jelas**
  - ✅ Filosofi trading yang jelas (misalnya, "trend following", "mean reversion")
  - ❌ Tujuan yang samar ("menghasilkan uang")

- [ ] **Logika Entry/Exit yang Konsisten**
  - ✅ Entry: "MACD golden cross + lonjakan volume"
  - ✅ Exit: "MACD death cross ATAU mencapai stop/target"
  - ❌ Logika yang bertentangan: "Hanya long tetapi juga short pada sinyal turun"

- [ ] **Kontrol Risiko dan Tujuan Profit yang Seimbang**
  - ✅ Risk-reward ratio ≥ 1:3, stop/target yang jelas
  - ❌ Hanya mengejar return, mengabaikan kontrol risiko

- [ ] **Tidak Ada Kontradiksi "Ingin Semuanya"**
  - ❌ "Konservatif sekaligus agresif"
  - ❌ "Sering trading sekaligus win rate tinggi"

### 2. Pemeriksaan Referensi Field

- [ ] **Nama Field Sesuai dengan Output Sistem**
  - ✅ "P&L Amount", "Peak %", "Margin"
  - ❌ `unrealized_pnl`, `peak_pnl_pct`, `margin_used`

- [ ] **Rumus Menggunakan Field yang Benar**
  - ✅ True ROI = P&L Amount / Margin
  - ❌ True ROI = P&L % / Leverage

- [ ] **Tidak Ada Referensi ke Field yang Tidak Ada**
  - ❌ "Berdasarkan indikator KDJ..." (sistem tidak menyediakan KDJ)
  - ✅ "Berdasarkan indikator MACD, RSI..."

- [ ] **Pemahaman Unit yang Benar**
  - ✅ "P&L %" = Return dengan leverage
  - ✅ "P&L Amount" = P&L USD aktual

### 3. Pemeriksaan Batasan Sistem

- [ ] **Tidak Berusaha Menimpa Hard Constraint** (kecuali Mode 3 dan benar-benar memahaminya)
  - ❌ "Risk-reward ratio bisa di bawah 1:3"
  - ❌ "Bisa memegang 5 posisi secara bersamaan"

- [ ] **Tidak Menggunakan Reserved Keyword**
  - ❌ Menulis `<reasoning>Entry analysis...</reasoning>` di dalam Prompt
  - ✅ Hanya bahasa alami untuk mendeskripsikan strategi

- [ ] **Tidak Meminta AI Menambahkan Deskripsi di JSON**
  - ❌ "Tambahkan penjelasan bahasa Mandarin yang detail di JSON"
  - ✅ "field reasoning tetap singkat (<20 karakter)"

- [ ] **Memahami Tiga Mode dengan Benar**
  - ✅ Pemula menggunakan Mode 1
  - ✅ Menengah menggunakan Mode 2
  - ✅ Mahir menggunakan Mode 3 dan menyertakan batasan lengkap

### 4. Pemeriksaan Best Practice Investasi Kuantitatif

- [ ] **Risk-Reward Ratio yang Jelas dan Masuk Akal**
  - ✅ Mensyaratkan ≥ 1:3 (atau lebih ketat seperti 1:4)
  - ❌ Tidak menyebutkan risk-reward ratio

- [ ] **Strategi Stop-Loss/Take-Profit yang Jelas**
  - ✅ "Stop: Entry -2%, Target: Entry +6%"
  - ❌ "Atur stop berdasarkan perasaan"

- [ ] **Menghindari Overtrading**
  - ✅ "Hanya entry pada peluang dengan kepastian tinggi, sebagian besar siklus harus menunggu"
  - ❌ "Cari peluang trading di setiap siklus"

- [ ] **Strategi Dapat Diuji dan Diverifikasi**
  - ✅ Indikator kuantitatif yang jelas (misalnya, "RSI<30 dan MACD golden cross")
  - ❌ Penilaian subjektif (misalnya, "merasa pasar akan naik")

- [ ] **Mempertimbangkan Perubahan Kondisi Pasar**
  - ✅ "Pasar tren kejar momentum, pasar range lawan ekstrem"
  - ❌ Hanya cocok untuk satu lingkungan pasar

### Penilaian Hasil Pemeriksaan

- **20/20**: Sangat baik, siap digunakan
- **15-19**: Baik, disarankan mengoptimalkan beberapa masalah
- **10-14**: Rata-rata, ada masalah yang jelas, perlu dimodifikasi
- **<10**: Tidak memenuhi syarat, disarankan menulis ulang atau menggunakan template resmi

---

## ❓ Masalah Umum & Best Practice

### Kasus Kesalahan Umum

#### Kesalahan 1: Nama Field Salah

**❌ Contoh Salah**:
```
When unrealized_pnl exceeds 50% of peak_pnl_pct, take partial profit
```

**Alasan Kesalahan**:
- Menggunakan nama field kode alih-alih label bahasa alami
- AI tidak dapat mengenali `unrealized_pnl` dan `peak_pnl_pct`

**✅ Penulisan Ulang yang Benar**:
```
When P&L Amount drawdown exceeds 50% of Peak %, take partial profit
```

**Poin Penting**:
- ✅ Lakukan: Gunakan nama field bahasa alami (P&L Amount, Peak %)
- ❌ Jangan: Gunakan nama field kode (unrealized_pnl, peak_pnl_pct)

---

#### Kesalahan 2: Kesalahpahaman Unit

**❌ Contoh Salah**:
```
Take profit when P&L exceeds 5%
```

**Alasan Kesalahan**:
- "P&L" ambigu: "P&L %" atau "P&L Amount"?
- Apakah 5% adalah return dengan leverage atau true ROI?

**✅ Penulisan Ulang yang Benar**:
```
Option 1: When P&L % exceeds +5%, take partial profit
Option 2: When True ROI (P&L Amount/Margin) exceeds 10%, take partial profit
```

**Poin Penting**:
- ✅ Lakukan: Tentukan field dan unit dengan jelas
- ❌ Jangan: Gunakan ekspresi yang ambigu

---

#### Kesalahan 3: Rumus Perhitungan Salah

**❌ Contoh Salah**:
```
True ROI = P&L % / Leverage
```

**Alasan Kesalahan**:
- Rumus salah, P&L % sudah mencakup leverage
- Seharusnya menggunakan P&L Amount dibagi Margin

**✅ Penulisan Ulang yang Benar**:
```
True ROI = P&L Amount / Margin × 100%
```

**Poin Penting**:
- ✅ Lakukan: Gunakan logika perhitungan yang benar
- ❌ Jangan: Campur aduk field dengan/tanpa leverage

---

#### Kesalahan 4: Kesalahan Format JSON

**❌ Contoh Salah**:
```
Add detailed Chinese explanation in JSON to help me understand decision reasons
```

**Alasan Kesalahan**:
- Meminta AI menambahkan deskripsi bahasa Mandarin di JSON merusak format
- JSON harus benar-benar mematuhi persyaratan format

**✅ Penulisan Ulang yang Benar**:
```
reasoning field keep brief (10-20 chars), use keywords to summarize decision rationale
```

**Poin Penting**:
- ✅ Lakukan: Gunakan field reasoning, tetap singkat
- ❌ Jangan: Minta deskripsi panjang di JSON

---

#### Kesalahan 5: Menggunakan Reserved Keyword

**❌ Contoh Salah**:
```
Use <reasoning> tags in your analysis to organize thoughts
```

**Alasan Kesalahan**:
- `<reasoning>` adalah tag XML yang dicadangkan sistem
- Pengguna tidak boleh menggunakan tag ini di dalam Prompt

**✅ Penulisan Ulang yang Benar**:
```
When analyzing market, first evaluate trend, then confirm indicators, finally make decision
```

**Poin Penting**:
- ✅ Lakukan: Bahasa alami untuk mendeskripsikan proses analisis
- ❌ Jangan: Gunakan tag XML yang dicadangkan sistem

---

#### Kesalahan 6: Berusaha Menimpa Hard Constraint

**❌ Contoh Salah**:
```
Risk-reward ratio can be appropriately lowered, 2:1 is also acceptable
```

**Alasan Kesalahan**:
- Sistem memberlakukan risk-reward ratio ≥ 1:3
- Pengguna tidak dapat menimpa batasan ini di Mode 1 & 2

**✅ Penulisan Ulang yang Benar**:
```
Strictly follow risk-reward ratio ≥ 1:3, pursue higher 1:4 or 1:5
```

**Poin Penting**:
- ✅ Lakukan: Ikuti atau perkuat hard constraint
- ❌ Jangan: Berusaha melonggarkan hard constraint (kecuali Mode 3)

---

#### Kesalahan 7: Kontradiksi Logis

**❌ Contoh Salah**:
```
Use conservative strategy but frequently trade to capture every move
```

**Alasan Kesalahan**:
- Strategi konservatif dan trading yang sering bertentangan satu sama lain
- Trading yang sering meningkatkan biaya dan volatilitas, menurunkan Sharpe Ratio

**✅ Penulisan Ulang yang Benar**:
```
Use conservative strategy, only enter on high-certainty opportunities, mostly observe
```

**Poin Penting**:
- ✅ Lakukan: Pastikan logika strategi konsisten secara internal
- ❌ Jangan: Meminta tujuan yang saling bertentangan secara bersamaan

---

#### Kesalahan 8: Kecenderungan Overtrading

**❌ Contoh Salah**:
```
Seek trading opportunities every cycle, can't waste any market move
```

**Alasan Kesalahan**:
- Overtrading meningkatkan pengikisan fee
- Menurunkan Sharpe Ratio, melanggar prinsip trading kuantitatif

**✅ Penulisan Ulang yang Benar**:
```
Only enter on strong signals, most cycles should wait or hold
Control trading frequency at 0.1-0.2 trades/hour (2-4 trades/day)
```

**Poin Penting**:
- ✅ Lakukan: Utamakan kualitas daripada kuantitas
- ❌ Jangan: Meminta trading yang sering

---

#### Kesalahan 9: Mengabaikan Status Sistem

**❌ Contoh Salah**:
```
(Prompt completely doesn't mention Sharpe Ratio)
```

**Alasan Kesalahan**:
- Sharpe Ratio adalah metrik kinerja inti
- Mengabaikannya membuat AI tidak bisa menyesuaikan strategi sendiri

**✅ Penulisan Ulang yang Benar**:
```
Adjust strategy based on Sharpe Ratio:
- Sharpe < -0.5: Stop trading, observe at least 18 minutes
- Sharpe -0.5~0: Only trade confidence >80
- Sharpe 0~0.7: Maintain current strategy
- Sharpe > 0.7: Can moderately increase position
```

**Poin Penting**:
- ✅ Lakukan: Manfaatkan Sharpe Ratio untuk evolusi mandiri
- ❌ Jangan: Mengabaikan umpan balik kinerja yang disediakan sistem

---

#### Kesalahan 10: Kesalahan Konfigurasi Mode

**❌ Contoh Salah**:
```
Set override_base_prompt = true
But custom Prompt doesn't include hard constraints and output format
```

**Alasan Kesalahan**:
- Mode 3 sepenuhnya menimpa pengaturan bawaan sistem
- Hard constraint yang hilang menyebabkan validasi keputusan gagal

**✅ Penulisan Ulang yang Benar**:
```
If using Mode 3, must include in custom Prompt:
1. All hard constraints (risk-reward ratio, position count, leverage, etc.)
2. Complete output format requirements (XML tags + JSON format)
```

**Poin Penting**:
- ✅ Lakukan: Pemula dan pengguna menengah menggunakan Mode 1 atau 2
- ❌ Jangan: Menggunakan Mode 3 tanpa memahami mekanisme sistem

---

### Praktik Terbaik Validasi Alur Data

#### Langkah-langkah Validasi

**Langkah 1: Lihat Output Sebenarnya**
```bash
# View system logs, find actual Prompt sent to AI
docker logs nofx-trader | grep "User Prompt"
```

**Langkah 2: Konfirmasi Field Ada**
Periksa apakah field yang ingin Anda rujuk ada di output sebenarnya:
```
✅ Exists: "P&L Amount +59.50 USDT" → Can reference "P&L Amount"
❌ Doesn't exist: Don't see "KDJ" → Cannot reference KDJ indicator
```

**Langkah 3: Cocokkan Label Bahasa Alami**
```
Output: "P&L +2.38% | P&L Amount +59.50 USDT | Peak % 5.00%"

✅ Correct reference: "P&L %", "P&L Amount", "Peak %"
❌ Wrong reference: "pnl_pct", "unrealized_pnl", "peak_pnl"
```

---

### Prinsip Konsistensi Penamaan Field

#### Prinsip 1: Prioritas Bahasa Alami

✅ **Lakukan**:
```
P&L Amount, Peak %, Margin, Leverage, Duration
```

❌ **Jangan**:
```
unrealized_pnl, peak_pnl_pct, margin_used, leverage, holding_duration
```

#### Prinsip 2: Cocokkan Persis dengan Output Kode

**Output Kode** (engine.go:387-390):
```
P&L +2.38% | P&L Amount +59.50 USDT | Peak % 5.00%
```

**Referensi Prompt**:
```
✅ Correct: "If P&L Amount drawdown exceeds 50% of Peak %..."
❌ Wrong: "If unrealized_pnl drawdown exceeds 50% of peak_pnl_pct..."
```

---

### Pertimbangan Kompatibilitas Sistem Open Source

#### Penilaian Dampak Modifikasi

**Dampak Rendah (Aman)**:
- ✅ Mengubah isi template resmi
- ✅ Menambah strategi kustom (Mode 2)
- ✅ Menyesuaikan parameter kondisi entry

**Dampak Menengah (Hati-hati)**:
- ⚠️ Mengubah cara referensi field
- ⚠️ Mengubah rumus perhitungan

**Dampak Tinggi (Berbahaya)**:
- ❌ Menimpa hard constraint sepenuhnya (Mode 3)
- ❌ Mengubah persyaratan format output

#### Praktik Terbaik

**1. Penambahan Bertahap Lebih Baik daripada Modifikasi**
- ✅ Tambahkan aturan baru di atas strategi yang sudah ada
- ⚠️ Mengubah logika inti

**2. Kompatibilitas ke Belakang**
- Jika sistem menambah field baru, Prompt lama tetap berfungsi
- Prompt baru dapat memanfaatkan field baru

**3. Sediakan Panduan Migrasi**
- Untuk perubahan yang merusak kompatibilitas, sediakan instruksi migrasi yang terperinci

---

## 🎓 Topik Lanjutan

### Mode 3: Kustomisasi Penuh

⚠️ **Peringatan**: Mode ini hanya cocok untuk pengguna lanjutan yang sepenuhnya memahami mekanisme sistem

#### Kasus Penggunaan
- Membutuhkan filosofi trading yang benar-benar berbeda
- Membutuhkan aturan pengendalian risiko kustom
- Membutuhkan format output khusus

#### Konten yang Wajib Disertakan

Prompt kustom Anda harus menyertakan:

1. **Deskripsi Strategi Inti**
2. **Semua Hard Constraint** (rasio risk-reward, jumlah posisi, ukuran posisi, batas leverage, dll.)
3. **Persyaratan Format Output** (tag XML + format JSON)

#### Kerangka Template Lengkap

```
[Your Core Strategy]

# Hard Constraints
1. Risk-reward ratio ≥ 1:3
2. Maximum 3 positions
3. Single position: Altcoin 0.8-1.5x equity, BTC/ETH 5-10x equity
4. Leverage: Altcoin ≤5x, BTC/ETH ≤20x
5. Margin usage ≤ 90%
6. Minimum opening: General ≥12U, BTC/ETH ≥60U

# Output Format
Use <reasoning> and <decision> tags:

<reasoning>
Chain of thought analysis
</reasoning>

<decision>
```json
[{decision object}]
```
</decision>
```

#### Checklist Verifikasi

- [ ] Menyertakan semua hard constraint
- [ ] Mendefinisikan format output (XML + JSON)
- [ ] Logika strategi lengkap dan konsisten
- [ ] Sudah diuji secara menyeluruh

---

### Panduan Debugging

#### Masalah 1: Kesalahan Format Output AI

**Gejala**: Error sistem "JSON parsing failed"

**Langkah Investigasi**:
1. Lihat output mentah AI di log
   ```bash
   docker logs nofx-trader | tail -100
   ```
2. Periksa apakah tag XML `<reasoning>` dan `<decision>` digunakan
3. Periksa apakah format JSON benar

**Penyebab Umum**:
- AI tidak menggunakan tag `<decision>`
- JSON berisi komentar berbahasa Mandarin
- Angka JSON menyertakan pemisah ribuan (seperti 98,000)
- JSON menggunakan simbol rentang (seperti "2000~3000")

**Solusi**:
- Minta tag XML secara eksplisit di Prompt
- Tekankan JSON harus mematuhi format secara ketat (tanpa komentar, tanpa pemisah ribuan)
- Lihat [Spesifikasi Format Output JSON](#spesifikasi-format-output-json)

---

#### Masalah 2: Keputusan Ditolak

**Gejala**: Error sistem "Decision validation failed"

**Langkah Investigasi**:
1. Lihat pesan error validasi yang spesifik
   ```bash
   docker logs nofx-trader | grep "Validation failed"
   ```
2. Periksa apakah hard constraint dilanggar

**Penyebab Umum**:
- Rasio risk-reward < 1:3
- Leverage melebihi batas (Altcoin >5x, BTC/ETH >20x)
- Ukuran posisi di luar rentang
- Jumlah pembukaan terlalu kecil (<12 USDT atau BTC/ETH <60 USDT)

**Solusi**:
- Tekankan persyaratan hard constraint di Prompt
- Tambahkan logika pemeriksaan mandiri:
  ```
  Before outputting decision, self-check:
  - Is risk-reward ratio ≥ 1:3?
  - Is leverage within limits?
  - Does position size meet requirements?
  ```

---

#### Masalah 3: Keputusan AI Tidak Sesuai Harapan

**Gejala**: Keputusan AI tidak sesuai dengan harapan Anda

**Langkah Investigasi**:
1. Lihat analisis chain of thought AI (reasoning)
   ```bash
   docker logs nofx-trader | grep -A 20 "<reasoning>"
   ```
2. Periksa apakah ada ambiguitas di Prompt
3. Periksa apakah data pasar memenuhi kondisi entry Anda

**Saran Optimasi**:
- **Gunakan Indikator Kuantitatif yang Lebih Spesifik**
  ```
  ❌ Vague: "When market has long opportunity"
  ✅ Specific: "When MACD golden cross and RSI < 70 and volume surge > 20%"
  ```

- **Hindari Ungkapan yang Samar**
  ```
  ❌ Avoid: "feel", "might", "probably"
  ✅ Use: "when...", "if...then...", "must..."
  ```

- **Tambahkan Ambang Numerik yang Spesifik**
  ```
  ❌ Vague: "Price significant rise"
  ✅ Specific: "Price rises >3% within 15 minutes"
  ```

- **Periksa Konsistensi Logika**
  ```
  Entry and exit conditions should correspond
  If entry based on MACD golden cross, exit can use MACD death cross
  ```

---

## 📞 Dapatkan Bantuan

### Sumber Daya Resmi

- **GitHub Issues**: https://github.com/NoFxAiOS/nofx/issues
- **Dokumentasi Resmi**: Lihat README proyek
- **Diskusi Komunitas**: GitHub Discussions

### Template Pertanyaan

Saat mengalami masalah, harap sediakan informasi berikut:

```
Problem Description: [Briefly describe the issue]

Usage Method: [Method 1/2/3]

Prompt Content:
```
[Paste your Prompt content]
```

Error Logs:
```
[Paste relevant error logs]
```

Expected Behavior: [What you expected]

Actual Behavior: [What actually happened]
```

---

## 📝 Catatan Perubahan

### v1.0 (2025-01-09)
- Rilis awal
- Dokumentasi referensi field yang lengkap
- Tiga template strategi (Konservatif/Seimbang/Agresif)
- Checklist kualitas dan kasus kesalahan umum
- Topik lanjutan dan panduan debugging

---

**Versi Dokumen**: v1.0
**Terakhir Diperbarui**: 2025-01-09
**Pengelola**: Nofx Team CoderMageFox
