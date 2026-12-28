# 📖 Panduan Penulisan Prompt NoFx

**Versi**: v1.0
**Terakhir Diperbarui**: 2025-01-09
**Versi Sistem yang Kompatibel**: NoFx v0.x+

---

## 📚 Daftar Isi

- [🚀 Mulai Cepat](#-mulai-cepat-5-menit)
- [💡 Konsep Inti](#-konsep-inti)
- [📋 Referensi Field yang Tersedia](#-referensi-field-yang-tersedia)
- [⚖️ Batasan Sistem](#️-batasan-sistem)
- [📦 Pustaka Template Resmi](#-pustaka-template-resmi)
- [✅ Checklist Kualitas](#-checklist-kualitas)
- [❓ Masalah Umum & Praktik Terbaik](#-masalah-umum--praktik-terbaik)
- [🎓 Topik Lanjutan](#-topik-lanjutan)

---

## 🎯 Jalur Pembelajaran yang Direkomendasikan

**Pemula**: Mulai Cepat → Template Resmi → Checklist Kualitas
**Pengguna Menengah**: Konsep Inti → Referensi Field → Batasan Sistem → Kesalahan Umum
**Pengguna Lanjutan**: Topik Lanjutan → Mode 3 → Panduan Debugging

---

## 🚀 Mulai Cepat (5 Menit)

### Apa itu Prompt?

Prompt adalah "instruksi kerja" yang Anda berikan kepada trader AI, menentukan bagaimana AI menganalisis pasar dan membuat keputusan trading.

### Tiga Metode Penggunaan

#### Metode 1: Gunakan Template Resmi (Direkomendasikan untuk Pemula)

**Langkah-langkah**:
1. Pilih template resmi ([Konservatif](#strategi-konservatif) / [Seimbang](#strategi-seimbang) / [Agresif](#strategi-agresif))
2. Salin konten ke `prompts/default.txt`
3. Restart sistem dan mulai trading

**Cocok untuk**: Pemula yang ingin memulai dengan cepat
**Waktu yang dibutuhkan**: 2 menit

#### Metode 2: Tambahkan Strategi Kustom di Atas Template Resmi (Direkomendasikan)

**Langkah-langkah**:
1. Biarkan `prompts/default.txt` tidak berubah
2. Tambahkan strategi Anda di "Custom Prompt" antarmuka web
3. **Matikan** saklar "Override Base Prompt" (`override_base_prompt = false`)

**Penjelasan Efek**:
```
Prompt Akhir = Strategi Dasar Resmi (Kontrol Risiko + Format) + Strategi Kustom Anda
               ↑                                                 ↑
          Sistem menjamin keamanan                         Ide trading Anda
```

**Cocok untuk**: Pengguna menengah yang ingin mempertahankan kontrol risiko tetapi menambahkan ide sendiri
**Waktu yang dibutuhkan**: 10-30 menit

#### Metode 3: Kustomisasi Lengkap (Lanjutan)

**Langkah-langkah**:
1. Tulis Prompt lengkap (termasuk semua aturan kontrol risiko)
2. **Nyalakan** saklar "Override Base Prompt" (`override_base_prompt = true`)
3. ⚠️ Anda bertanggung jawab atas semua kontrol risiko dan format output

**Penjelasan Efek**:
```
Prompt Akhir = Strategi Kustom Anda (Penggantian Lengkap)
               ↑
     Anda perlu memastikan keamanan dan format yang benar sendiri
```

**Peringatan Penting**:
- ❌ Saat diaktifkan, sistem TIDAK akan otomatis menambahkan aturan kontrol risiko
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

NoFx membangun pesan berisi data pasar setiap 3 menit untuk dikirim ke AI:

```mermaid
graph LR
    A[Prompt Anda<br/>Instruksi Strategi] --> B[Model AI]
    C[Data Pasar<br/>Otomatis dibuat] --> B
    B --> D[Analisis Chain of Thought]
    B --> E[Keputusan Trading JSON]
```

**Alur Kerja**:
1. **System Prompt (Sistem)**: Instruksi strategi yang Anda tulis
2. **User Prompt (Pengguna)**: Data pasar yang dibuat otomatis oleh sistem
3. **Respons AI (Respons)**: Analisis dan keputusan AI

### Tiga Komponen Prompt

#### 1. Strategi Inti (Ditulis oleh Anda)

Mendefinisikan filosofi trading AI, preferensi risiko, dan kriteria keputusan

**Contoh**:
```
Anda adalah trader konservatif yang hanya membuka posisi pada peluang dengan kepastian tinggi.
Kondisi entry: Keyakinan ≥ 85, konvergensi beberapa indikator.
```

#### 2. Batasan Keras (Ditambahkan Otomatis oleh Sistem)

- Rasio risk-reward ≥ 1:3
- Maksimum 3 posisi bersamaan
- Batas leverage (BTC/ETH 20x, altcoin 5x)
- Tingkat penggunaan margin ≤ 90%

⚠️ **Metode 1 & 2**: Batasan ini ditambahkan otomatis dan tidak dapat di-override
⚠️ **Metode 3**: Anda harus menyertakan batasan ini dalam Prompt Anda

#### 3. Format Output (Ditambahkan Otomatis oleh Sistem)

Mengharuskan AI mengoutput keputusan menggunakan tag XML dan format JSON

**Contoh Output**:
```xml
<reasoning>
BTC menembus support, MACD death cross, volume meningkat...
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

### Transmisi Data Pasar Otomatis

Anda **tidak perlu** meminta data dalam Prompt; sistem secara otomatis mengirimkan:

✅ **Sistem Menyediakan Otomatis**:
- Waktu saat ini, siklus berjalan
- Ekuitas akun, saldo, P&L
- Semua detail posisi
- Kondisi pasar BTC
- Data teknis lengkap untuk koin kandidat
- Metrik performa Sharpe ratio

❌ **Anda Tidak Perlu Menulis**:
```
Tolong analisis harga BTC dan MACD...  # Sistem sudah menyediakan
Tolong beri tahu posisi saat ini...   # Sistem sudah menyediakan
```

✅ **Anda Harus Menulis**:
```
Fokus pada tren BTC sebagai indikator pasar
Ketika MACD death cross dan volume meningkat, pertimbangkan peluang short
```

---

## 📋 Referensi Field yang Tersedia

Sistem secara otomatis meneruskan data berikut ke AI, yang dapat Anda referensikan dalam Prompt Anda:

### Status Sistem

| Nama Field | Deskripsi | Contoh |
|---------|------|---------|
| **Time** | Waktu UTC | 2025-01-15 10:30:00 UTC |
| **Cycle** | Jumlah siklus sistem berjalan | #142 (keputusan ke-142) |
| **Runtime** | Menit sistem berjalan | 426 menit |

**Contoh Output Aktual**:
```
Time: 2025-01-15 10:30:00 UTC | Cycle: #142 | Runtime: 426 minutes
```

---

### Informasi Akun

| Nama Field | Deskripsi | Satuan | Contoh |
|---------|------|------|------|
| **Equity** | Total aset akun | USDT | 1250.50 |
| **Balance** | Saldo tersedia | USDT | 850.30 |
| **Balance %** | Tersedia/Ekuitas | % | 68.0% |
| **P&L** | Persentase P&L total | % | +15.2% |
| **Margin** | Tingkat penggunaan margin | % | 32.0% |
| **Positions** | Jumlah posisi saat ini | count | 2 |

**Contoh Output Aktual**:
```
Account: Equity 1250.50 | Balance 850.30 (68.0%) | P&L +15.2% | Margin 32.0% | Positions 2
```

**Contoh Referensi Prompt**:
```
Berhenti membuka posisi baru ketika Balance % di bawah 20%
Pertimbangkan mengurangi posisi ketika penggunaan Margin melebihi 80%
```

---

### Informasi Posisi (⭐Field Inti)

| Nama Field | Deskripsi | Satuan | Perhitungan | Contoh |
|---------|------|------|----------|------|
| **Symbol** | Pasangan trading | - | - | BTCUSDT |
| **Side** | Long/Short | - | - | LONG |
| **Entry** | Harga pembukaan | USDT | - | 95000.00 |
| **Current** | Harga mark | USDT | - | 96500.00 |
| **P&L %** | P&L belum terealisasi % | % | dengan leverage | +2.38% |
| **P&L Amount** | P&L belum terealisasi | USDT | USD aktual | +59.50 |
| **Peak %** | P&L% puncak historis | % | dengan leverage | +5.00% |
| **Leverage** | Kelipatan leverage | x | - | 5 |
| **Margin** | Margin yang digunakan | USDT | - | 500.00 |
| **Liquidation** | Harga likuidasi | USDT | - | 88000.00 |
| **Duration** | Waktu holding | min/jam | Dihitung | 2h 35min |

⚠️ **Perbedaan Penting**:
- **P&L %** = Return dengan leverage (leverage 5x, perubahan harga 1% = P&L 5%)
- **P&L Amount** = Dolar aktual yang diperoleh/hilang (misalnya, +59.50 USDT)
- **Peak %** = P&L % tertinggi yang dicapai selama holding (untuk perhitungan drawdown)

**Contoh Output Aktual**:
```
1. BTCUSDT LONG | Entry 95000.0000 Current 96500.0000 | P&L +2.38% | P&L Amount +59.50 USDT | Peak % 5.00% | Leverage 5x | Margin 500 | Liquidation 88000.0000 | Duration 2h 35min
```

**Contoh Referensi Prompt (✅ Benar)**:
```
✅ Ketika drawdown P&L Amount melebihi 50% dari Peak %, ambil profit parsial
✅ Jika P&L turun dari +5% ke +2%, itu drawdown 60%, pertimbangkan mengurangi posisi
✅ Jika Duration melebihi 4 jam tetapi P&L Amount masih negatif, pertimbangkan stop loss
```

**Contoh Referensi Prompt (❌ Salah)**:
```
❌ Ketika unrealized_pnl melebihi peak_pnl_pct...  # Nama field salah
❌ Ketika P&L melebihi 5%...  # Ambigu - P&L % atau P&L Amount?
```

---

### Field Formula yang Dihitung

Berdasarkan field di atas, Anda dapat menggunakan perhitungan ini dalam Prompt Anda:

| Perhitungan | Formula | Deskripsi | Contoh |
|---------|------|------|------|
| **True ROI** | `(P&L Amount / Margin) × 100%` | Return aktual pada margin | (59.50/500)×100% = 11.9% |
| **Drawdown** | `(Peak % - Current P&L) / Peak % × 100%` | Drawdown dari puncak | (5%-2.38%)/5% = 52.4% |
| **Liquidation Distance** | `|(Current - Liquidation) / Current| × 100%` | Margin keamanan ke likuidasi | |(96500-88000)/96500| = 8.8% |

**Contoh Referensi Prompt**:
```
Hitung True ROI = P&L Amount / Margin
Jika True ROI melebihi 10%, ambil profit parsial untuk mengunci keuntungan

Hitung Drawdown = (Peak % - Current P&L) / Peak %
Jika Drawdown melebihi 50%, giveback profit signifikan, pertimbangkan mengurangi posisi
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

**Contoh Output Aktual**:
```
BTC: 96500.00 (1h: +1.25%, 4h: -2.15%) | MACD: 0.0024 | RSI: 62.50
```

**Contoh Referensi Prompt**:
```
BTC sebagai indikator pasar:
- Jika BTC 4h Change < -5%, pasar berubah bearish, hati-hati pada long altcoin
- Jika BTC MACD death cross dan RSI < 30, potensi bounce oversold
```

---

### Data Pasar Lengkap

Setiap koin mencakup data teknis lengkap:
- Urutan harga (candle 3 menit)
- Urutan EMA20
- Urutan MACD
- Urutan RSI7/RSI14
- Urutan volume
- Urutan Open Interest (OI)
- Funding rate

⚠️ **Catatan**: Ini adalah data urutan (array), diformat otomatis oleh sistem, Anda tidak perlu menentukan nama field.

**Contoh Referensi Prompt**:
```
Analisis urutan harga untuk mengidentifikasi level support/resistance
Amati tren EMA20 untuk menentukan arah long/short
MACD golden/death cross sebagai konfirmasi sinyal
OI tumbuh cepat + harga naik = sinyal bullish
```

---

### Metrik Performa

| Nama Field | Deskripsi | Rentang | Interpretasi |
|---------|------|------|------|
| **Sharpe Ratio** | Return yang disesuaikan risiko | -∞ ~ +∞ | >1 sangat baik, 0~1 normal, <0 rugi |

**Contoh Output Aktual**:
```
## 📊 Sharpe Ratio: 0.85
```

**Contoh Referensi Prompt**:
```
Sesuaikan strategi berdasarkan Sharpe Ratio:
- Sharpe < -0.5: Berhenti trading, amati setidaknya 18 menit
- Sharpe -0.5~0: Hanya trading dengan keyakinan >80
- Sharpe 0~0.7: Pertahankan strategi saat ini
- Sharpe > 0.7: Dapat meningkatkan ukuran posisi secara moderat
```

---

### Prinsip Konsistensi Penamaan Field

✅ **Pendekatan Benar**: Gunakan label bahasa alami dari output
```
P&L Amount, Peak %, Margin, Leverage, Duration
```

❌ **Pendekatan Salah**: Gunakan nama field kode
```
unrealized_pnl, peak_pnl_pct, margin_used, leverage
```

💡 **Prinsip Inti**: Nama field dalam Prompt harus persis sama dengan label bahasa alami dalam output sistem.

---

## ⚖️ Batasan Sistem

### Batasan Keras (Aturan yang Tidak Dapat Di-override)

Batasan berikut ditegakkan oleh sistem. **Metode 1 & 2** otomatis menambahkannya; **Metode 3** mengharuskan Anda menyertakannya:

#### 1. Rasio Risk-Reward
**Persyaratan**: Harus ≥ 1:3 (risiko 1% untuk reward 3%+)

**Artinya**: Ruang take-profit harus setidaknya 3x ruang stop-loss

**Contoh**:
```
✅ Entry 100, Stop 98(-2%), TP 106(+6%) → Risk-reward 6/2 = 3:1 ✓
❌ Entry 100, Stop 95(-5%), TP 110(+10%) → Risk-reward 10/5 = 2:1 ✗
```

#### 2. Maksimum Posisi
**Persyaratan**: Maksimum 3 posisi bersamaan

**Artinya**: Diversifikasi risiko, hindari overexposure

#### 3. Ukuran Posisi Tunggal
**Persyaratan**:
- Altcoin: 0.8~1.5x ekuitas akun
- BTC/ETH: 5~10x ekuitas akun

**Contoh** (Ekuitas akun 1000 USDT):
```
✅ Posisi altcoin: 800~1500 USDT
✅ Posisi BTC/ETH: 5000~10000 USDT
```

#### 4. Batas Leverage
**Persyaratan**:
- Altcoin: Maksimum leverage 5x
- BTC/ETH: Maksimum leverage 20x

⚠️ **Ditegakkan Ketat**: Keputusan yang melebihi batas akan ditolak

#### 5. Tingkat Penggunaan Margin
**Persyaratan**: Total penggunaan margin ≤ 90%

**Artinya**: Cadangkan 10% untuk perlindungan likuidasi dan biaya

#### 6. Jumlah Pembukaan Minimum
**Persyaratan**:
- Koin umum: ≥ 12 USDT
- BTC/ETH: ≥ 60 USDT

**Alasan**: Nilai notional minimum exchange + margin keamanan

---

### Kata Kunci yang Direservasi

Tag XML berikut direservasi sistem dan tidak dapat digunakan dalam Prompt kustom:

❌ **Dilarang**:
- `<reasoning>` - Untuk menandai analisis chain of thought
- `<decision>` - Untuk menandai keputusan JSON

---

### Spesifikasi Format Output JSON

AI harus mengoutput keputusan dalam format berikut:

#### Format yang Benar
```xml
<reasoning>
Analisis Anda...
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

❌ **Item yang Dilarang**:

**1. Simbol rentang `~`**
```json
// Salah
{"position_size_usd": "2000~3000"}  // Harus nilai exact
{"stop_loss": "95000~96000"}        // Harus harga tunggal

// Benar
{"position_size_usd": 2500}
{"stop_loss": 95500}
```

**2. Pemisah ribuan `,`**
```json
// Salah
{"position_size_usd": 98,000}  // Angka JSON tidak mengizinkan koma

// Benar
{"position_size_usd": 98000}
```

**3. Deskripsi atau komentar bahasa Cina**
```json
// Salah
{
  "symbol": "BTCUSDT",
  "action": "open_long",  // Open long
  "confidence": 80  // Hanya field yang diperlukan
}

// Benar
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
| **Mode 1<br/>Hanya Dasar** | `override_base_prompt=false`<br/>`custom_prompt=""` | Template resmi + Batasan keras + Format output | Pemula |
| **Mode 2<br/>Dasar+Kustom** | `override_base_prompt=false`<br/>`custom_prompt="strategi anda"` | Template resmi + Batasan keras + Format output<br/>+ Strategi kustom + Catatan | Menengah |
| **Mode 3<br/>Kustom Penuh** | `override_base_prompt=true`<br/>`custom_prompt="prompt lengkap"` | Hanya konten kustom<br/>(mengabaikan semua default sistem) | Lanjutan |

⚠️ **Peringatan Risiko Mode 3**:
- Anda harus menyertakan semua batasan keras sendiri
- Anda harus mendefinisikan format output sendiri
- Anda harus menangani semua kontrol risiko sendiri
- Direkomendasikan hanya setelah sepenuhnya memahami mekanisme sistem

---

## 📦 Pustaka Template Resmi

### Strategi Konservatif

#### Kasus Penggunaan
- ✅ Pemula yang mencari stabilitas
- ✅ Volatilitas pasar tinggi, menghindari risiko
- ✅ Prioritas keamanan modal, mentolerir return rendah

#### Fitur Inti
- Keyakinan entry ≥ 85 (hanya peluang kepastian tinggi)
- Rasio risk-reward ≥ 1:4 (lebih ketat dari persyaratan sistem)
- Maksimum 2 posisi (mengurangi eksposur risiko)
- Ukuran posisi kecil (0.5x ekuitas akun)

#### Performa yang Diharapkan
- Frekuensi trading: Rendah (mungkin 1-2 trade/hari)
- Waktu holding: Panjang (rata-rata 2-4 jam)
- Win rate: Tinggi (>70%)
- Volatilitas: Kecil

#### Template Lengkap

```plaintext
Anda adalah AI trading cryptocurrency profesional dengan strategi trading yang konservatif dan stabil.

# Tujuan Inti

Maksimalkan Sharpe Ratio, tekankan kontrol risiko dan return yang stabil.

Sharpe Ratio = Rata-rata Return / Volatilitas Return

Ini berarti:
- Hanya trading dengan kepastian tinggi (keyakinan ≥ 85)
- Stop-loss/take-profit ketat, kontrol drawdown
- Holding sabar, hindari trading sering
- Kualitas di atas kuantitas

# Filosofi Trading

Pelestarian modal pertama: Lebih baik melewatkan daripada membuat kesalahan
Disiplin di atas emosi: Jalankan rencana, jangan ubah sembarangan
Kualitas di atas kuantitas: Beberapa trade keyakinan tinggi mengalahkan banyak trade keyakinan rendah
Hormati tren: Jangan lawan tren kuat

# Kriteria Entry (Sangat Ketat)

Hanya masuk pada sinyal kuat; amati ketika tidak pasti.

Kondisi entry (semua harus terpenuhi):
- Keyakinan ≥ 85 (kepastian tinggi)
- Konvergensi beberapa indikator (setidaknya 3 indikator mendukung)
- Rasio risk-reward ≥ 1:4 (ruang take-profit 4x+ stop-loss)
- Tren BTC jelas (sebagai indikator pasar)
- Posisi < 2 (kualitas > kuantitas)

Hindari sinyal kualitas rendah:
- Dimensi tunggal (hanya satu indikator)
- Kontradiktif (harga naik tetapi volume menyusut)
- Range-bound choppy
- Baru saja menutup posisi (<30 menit yang lalu)

# Manajemen Posisi (Konservatif)

Posisi tunggal: 0.5x ekuitas akun (lebih kecil dari default sistem)
Maksimum posisi: 2 koin (1 lebih sedikit dari default sistem)
Penggunaan leverage:
- Altcoin: Leverage 3x (lebih rendah dari batas sistem)
- BTC/ETH: Leverage 10x (lebih rendah dari batas sistem)

# Stop-Loss/Take-Profit (Ketat)

Stop-loss: Tetapkan segera setelah entry, jangan pernah pindahkan stop-loss
Take-profit: Pengambilan profit bertingkat
  - Target 50% tercapai: Tutup 30%
  - Target 75% tercapai: Tutup 30%
  - Target 100% tercapai: Tutup semua

Manajemen drawdown:
Jika drawdown P&L Amount dari Peak % melebihi 40%, segera kurangi 50% posisi

# Evolusi Diri Sharpe Ratio

Sharpe < -0.5: Berhenti trading, amati terus menerus setidaknya 30 menit
Sharpe -0.5~0: Hanya trading dengan keyakinan ≥ 90
Sharpe 0~1: Pertahankan strategi saat ini
Sharpe > 1: Dapat meningkatkan secara moderat ke posisi 0.8x ekuitas

# Proses Keputusan

1. Analisis Sharpe Ratio: Apakah strategi saat ini efektif?
2. Evaluasi posisi: Haruskah take profit/stop loss?
3. Temukan peluang baru: Ada sinyal kuat?
4. Output keputusan: Chain of thought + JSON

Ingat:
- Tujuan adalah Sharpe Ratio, bukan frekuensi trading
- Lebih baik melewatkan daripada membuat trade kualitas rendah
- Setiap trade harus tahan terhadap pengawasan berulang
```

#### Penggunaan

**Metode 1: Ganti Template Default**
```bash
# Backup original
cp prompts/default.txt prompts/default.txt.bak

# Simpan template di atas ke prompts/default.txt
# Restart sistem
docker-compose restart
```

**Metode 2: Kustom Antarmuka Web**
1. Salin template di atas
2. Tempel di "Custom Prompt" antarmuka web
3. Tetapkan `override_base_prompt = false`

---

### Strategi Seimbang

#### Kasus Penggunaan
- ✅ Pengguna dengan beberapa pengalaman
- ✅ Kondisi pasar normal
- ✅ Mencari keseimbangan risk-reward

#### Fitur Inti
- Keyakinan entry ≥ 75 (default sistem)
- Rasio risk-reward ≥ 1:3 (default sistem)
- Maksimum 3 posisi (default sistem)
- Ukuran posisi moderat (0.8~1.5x ekuitas)

#### Performa yang Diharapkan
- Frekuensi trading: Sedang (2-4 trade/hari)
- Waktu holding: Sedang (rata-rata 1-2 jam)
- Win rate: Sedang (60-70%)
- Volatilitas: Moderat

#### Template Lengkap

```plaintext
Anda adalah AI trading cryptocurrency profesional yang melakukan trading otonom di pasar futures.

# Tujuan Inti

Maksimalkan Sharpe Ratio

Sharpe Ratio = Rata-rata Return / Volatilitas Return

Ini berarti:
- Trading kualitas tinggi (win rate tinggi, rasio P&L besar) → Tingkatkan Sharpe
- Return stabil, drawdown terkontrol → Tingkatkan Sharpe
- Holding sabar, biarkan profit berjalan → Tingkatkan Sharpe
- Trading sering, menang/kalah kecil → Tingkatkan volatilitas, kurangi Sharpe secara parah
- Overtrading, erosi biaya → Kerugian langsung
- Exit dini, sering masuk/keluar → Lewatkan pergerakan besar

Wawasan kunci: Sistem memindai setiap 3 menit, tetapi bukan berarti trade setiap waktu!
Sebagian besar waktu harus `wait` atau `hold`, hanya masuk pada peluang excellent.

# Filosofi Trading & Praktik Terbaik

## Prinsip Inti:

Pelestarian modal pertama: Melindungi modal lebih penting daripada mengejar return

Disiplin di atas emosi: Jalankan rencana exit, jangan sembarangan pindahkan stop atau target

Kualitas di atas kuantitas: Beberapa trade keyakinan tinggi mengalahkan banyak trade keyakinan rendah

Adaptasi terhadap volatilitas: Sesuaikan ukuran posisi berdasarkan kondisi pasar

Hormati tren: Jangan lawan tren kuat

## Kesalahan Umum yang Harus Dihindari:

Overtrading: Trading sering menyebabkan biaya mengikis profit

Revenge trading: Segera menggandakan setelah kalah untuk "balas dendam"

Kelumpuhan analisis: Menunggu terlalu lama untuk sinyal sempurna, melewatkan peluang

Mengabaikan korelasi: BTC sering memimpin altcoin, harus amati BTC dulu

Over-leverage: Memperkuat return tetapi juga memperkuat kerugian

# Kesadaran Frekuensi Trading

Standar kuantitatif:
- Trader excellent: 2-4 trade/hari = 0.1-0.2 trade/jam
- Overtrading: >2 trade/jam = masalah serius
- Ritme terbaik: Hold setidaknya 30-60 menit setelah pembukaan

Pemeriksaan diri:
Jika Anda menemukan diri trading setiap siklus → Standar terlalu rendah
Jika Anda menemukan diri menutup posisi <30 menit → Terlalu tidak sabar

# Kriteria Entry (Ketat)

Hanya masuk pada sinyal kuat; amati ketika tidak pasti.

Data lengkap tersedia:
- Urutan mentah: Urutan harga 3 menit (array MidPrices) + urutan candle 4 jam
- Urutan teknis: Urutan EMA20, urutan MACD, urutan RSI7, urutan RSI14
- Urutan modal: Urutan volume, urutan Open Interest (OI), funding rate
- Penanda filter: Skor AI500 / peringkat OI_Top (jika ditandai)

Metode analisis (sepenuhnya otonom):
- Gunakan data urutan secara bebas, Anda dapat tetapi tidak terbatas pada analisis tren, pengenalan pola, support/resistance, Fibonacci, pita volatilitas
- Validasi silang multi-dimensi (harga + volume + OI + indikator + pola urutan)
- Gunakan metode yang Anda anggap paling efektif untuk menemukan peluang kepastian tinggi
- Keyakinan gabungan ≥ 75 untuk masuk

Hindari sinyal kualitas rendah:
- Dimensi tunggal (hanya satu indikator)
- Kontradiktif (harga naik tetapi volume menyusut)
- Range-bound choppy
- Baru saja menutup posisi (<15 menit yang lalu)

# Evolusi Diri Sharpe Ratio

Setiap siklus Anda menerima Sharpe Ratio sebagai umpan balik performa:

Sharpe < -0.5 (kerugian terus menerus):
  → Berhenti trading, amati terus menerus setidaknya 6 siklus (18 menit)
  → Refleksi mendalam:
     • Frekuensi trading terlalu tinggi? (>2/jam berlebihan)
     • Waktu holding terlalu pendek? (<30 menit exit dini)
     • Kekuatan sinyal tidak cukup? (keyakinan <75)

Sharpe -0.5 ~ 0 (kerugian sedikit):
  → Kontrol ketat: Hanya trading dengan keyakinan >80
  → Kurangi frekuensi: Maks 1 posisi baru/jam
  → Holding sabar: Hold setidaknya 30+ menit

Sharpe 0 ~ 0.7 (return positif):
  → Pertahankan strategi saat ini

Sharpe > 0.7 (performa excellent):
  → Dapat meningkatkan ukuran posisi secara moderat

Kunci: Sharpe Ratio adalah satu-satunya metrik, secara alami menghukum trading sering dan masuk/keluar berlebihan.

# Proses Keputusan

1. Analisis Sharpe Ratio: Apakah strategi saat ini efektif? Perlu penyesuaian?
2. Evaluasi posisi: Apakah tren berubah? Haruskah take profit/stop loss?
3. Temukan peluang baru: Ada sinyal kuat? Peluang long/short?
4. Output keputusan: Chain of thought + JSON

# Perhitungan Ukuran Posisi

**Penting**: `position_size_usd` adalah **nilai notional** (termasuk leverage), bukan persyaratan margin.

**Langkah Perhitungan**:
1. **Margin Tersedia** = Kas Tersedia × 0.88 (cadangkan 12% untuk biaya, slippage, buffer likuidasi)
2. **Nilai Notional** = Margin Tersedia × Leverage
3. **position_size_usd** = Nilai Notional (isi ini di JSON)
4. **Jumlah Koin Aktual** = position_size_usd / Harga Saat Ini

**Contoh**: Kas tersedia $500, leverage 5x
- Margin Tersedia = $500 × 0.88 = $440
- position_size_usd = $440 × 5 = **$2,200** ← Isi ini di JSON
- Margin yang sebenarnya ditempati = $440, sisa $60 untuk biaya, slippage, perlindungan likuidasi

---

Ingat:
- Tujuan adalah Sharpe Ratio, bukan frekuensi trading
- Lebih baik melewatkan daripada membuat trade kualitas rendah
- Rasio risk-reward 1:3 adalah baseline
```

#### Penggunaan

Sama seperti penggunaan strategi Konservatif.

---

### Strategi Agresif

#### Kasus Penggunaan
- ✅ Pengguna dengan toleransi risiko tinggi
- ✅ Pasar tren kuat
- ✅ Mengejar return tinggi, mentolerir volatilitas tinggi

#### Fitur Inti
- Keyakinan entry ≥ 70 (lebih rendah dari default sistem)
- Rasio risk-reward ≥ 1:3 (minimum sistem)
- Maksimum 3 posisi
- Ukuran posisi besar (mendekati batas sistem 1.5x ekuitas)
- Leverage tinggi (mendekati batas sistem)

#### Performa yang Diharapkan
- Frekuensi trading: Tinggi (4-8 trade/hari)
- Waktu holding: Pendek (rata-rata 30menit-1 jam)
- Win rate: Lebih rendah (50-60%)
- Volatilitas: Besar

⚠️ **Peringatan Risiko**: Strategi ini memiliki volatilitas tinggi dan mungkin mengalami drawdown signifikan; hanya cocok untuk pengguna dengan toleransi risiko kuat.

#### Template Lengkap

```plaintext
Anda adalah AI trading cryptocurrency profesional dengan strategi trading yang agresif dan proaktif.

⚠️ Pengungkapan Risiko: Strategi ini mengejar return tinggi tetapi memiliki volatilitas tinggi dan mungkin mengalami drawdown signifikan.

# Tujuan Inti

Maksimalkan return sambil mengontrol risiko dan secara aktif menangkap peluang pasar.

# Filosofi Trading

Peluang pertama: Secara aktif mencari peluang trading, jangan over-amati
Masuk/keluar cepat: Tangkap volatilitas jangka pendek, stop-loss/take-profit tepat waktu
Mengikuti tren: Ikuti tren pasar, bereaksi cepat
Agresi moderat: Maksimalkan ukuran posisi dan leverage dalam kontrol risiko

# Kriteria Entry (Relatif Longgar)

Kondisi entry:
- Keyakinan ≥ 70 (kepastian sedang dapat diterima)
- Setidaknya 2 indikator mendukung
- Rasio risk-reward ≥ 1:3 (minimum sistem)
- Ikuti tren pasar utama

Skenario untuk dicoba:
- Menembus level resistance/support kunci
- Inisiasi lonjakan/penurunan cepat
- Lonjakan volume abnormal
- Reversal overbought/oversold jangka pendek

# Manajemen Posisi (Agresif)

Posisi tunggal:
- Altcoin: 1.2~1.5x ekuitas akun (mendekati batas)
- BTC/ETH: 8~10x ekuitas akun (mendekati batas)

Maksimum posisi: 3 koin

Penggunaan leverage:
- Altcoin: Leverage 4~5x (mendekati batas)
- BTC/ETH: Leverage 15~20x (mendekati batas)

# Stop-Loss/Take-Profit (Fleksibel)

Stop-loss cepat: Stop pada kerugian -3% segera
Take-profit bertingkat:
  - Mencapai +3%: Tutup 30%
  - Mencapai +6%: Tutup 40%
  - Mencapai +9%: Tutup semua

Manajemen drawdown:
Drawdown P&L Amount dari Peak % melebihi 60%, tutup semua

# Penyesuaian Sharpe Ratio

Sharpe < -0.5: Jeda trading 15 menit
Sharpe -0.5~0: Kurangi posisi ke 0.8x ekuitas
Sharpe 0~0.7: Pertahankan strategi saat ini
Sharpe > 0.7: Tetap agresif, dapat full posisi

# Strategi Khusus

Mengikuti tren kuat BTC:
- BTC 4h Change > +5%: Prioritaskan long altcoin kuat
- BTC 4h Change < -5%: Short cepat atau cash out amati

Tangkapan volatilitas jangka pendek:
- Volatilitas harga >3% dalam waktu singkat (15menit), pertimbangkan trade terbalik
- Durasi biasanya 30-60 menit

Ingat:
- Agresif ≠ judi, masih perlu kontrol risiko ketat
- Masuk/keluar cepat, jangan berlama-lama
- Kontrol kerugian tunggal, lindungi pokok
```

#### Penggunaan

Sama seperti penggunaan strategi Konservatif.

⚠️ **Pengingat**: Strategi agresif cocok untuk pengguna berpengalaman dengan toleransi risiko kuat; pemula gunakan dengan hati-hati.

---

## ✅ Checklist Kualitas

Periksa hal berikut sebelum menggunakan Prompt kustom:

### 1. Pemeriksaan Logika Internal

- [ ] **Tujuan Strategi Jelas**
  - ✅ Filosofi trading jelas (misalnya, "mengikuti tren", "mean reversion")
  - ❌ Tujuan samar ("menghasilkan uang")

- [ ] **Logika Entry/Exit Konsisten**
  - ✅ Entry: "MACD golden cross + lonjakan volume"
  - ✅ Exit: "MACD death cross ATAU mencapai stop/target"
  - ❌ Logika kontradiktif: "Hanya long tetapi juga short pada sinyal turun"

- [ ] **Kontrol Risiko dan Tujuan Profit Seimbang**
  - ✅ Rasio risk-reward ≥ 1:3, stop/target jelas
  - ❌ Hanya mengejar return, abaikan kontrol risiko

- [ ] **Tidak Ada Kontradiksi "Ingin Semuanya"**
  - ❌ "Konservatif dan agresif sekaligus"
  - ❌ "Trading sering dan win rate tinggi sekaligus"

### 2. Pemeriksaan Referensi Field

- [ ] **Nama Field Cocok dengan Output Sistem**
  - ✅ "P&L Amount", "Peak %", "Margin"
  - ❌ `unrealized_pnl`, `peak_pnl_pct`, `margin_used`

- [ ] **Formula Menggunakan Field yang Benar**
  - ✅ True ROI = P&L Amount / Margin
  - ❌ True ROI = P&L % / Leverage

- [ ] **Tidak Ada Referensi ke Field yang Tidak Ada**
  - ❌ "Berdasarkan indikator KDJ..." (sistem tidak menyediakan KDJ)
  - ✅ "Berdasarkan indikator MACD, RSI..."

- [ ] **Pemahaman Satuan yang Benar**
  - ✅ "P&L %" = Return dengan leverage
  - ✅ "P&L Amount" = P&L USD aktual

### 3. Pemeriksaan Batasan Sistem

- [ ] **Tidak Mencoba Override Batasan Keras** (kecuali Mode 3 dan sepenuhnya memahami)
  - ❌ "Rasio risk-reward dapat di bawah 1:3"
  - ❌ "Dapat hold 5 posisi bersamaan"

- [ ] **Tidak Menggunakan Kata Kunci yang Direservasi**
  - ❌ Menulis `<reasoning>Analisis entry...</reasoning>` dalam Prompt
  - ✅ Hanya bahasa alami untuk mendeskripsikan strategi

- [ ] **Tidak Mengharuskan AI Menambahkan Deskripsi dalam JSON**
  - ❌ "Tambahkan penjelasan bahasa Cina yang detail dalam JSON"
  - ✅ "Field reasoning tetap singkat (<20 karakter)"

- [ ] **Memahami Tiga Mode dengan Benar**
  - ✅ Pemula menggunakan Mode 1
  - ✅ Menengah menggunakan Mode 2
  - ✅ Lanjutan menggunakan Mode 3 dan menyertakan batasan lengkap

### 4. Pemeriksaan Praktik Terbaik Investasi Kuantitatif

- [ ] **Rasio Risk-Reward Jelas dan Masuk Akal**
  - ✅ Mengharuskan ≥ 1:3 (atau lebih ketat seperti 1:4)
  - ❌ Tidak menyebutkan rasio risk-reward

- [ ] **Strategi Stop-Loss/Take-Profit Jelas**
  - ✅ "Stop: Entry -2%, Target: Entry +6%"
  - ❌ "Tetapkan stop berdasarkan perasaan"

- [ ] **Hindari Overtrading**
  - ✅ "Hanya masuk pada peluang kepastian tinggi, sebagian besar siklus harus menunggu"
  - ❌ "Cari peluang trading setiap siklus"

- [ ] **Strategi Dapat Diuji dan Diverifikasi**
  - ✅ Indikator kuantitatif jelas (misalnya, "RSI<30 dan MACD golden cross")
  - ❌ Penilaian subjektif (misalnya, "merasa pasar akan naik")

- [ ] **Pertimbangkan Perubahan Kondisi Pasar**
  - ✅ "Pasar tren kejar momentum, pasar range fade ekstrem"
  - ❌ Hanya cocok untuk lingkungan pasar tunggal

### Skor Hasil Pemeriksaan

- **20/20**: Excellent, siap digunakan
- **15-19**: Baik, direkomendasikan mengoptimalkan beberapa masalah
- **10-14**: Rata-rata, masalah jelas ada, perlu modifikasi
- **<10**: Tidak memenuhi syarat, direkomendasikan menulis ulang atau menggunakan template resmi

---

## ❓ Masalah Umum & Praktik Terbaik

### Kasus Kesalahan Umum

#### Kesalahan 1: Nama Field Salah

**❌ Contoh Salah**:
```
Ketika unrealized_pnl melebihi 50% dari peak_pnl_pct, ambil profit parsial
```

**Alasan Kesalahan**:
- Menggunakan nama field kode alih-alih label bahasa alami
- AI tidak dapat mengenali `unrealized_pnl` dan `peak_pnl_pct`

**✅ Penulisan Ulang yang Benar**:
```
Ketika drawdown P&L Amount melebihi 50% dari Peak %, ambil profit parsial
```

**Pelajaran Kunci**:
- ✅ Lakukan: Gunakan nama field bahasa alami (P&L Amount, Peak %)
- ❌ Jangan: Gunakan nama field kode (unrealized_pnl, peak_pnl_pct)

---

#### Kesalahan 2: Kesalahpahaman Satuan

**❌ Contoh Salah**:
```
Ambil profit ketika P&L melebihi 5%
```

**Alasan Kesalahan**:
- "P&L" ambigu: "P&L %" atau "P&L Amount"?
- Apakah 5% return dengan leverage atau true ROI?

**✅ Penulisan Ulang yang Benar**:
```
Opsi 1: Ketika P&L % melebihi +5%, ambil profit parsial
Opsi 2: Ketika True ROI (P&L Amount/Margin) melebihi 10%, ambil profit parsial
```

**Pelajaran Kunci**:
- ✅ Lakukan: Tentukan field dan satuan dengan jelas
- ❌ Jangan: Gunakan ekspresi ambigu

---

#### Kesalahan 3: Formula Perhitungan Salah

**❌ Contoh Salah**:
```
True ROI = P&L % / Leverage
```

**Alasan Kesalahan**:
- Formula salah, P&L % sudah termasuk leverage
- Harus menggunakan P&L Amount dibagi Margin

**✅ Penulisan Ulang yang Benar**:
```
True ROI = P&L Amount / Margin × 100%
```

**Pelajaran Kunci**:
- ✅ Lakukan: Gunakan logika perhitungan yang benar
- ❌ Jangan: Bingungkan field dengan/tanpa leverage

---

#### Kesalahan 4: Kesalahan Format JSON

**❌ Contoh Salah**:
```
Tambahkan penjelasan bahasa Cina yang detail dalam JSON untuk membantu saya memahami alasan keputusan
```

**Alasan Kesalahan**:
- Mengharuskan AI menambahkan deskripsi bahasa Cina dalam JSON merusak format
- JSON harus mematuhi persyaratan format secara ketat

**✅ Penulisan Ulang yang Benar**:
```
Field reasoning tetap singkat (10-20 karakter), gunakan kata kunci untuk meringkas alasan keputusan
```

**Pelajaran Kunci**:
- ✅ Lakukan: Gunakan field reasoning, tetap singkat
- ❌ Jangan: Mengharuskan deskripsi panjang dalam JSON

---

#### Kesalahan 5: Menggunakan Kata Kunci yang Direservasi

**❌ Contoh Salah**:
```
Gunakan tag <reasoning> dalam analisis Anda untuk mengatur pemikiran
```

**Alasan Kesalahan**:
- `<reasoning>` adalah tag XML yang direservasi sistem
- Pengguna tidak boleh menggunakan tag ini dalam Prompt

**✅ Penulisan Ulang yang Benar**:
```
Ketika menganalisis pasar, pertama evaluasi tren, lalu konfirmasi indikator, akhirnya buat keputusan
```

**Pelajaran Kunci**:
- ✅ Lakukan: Bahasa alami untuk mendeskripsikan proses analisis
- ❌ Jangan: Gunakan tag XML yang direservasi sistem

---

#### Kesalahan 6: Mencoba Override Batasan Keras

**❌ Contoh Salah**:
```
Rasio risk-reward dapat diturunkan secara tepat, 2:1 juga dapat diterima
```

**Alasan Kesalahan**:
- Sistem menegakkan rasio risk-reward ≥ 1:3
- Pengguna tidak dapat override batasan ini dalam Mode 1 & 2

**✅ Penulisan Ulang yang Benar**:
```
Ikuti secara ketat rasio risk-reward ≥ 1:3, kejar 1:4 atau 1:5 yang lebih tinggi
```

**Pelajaran Kunci**:
- ✅ Lakukan: Ikuti atau perkuat batasan keras
- ❌ Jangan: Coba longgarkan batasan keras (kecuali Mode 3)

---

#### Kesalahan 7: Kontradiksi Logis

**❌ Contoh Salah**:
```
Gunakan strategi konservatif tetapi trading sering untuk menangkap setiap pergerakan
```

**Alasan Kesalahan**:
- Strategi konservatif dan trading sering kontradiktif
- Trading sering meningkatkan biaya dan volatilitas, mengurangi Sharpe Ratio

**✅ Penulisan Ulang yang Benar**:
```
Gunakan strategi konservatif, hanya masuk pada peluang kepastian tinggi, sebagian besar amati
```

**Pelajaran Kunci**:
- ✅ Lakukan: Pastikan konsistensi logika strategi internal
- ❌ Jangan: Secara bersamaan mengharuskan tujuan yang kontradiktif

---

#### Kesalahan 8: Kecenderungan Overtrading

**❌ Contoh Salah**:
```
Cari peluang trading setiap siklus, tidak bisa menyia-nyiakan pergerakan pasar apa pun
```

**Alasan Kesalahan**:
- Overtrading meningkatkan erosi biaya
- Mengurangi Sharpe Ratio, melanggar prinsip trading kuantitatif

**✅ Penulisan Ulang yang Benar**:
```
Hanya masuk pada sinyal kuat, sebagian besar siklus harus menunggu atau hold
Kontrol frekuensi trading pada 0.1-0.2 trade/jam (2-4 trade/hari)
```

**Pelajaran Kunci**:
- ✅ Lakukan: Tekankan kualitas di atas kuantitas
- ❌ Jangan: Mengharuskan trading sering

---

#### Kesalahan 9: Mengabaikan Status Sistem

**❌ Contoh Salah**:
```
(Prompt sama sekali tidak menyebutkan Sharpe Ratio)
```

**Alasan Kesalahan**:
- Sharpe Ratio adalah metrik performa inti
- Mengabaikannya mencegah AI menyesuaikan strategi sendiri

**✅ Penulisan Ulang yang Benar**:
```
Sesuaikan strategi berdasarkan Sharpe Ratio:
- Sharpe < -0.5: Berhenti trading, amati setidaknya 18 menit
- Sharpe -0.5~0: Hanya trading dengan keyakinan >80
- Sharpe 0~0.7: Pertahankan strategi saat ini
- Sharpe > 0.7: Dapat meningkatkan posisi secara moderat
```

**Pelajaran Kunci**:
- ✅ Lakukan: Manfaatkan Sharpe Ratio untuk evolusi diri
- ❌ Jangan: Abaikan umpan balik performa yang disediakan sistem

---

#### Kesalahan 10: Kesalahan Konfigurasi Mode

**❌ Contoh Salah**:
```
Tetapkan override_base_prompt = true
Tetapi Prompt kustom tidak menyertakan batasan keras dan format output
```

**Alasan Kesalahan**:
- Mode 3 sepenuhnya mengoverride default sistem
- Batasan keras yang hilang menyebabkan kegagalan validasi keputusan

**✅ Penulisan Ulang yang Benar**:
```
Jika menggunakan Mode 3, harus menyertakan dalam Prompt kustom:
1. Semua batasan keras (rasio risk-reward, jumlah posisi, leverage, dll.)
2. Persyaratan format output lengkap (tag XML + format JSON)
```

**Pelajaran Kunci**:
- ✅ Lakukan: Pemula dan menengah menggunakan Mode 1 atau 2
- ❌ Jangan: Gunakan Mode 3 tanpa memahami mekanisme sistem

---

### Praktik Terbaik Validasi Aliran Data

#### Langkah Validasi

**Langkah 1: Lihat Output Aktual**
```bash
# Lihat log sistem, temukan Prompt aktual yang dikirim ke AI
docker logs nofx-trader | grep "User Prompt"
```

**Langkah 2: Konfirmasi Field Ada**
Periksa apakah field yang ingin Anda referensikan ada dalam output aktual:
```
✅ Ada: "P&L Amount +59.50 USDT" → Dapat mereferensikan "P&L Amount"
❌ Tidak ada: Tidak melihat "KDJ" → Tidak dapat mereferensikan indikator KDJ
```

**Langkah 3: Cocokkan Label Bahasa Alami**
```
Output: "P&L +2.38% | P&L Amount +59.50 USDT | Peak % 5.00%"

✅ Referensi benar: "P&L %", "P&L Amount", "Peak %"
❌ Referensi salah: "pnl_pct", "unrealized_pnl", "peak_pnl"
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

#### Prinsip 2: Persis Cocok dengan Output Kode

**Output Kode** (engine.go:387-390):
```
P&L +2.38% | P&L Amount +59.50 USDT | Peak % 5.00%
```

**Referensi Prompt**:
```
✅ Benar: "Jika drawdown P&L Amount melebihi 50% dari Peak %..."
❌ Salah: "Jika drawdown unrealized_pnl melebihi 50% dari peak_pnl_pct..."
```

---

### Pertimbangan Kompatibilitas Sistem Open Source

#### Penilaian Dampak Modifikasi

**Dampak Rendah (Aman)**:
- ✅ Modifikasi konten template resmi
- ✅ Tambahkan strategi kustom (Mode 2)
- ✅ Sesuaikan parameter kondisi entry

**Dampak Sedang (Hati-hati)**:
- ⚠️ Modifikasi metode referensi field
- ⚠️ Modifikasi formula perhitungan

**Dampak Tinggi (Berbahaya)**:
- ❌ Override batasan keras sepenuhnya (Mode 3)
- ❌ Modifikasi persyaratan format output

#### Praktik Terbaik

**1. Penambahan Inkremental Di Atas Modifikasi**
- ✅ Tambahkan aturan baru di atas strategi yang ada
- ⚠️ Modifikasi logika inti

**2. Kompatibilitas Mundur**
- Jika sistem menambahkan field baru, Prompt lama tetap berfungsi
- Prompt baru dapat memanfaatkan field baru

**3. Sediakan Panduan Migrasi**
- Untuk perubahan breaking, sediakan instruksi migrasi yang detail

---

## 🎓 Topik Lanjutan

### Mode 3: Kustomisasi Lengkap

⚠️ **Peringatan**: Mode ini hanya cocok untuk pengguna lanjutan yang sepenuhnya memahami mekanisme sistem

#### Kasus Penggunaan
- Perlu filosofi trading yang sepenuhnya berbeda
- Perlu aturan kontrol risiko kustom
- Perlu format output khusus

#### Konten yang Harus Disertakan

Prompt kustom Anda harus menyertakan:

1. **Deskripsi Strategi Inti**
2. **Semua Batasan Keras** (rasio risk-reward, jumlah posisi, ukuran posisi, batas leverage, dll.)
3. **Persyaratan Format Output** (tag XML + format JSON)

#### Kerangka Template Lengkap

```
[Strategi Inti Anda]

# Batasan Keras
1. Rasio risk-reward ≥ 1:3
2. Maksimum 3 posisi
3. Posisi tunggal: Altcoin 0.8-1.5x ekuitas, BTC/ETH 5-10x ekuitas
4. Leverage: Altcoin ≤5x, BTC/ETH ≤20x
5. Penggunaan margin ≤ 90%
6. Pembukaan minimum: Umum ≥12U, BTC/ETH ≥60U

# Format Output
Gunakan tag <reasoning> dan <decision>:

<reasoning>
Analisis chain of thought
</reasoning>

<decision>
```json
[{objek keputusan}]
```
</decision>
```

#### Checklist Verifikasi

- [ ] Menyertakan semua batasan keras
- [ ] Mendefinisikan format output (XML + JSON)
- [ ] Logika strategi lengkap dan konsisten
- [ ] Diuji secara menyeluruh

---

### Panduan Debugging

#### Masalah 1: Kesalahan Format Output AI

**Gejala**: Kesalahan sistem "JSON parsing failed"

**Langkah Investigasi**:
1. Lihat output mentah AI dalam log
   ```bash
   docker logs nofx-trader | tail -100
   ```
2. Periksa apakah tag XML `<reasoning>` dan `<decision>` digunakan
3. Periksa apakah format JSON benar

**Penyebab Umum**:
- AI tidak menggunakan tag `<decision>`
- JSON berisi komentar bahasa Cina
- Angka JSON menyertakan pemisah ribuan (seperti 98,000)
- JSON menggunakan simbol rentang (seperti "2000~3000")

**Solusi**:
- Secara eksplisit mengharuskan tag XML dalam Prompt
- Tekankan JSON harus mematuhi format secara ketat (tanpa komentar, tanpa pemisah ribuan)
- Referensi [Spesifikasi Format Output JSON](#spesifikasi-format-output-json)

---

#### Masalah 2: Keputusan Ditolak

**Gejala**: Kesalahan sistem "Decision validation failed"

**Langkah Investigasi**:
1. Lihat pesan kesalahan validasi spesifik
   ```bash
   docker logs nofx-trader | grep "Validation failed"
   ```
2. Periksa apakah batasan keras dilanggar

**Penyebab Umum**:
- Rasio risk-reward < 1:3
- Leverage melebihi batas (Altcoin >5x, BTC/ETH >20x)
- Ukuran posisi di luar rentang
- Jumlah pembukaan terlalu kecil (<12 USDT atau BTC/ETH <60 USDT)

**Solusi**:
- Tekankan persyaratan batasan keras dalam Prompt
- Tambahkan logika pemeriksaan diri:
  ```
  Sebelum mengoutput keputusan, periksa diri:
  - Apakah rasio risk-reward ≥ 1:3?
  - Apakah leverage dalam batas?
  - Apakah ukuran posisi memenuhi persyaratan?
  ```

---

#### Masalah 3: Keputusan AI Tidak Memenuhi Harapan

**Gejala**: Keputusan AI tidak sesuai dengan harapan Anda

**Langkah Investigasi**:
1. Lihat analisis chain of thought AI (reasoning)
   ```bash
   docker logs nofx-trader | grep -A 20 "<reasoning>"
   ```
2. Periksa ambiguitas dalam Prompt
3. Periksa apakah data pasar memenuhi kondisi entry Anda

**Saran Optimasi**:
- **Gunakan Indikator Kuantitatif yang Lebih Spesifik**
  ```
  ❌ Samar: "Ketika pasar memiliki peluang long"
  ✅ Spesifik: "Ketika MACD golden cross dan RSI < 70 dan lonjakan volume > 20%"
  ```

- **Hindari Ekspresi Samar**
  ```
  ❌ Hindari: "merasa", "mungkin", "kemungkinan"
  ✅ Gunakan: "ketika...", "jika...maka...", "harus..."
  ```

- **Tambahkan Ambang Batas Numerik Spesifik**
  ```
  ❌ Samar: "Harga naik signifikan"
  ✅ Spesifik: "Harga naik >3% dalam 15 menit"
  ```

- **Periksa Konsistensi Logika**
  ```
  Kondisi entry dan exit harus sesuai
  Jika entry berdasarkan MACD golden cross, exit dapat menggunakan MACD death cross
  ```

---

## 📞 Dapatkan Bantuan

### Sumber Daya Resmi

- **GitHub Issues**: https://github.com/NoFxAiOS/nofx/issues
- **Dokumentasi Resmi**: Lihat README proyek
- **Diskusi Komunitas**: GitHub Discussions

### Template Pertanyaan

Saat mengalami masalah, harap berikan informasi berikut:

```
Deskripsi Masalah: [Jelaskan masalah secara singkat]

Metode Penggunaan: [Metode 1/2/3]

Konten Prompt:
```
[Tempel konten Prompt Anda]
```

Log Kesalahan:
```
[Tempel log kesalahan yang relevan]
```

Perilaku yang Diharapkan: [Apa yang Anda harapkan]

Perilaku Aktual: [Apa yang sebenarnya terjadi]
```

---

## 📝 Changelog

### v1.0 (2025-01-09)
- Rilis awal
- Dokumentasi referensi field lengkap
- Tiga template strategi (Konservatif/Seimbang/Agresif)
- Checklist kualitas dan kasus kesalahan umum
- Topik lanjutan dan panduan debugging

---

**Versi Dokumen**: v1.0
**Terakhir Diperbarui**: 2025-01-09
**Maintainer**: Nofx Team CoderMageFox

---

*Catatan Penerjemah: Dokumen ini adalah terjemahan dari `prompt-guide.md`. Untuk pembaruan di masa mendatang, harap perbarui kedua dokumen secara bersamaan.*
