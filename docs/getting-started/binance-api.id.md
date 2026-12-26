# Panduan Setup API Binance

Panduan ini menjelaskan cara membuat dan mengonfigurasi API key Binance untuk digunakan dengan NOFX.

## Buat API Key

1. Login ke [akun Binance](https://www.binance.com) Anda
2. Buka **Account** → **API Management**
3. Klik **Create API**
4. Pilih tipe API key **System Generated**
5. Selesaikan verifikasi 2FA
6. Beri nama API key Anda (contoh: "NOFX Trading")

## Konfigurasi Permission API

Aktifkan permission berikut:

- ✅ **Enable Reading** - Wajib
- ✅ **Enable Futures** - Diperlukan untuk trading
- ❌ **Enable Withdrawals** - Biarkan nonaktif untuk keamanan

## IP Whitelist (Direkomendasikan)

Untuk keamanan yang lebih baik:

1. Klik **Edit restrictions**
2. Pilih **Restrict access to trusted IPs only**
3. Tambahkan alamat IP server Anda
4. Simpan perubahan

## Simpan Key Anda

Setelah pembuatan, Anda akan melihat:
- **API Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- **Secret Key**: `xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **Penting**: Simpan Secret Key segera - hanya ditampilkan sekali!

## Konfigurasi di NOFX

Tambahkan kredensial API Anda melalui interface web NOFX:

1. Buka dashboard NOFX (http://localhost:3000)
2. Buka **Exchange Configuration**
3. Aktifkan **Binance**
4. Masukkan API Key dan Secret Key Anda
5. Simpan konfigurasi

## Troubleshooting

| Error | Solusi |
|-------|----------|
| `Invalid API-key` | Periksa apakah API key sudah benar |
| `Signature verification failed` | Periksa apakah Secret key sudah benar |
| `IP not whitelisted` | Tambahkan IP Anda ke whitelist atau nonaktifkan restriksi IP |
| `Futures not enabled` | Aktifkan permission Futures di pengaturan API |

## Praktik Keamanan Terbaik

- Jangan pernah membagikan API key Anda
- Gunakan IP whitelisting
- Jangan aktifkan permission withdrawal
- Buat API key terpisah untuk aplikasi yang berbeda
- Rutin rotasi API key Anda
