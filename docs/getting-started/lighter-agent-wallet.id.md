# Panduan Pengaturan Agent Wallet Lighter

Panduan ini menjelaskan cara membuat dan mengonfigurasi Agent Wallet untuk trading aman di Lighter.

## Mengapa Menggunakan Agent Wallet?

- ✅ **Lebih Aman**: Jangan pernah membuka kunci privat dompet utama Anda
- ✅ **Akses Terbatas**: Agen hanya memiliki izin trading
- ✅ **Dapat Dicabut**: Dapat dinonaktifkan kapan saja
- ✅ **Dana Terpisah**: Jaga aset utama tetap aman

## Prasyarat

- Dompet Web3 (MetaMask, WalletConnect, dll.)
- Akses ke [Lighter](https://lighter.xyz)

## Langkah 1: Hubungkan Dompet Utama Anda

1. Kunjungi [Lighter](https://lighter.xyz)
2. Klik **Connect Wallet**
3. Pilih MetaMask, WalletConnect, atau dompet Web3 lainnya
4. Setujui koneksi

## Langkah 2: Buat Agent Wallet

1. Buka **Settings** atau bagian **API**
2. Cari opsi **Agent Wallet** atau **Trading Wallet**
3. Klik **Create Agent** atau **Generate New Wallet**
4. Setujui transaksi jika diperlukan

## Langkah 3: Simpan Kredensial Agen

Setelah dibuat, simpan ini segera:

| Field | Deskripsi |
|-------|-----------|
| **Main Wallet Address** | Alamat dompet yang terhubung |
| **Agent Wallet Address** | Alamat agent wallet yang dihasilkan |
| **Agent Private Key** | Kunci privat untuk agent wallet |

⚠️ **Penting**: Kunci privat hanya ditampilkan sekali! Simpan dengan aman.

## Langkah 4: Konfigurasi di NOFX

Tambahkan agent wallet Anda melalui antarmuka web NOFX:

1. Buka dasbor NOFX (http://localhost:3000)
2. Buka **Exchange Configuration**
3. Aktifkan **Lighter**
4. Masukkan:
   - **Wallet Address**: Alamat dompet utama Anda (dengan `0x`)
   - **Private Key**: Kunci privat agen (hapus awalan `0x`)
5. Simpan konfigurasi

## Mengelola Agen Anda

### Cabut Akses Agen

1. Buka Lighter Settings
2. Temukan agen Anda di daftar
3. Klik **Revoke** atau **Delete**

### Danai Akun Anda

1. Setor aset yang didukung ke Lighter
2. Agent wallet akan berdagang menggunakan dana yang disetor

## Praktik Keamanan Terbaik

- Gunakan agent wallet alih-alih kunci privat dompet utama
- Simpan kunci privat agen dengan aman
- Cabut agen yang tidak digunakan
- Pantau aktivitas agen secara berkala
- Jauhkan dana dompet utama dari dana trading

## Pemecahan Masalah

| Masalah | Solusi |
|---------|--------|
| Agen tidak berfungsi | Periksa apakah agen masih aktif |
| Tanda tangan tidak valid | Pastikan kunci privat tidak memiliki awalan `0x` |
| Dana tidak cukup | Setor dana ke akun Lighter Anda |
| Kesalahan koneksi | Periksa pengaturan jaringan |
