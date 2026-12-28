# Panduan Setup Agent Wallet Hyperliquid

Panduan ini menjelaskan cara membuat dan mengonfigurasi Agent Wallet untuk trading yang aman di Hyperliquid.

## Mengapa Menggunakan Agent Wallet?

- ✅ **Lebih Aman**: Tidak pernah mengekspos private key wallet utama Anda
- ✅ **Akses Terbatas**: Agent hanya memiliki permission trading
- ✅ **Dapat Dicabut**: Dapat dinonaktifkan kapan saja dari interface Hyperliquid
- ✅ **Dana Terpisah**: Jaga kepemilikan utama tetap aman

## Prasyarat

- Wallet dengan dana di Hyperliquid
- Akses ke [Hyperliquid](https://app.hyperliquid.xyz/join/AITRADING)

## Langkah 1: Hubungkan Wallet Utama Anda

1. Kunjungi [Hyperliquid](https://app.hyperliquid.xyz/join/AITRADING)
2. Klik **Connect Wallet** (pojok kanan atas)
3. Pilih MetaMask, WalletConnect, atau wallet Web3 lainnya
4. Setujui koneksi

## Langkah 2: Buat Agent Wallet

1. Klik alamat wallet Anda (pojok kanan atas)
2. Buka **Settings** → **API & Agents**
3. Atau kunjungi langsung: [https://app.hyperliquid.xyz/agents](https://app.hyperliquid.xyz/agents)
4. Klik **Create Agent** atau **Add Agent**
5. Sistem menghasilkan agent wallet baru secara otomatis

## Langkah 3: Simpan Kredensial Agent

Setelah pembuatan, segera simpan ini:

- **Agent Wallet Address**: `0x...` (dimulai dengan 0x)
- **Agent Private Key**: Hanya ditampilkan sekali!

⚠️ **Penting**: Private key hanya ditampilkan sekali. Simpan dengan aman!

## Langkah 4: Konfigurasi di NOFX

Tambahkan agent wallet Anda melalui interface web NOFX:

1. Buka dashboard NOFX (http://localhost:3000)
2. Buka **Exchange Configuration**
3. Aktifkan **Hyperliquid**
4. Masukkan:
   - **Wallet Address**: Alamat wallet utama Anda (dengan `0x`)
   - **Private Key**: Agent private key (hapus prefix `0x`)
5. Simpan konfigurasi

## Detail Agent Wallet

| Field | Deskripsi | Contoh |
|-------|-------------|---------|
| Main Wallet | Wallet terhubung Anda (menyimpan dana) | `0xABC123...` |
| Agent Wallet | Sub-wallet untuk trading | `0xDEF456...` |
| Private Key | Hanya diperlukan untuk NOFX | `abc123...` (tanpa 0x) |

## Mengelola Agent Anda

### Cabut Akses Agent

1. Buka [Hyperliquid Agents](https://app.hyperliquid.xyz/agents)
2. Temukan agent Anda di daftar
3. Klik **Revoke** atau **Delete**

### Buat Beberapa Agent

Anda dapat membuat beberapa agent untuk tujuan berbeda:
- Satu untuk NOFX
- Satu untuk trading bot lainnya
- Satu untuk akses API manual

## Praktik Keamanan Terbaik

- Gunakan agent wallet alih-alih private key wallet utama
- Simpan agent private key dengan aman
- Cabut agent yang tidak digunakan
- Pantau aktivitas agent secara rutin
- Jaga dana wallet utama terpisah dari dana trading

## Troubleshooting

| Masalah | Solusi |
|-------|----------|
| Agent tidak bekerja | Periksa apakah agent masih aktif di pengaturan Hyperliquid |
| Invalid signature | Pastikan private key tidak memiliki prefix `0x` |
| Insufficient funds | Transfer dana ke akun Hyperliquid Anda |
| Connection error | Periksa pengaturan jaringan (mainnet vs testnet) |
