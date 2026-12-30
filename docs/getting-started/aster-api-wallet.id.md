# Panduan Pengaturan API Wallet Aster DEX

Panduan ini menjelaskan cara membuat dan mengonfigurasi API Wallet untuk trading aman di Aster DEX.

## Mengapa Menggunakan API Wallet?

- ✅ **API kompatibel Binance**: Mudah bermigrasi dari Binance
- ✅ **Dompet Trading Terpisah**: Keamanan lebih baik
- ✅ **Akses Dapat Dicabut**: Dapat dinonaktifkan kapan saja
- ✅ **Biaya Lebih Rendah**: Biaya trading yang kompetitif

## Prasyarat

- Dompet Web3 (MetaMask, WalletConnect, dll.)
- Dana di jaringan EVM yang didukung (Ethereum, BSC, Polygon, dll.)

## Langkah 1: Daftar di Aster DEX

1. Kunjungi [Aster DEX](https://www.asterdex.com/en/referral/fdfc0e) (gunakan tautan referral untuk diskon biaya)
2. Hubungkan dompet Web3 Anda
3. Selesaikan verifikasi yang diperlukan

## Langkah 2: Buat API Wallet

1. Buka [Aster API Wallet](https://www.asterdex.com/en/api-wallet)
2. Hubungkan dompet utama Anda
3. Klik **Create API Wallet**
4. Setujui transaksi di dompet Anda

## Langkah 3: Simpan Kredensial API Wallet

Setelah dibuat, simpan ini **segera**:

| Field | Deskripsi |
|-------|-----------|
| **User Address** | Alamat dompet utama Anda |
| **Signer Address** | Alamat API wallet |
| **Private Key** | Kunci privat API wallet |

⚠️ **Penting**: Kunci privat hanya ditampilkan sekali! Simpan dengan aman.

## Langkah 4: Konfigurasi di NOFX

Tambahkan API wallet Anda melalui antarmuka web NOFX:

1. Buka dasbor NOFX (http://localhost:3000)
2. Buka **Exchange Configuration**
3. Aktifkan **Aster DEX**
4. Masukkan:
   - **User**: Alamat dompet utama Anda (dengan `0x`)
   - **Signer**: Alamat API wallet (dengan `0x`)
   - **Private Key**: Kunci privat API wallet (hapus awalan `0x`)
5. Simpan konfigurasi

## Contoh Konfigurasi

```
User:        0xYOUR_MAIN_WALLET_ADDRESS
Signer:      0xYOUR_API_WALLET_SIGNER_ADDRESS
Private Key: your_api_wallet_private_key_without_0x
```

## Danai Akun Anda

1. Setor aset yang didukung ke Aster DEX
2. Transfer ke akun trading Anda
3. API wallet akan berdagang menggunakan dana ini

## Mengelola API Wallet Anda

### Cabut Akses

1. Buka [Aster API Wallet](https://www.asterdex.com/en/api-wallet)
2. Temukan API wallet Anda
3. Klik **Revoke** atau **Delete**

### Buat API Wallet Baru

Anda dapat membuat beberapa API wallet:
- Hapus dompet lama terlebih dahulu (disarankan)
- Atau buat dompet tambahan untuk keperluan berbeda

## Praktik Keamanan Terbaik

- Jangan pernah membagikan kunci privat API wallet Anda
- Simpan kredensial di pengelola kata sandi yang aman
- Cabut akses saat tidak digunakan
- Gunakan dompet terpisah untuk aplikasi berbeda
- Pantau aktivitas API wallet secara berkala

## Pemecahan Masalah

| Masalah | Solusi |
|---------|--------|
| Autentikasi gagal | Pastikan User, Signer, dan Private Key benar |
| Tanda tangan tidak valid | Pastikan kunci privat tidak memiliki awalan `0x` |
| Saldo tidak cukup | Setor dana ke Aster DEX |
| API wallet tidak ditemukan | Buat API wallet baru di asterdex.com |

## Jaringan yang Didukung

Aster DEX mendukung beberapa jaringan EVM:
- Ethereum Mainnet
- BNB Smart Chain (BSC)
- Polygon
- Dan lainnya...

Pilih jaringan pilihan Anda saat menyetor dana.
