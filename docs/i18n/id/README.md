<p align="center">
  <img src="../../../docs/assets/nofx-banner.svg" alt="nofx — Kecerdasan yang bertrading. Sistem trading terbuka yang Anda jalankan sendiri." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#jalankan-secara-lokal">Mulai</a> ·
  <a href="#dokumentasi">Dokumentasi</a> ·
  <a href="#komunitas">Komunitas</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="Bintang GitHub"></a>
  <a href="../../../LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="Lisensi: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="Komunitas Telegram"></a>
</p>

<p align="center">
  <a href="../../../README.md">English</a> ·
  <a href="../zh-CN/README.md">中文</a> ·
  <a href="../ja/README.md">日本語</a> ·
  <a href="../ko/README.md">한국어</a> ·
  <a href="../ru/README.md">Русский</a> ·
  <a href="../uk/README.md">Українська</a> ·
  <a href="../vi/README.md">Tiếng Việt</a> ·
  <a href="./README.md">Bahasa Indonesia</a>
</p>

NOFX adalah sistem trading sumber terbuka yang Anda jalankan di mesin Anda sendiri. Gunakan **Frontier** untuk mengerjakan sebuah trade bersama AI, membandingkan titik entry pada grafik, dan menyetujui order sendiri. Gunakan **Autopilot** untuk menjalankan strategi secara berkelanjutan. Keduanya menggunakan model dan akun exchange yang Anda konfigurasikan.

Dibangun dengan [Vergex](https://vergex.trade). Akses AI dan data melalui [Claw402](https://claw402.ai).

## Jalankan secara lokal

**Instalasi satu baris — Linux / macOS**

Instal dan mulai Docker dengan Compose, lalu jalankan:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Buka **http://127.0.0.1:3000** di browser desktop Anda.

Installer menghasilkan kunci environment yang belum ada dan memulai NOFX menggunakan image Docker yang telah diterbitkan. Tidak diperlukan penyiapan Go atau Node.js. Lanjutkan dengan [sesi pertama Anda](#sesi-pertama-anda), atau lihat [build dari source dan opsi lainnya](#build-dari-source-dan-opsi-lainnya).

## Frontier

Sebuah grafik, percakapan, dan trade yang dapat Anda periksa sebelum menempatkannya.

1. **Pilih pasar.** Jelajahi instrumen dengan volume tertinggi, cari simbol native exchange, atau gunakan daftar Binance AI500. Pasar yang terhubung dengan saham muncul di venue yang mendukungnya.
2. **Bandingkan cara entry.** Minta rencana market, limit, ladder berbobot, dan TWAP. Lihat harga entry, stop loss, target, leverage, nilai posisi, dan estimasi margin secara bersamaan.
3. **Tinjau dan trading.** Pilih rencana untuk memfokuskan grafik. Tinjau akun dan detail order saat ini, lalu setujui eksekusi secara eksplisit.
4. **Kelola posisi.** Periksa posisi live dan order exchange di bawah grafik, dengan kontrol untuk entry manual dan penutupan posisi.

Frontier mendukung **Binance USDT perpetuals, Hyperliquid, OKX, dan Bitget**. Anda dapat menjelajahi pasar publik sebelum menghubungkan akun eksekusi; trading memerlukan akun yang sesuai. Menghasilkan rencana tidak mengirimkan order.

| Entry | Cara kerjanya |
| :---- | :----------- |
| **Market** | Entry pada harga pasar yang tersedia setelah persetujuan; entry yang ditampilkan adalah estimasi. |
| **Limit** | Mengirimkan entry pada harga yang dipilih. |
| **Ladder** | Membagi posisi ke beberapa level harga berbobot. |
| **TWAP** | Melepaskan rangkaian order terbatas dari waktu ke waktu, dalam batas harga yang disetujui. |

Order limit dan potongan terjadwal mungkin tetap tidak terisi. [Detail eksekusi dan pemulihan](../../../docs/features/trade-planning.md).

## Autopilot

Untuk strategi yang ingin Anda jalankan secara berkelanjutan, konfigurasikan trader dengan model, akun exchange, dan strategi. Autopilot membaca pasar, mengambil keputusan, dan merutekan order melalui runtime exchange NOFX. Dashboard menampilkan posisi, performa, dan riwayat keputusan.

**Frontier memerlukan persetujuan untuk setiap trade. Autopilot dapat menempatkan trade selama berjalan.** Memulai atau menghentikan Autopilot adalah tindakan terpisah.

| Workspace | Yang Anda lakukan di sana |
| :-------- | :---------------- |
| **Config** | Menghubungkan model, mendanai dompet AI, dan mengelola akun trading. |
| **Frontier** | Menjelajahi pasar, membandingkan rencana entry, dan menempatkan order yang telah ditinjau. |
| **Dashboard** | Mengikuti trader yang berjalan, posisi, dan riwayat keputusan Anda. |
| **Strategy** | Mengonfigurasikan pemilihan pasar, indikator, sizing, dan instruksi trading. |
| **Leaderboard** | Membandingkan performa trader yang diterbitkan. |

## Sesi pertama Anda

1. **Buat akun lokal Anda.** Masuk ke instance yang baru saja Anda mulai.
2. **Siapkan AI di Config.** Pilih model. Dengan Claw402, buat atau impor dompet biaya AI, simpan private key-nya, dan danai alamatnya dengan **USDC di Base**. Saldo ini membayar permintaan model dan data berbayar.
3. **Tambahkan akun trading.** Hubungkan exchange yang ingin Anda gunakan. Periksa ekuitas akun dan saldo tersedianya. Dana trading tetap terpisah dari dompet biaya AI Anda.
4. **Buka Frontier.** Pilih exchange, akun, dan pasar. Hasilkan rencana, bandingkan pada grafik, dan tinjau order saat Anda siap.

Untuk trading berkelanjutan, konfigurasikan dan mulai Autopilot secara terpisah.

### Memperbarui instalasi berbasis installer

Setelah menghentikan trader Autopilot yang aktif dan meninjau eksekusi Frontier yang sedang berjalan, jalankan perintah ini dari direktori instalasi Anda (secara default `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

Pertahankan `.env` dan direktori `data/` saat upgrade; keduanya berisi konfigurasi, materi enkripsi, dan state aplikasi yang tersimpan.

Setelah restart, periksa posisi dan order di exchange dan rekonsiliasi eksekusi apa pun yang ditandai memerlukan perhatian sebelum menempatkan trade lain. Menghentikan proses tidak menutup posisinya.

## Build dari source dan opsi lainnya

<details>
<summary>Developer: build dan perbarui dari source</summary>

Gunakan opsi ini saat mengembangkan NOFX atau menguji perubahan source sebelum image yang diterbitkan diperbarui. Instal Git dan Docker dengan Compose, lalu mulai Docker:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

Skrip startup membuat `.env` saat diperlukan dan menghasilkan kunci enkripsi yang belum ada. Jika Anda clone tanpa submodule, jalankan `git submodule update --init web/vendor/charting` sebelum build. Aset grafik TradingView tunduk pada lisensi yang berlaku; lihat [catatan integrasi grafik](../../../docs/features/trade-planning.md#harness-chart-and-plugins).

Untuk memperbarui instalasi source, hentikan trader Autopilot yang aktif dan tinjau eksekusi Frontier yang sedang berjalan, lalu:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows, Railway, dan deployment jarak jauh</summary>

**Windows**

Gunakan Docker Desktop dan environment Bash seperti WSL2, lalu jalankan installer satu baris di atas.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**Deployment jarak jauh**

Semua konfigurasi Compose (source, production, dan stable) mengikat frontend dan API ke `127.0.0.1` secara default. Untuk akses jarak jauh, gunakan tunnel SSH (`ssh -N -L 3000:127.0.0.1:3000 user@your-server`, lalu buka `http://127.0.0.1:3000`) atau reverse proxy HTTPS terautentikasi. Untuk HTTPS dengan sertifikat otomatis, tambahkan overlay `docker-compose.https.yml` (lihat [Akses jarak jauh, HTTPS, dan penyiapan pertama](../../../docs/getting-started/https.md)). Membuat akun pertama (owner) memerlukan token penyiapan yang dicetak di log server (`docker compose logs nofx | grep "Setup token"`) atau `NOFX_SETUP_TOKEN` yang Anda konfigurasikan, sehingga instance tidak dapat diklaim hanya dengan menjangkaunya.

Server Go native juga secara default menggunakan `127.0.0.1` (`NOFX_API_BIND_ADDRESS`). Docker secara eksplisit mendengarkan pada interface internalnya sehingga proxy frontend dapat menjangkaunya; `NOFX_BIND_ADDRESS` mengontrol port yang diterbitkan ke host secara independen.

**Pemberitahuan upgrade:** port yang sebelumnya diterbitkan mungkin menjadi loopback-only saat container dibuat ulang dengan konfigurasi Compose baru. Siapkan tunnel/proxy HTTPS Anda terlebih dahulu; jangan memulihkan HTTP plaintext publik hanya agar URL lama berfungsi. `NOFX_BIND_ADDRESS` adalah override eksplisit untuk deployment jaringan yang aman. TLS harus mencakup lalu lintas browser-ke-proxy; enkripsi field aplikasi (`TRANSPORT_ENCRYPTION`) tidak melindungi kata sandi login atau bearer token dan bukan pengganti HTTPS.

Header IP klien yang diteruskan diabaikan secara default. Jika menggunakan reverse proxy, atur `NOFX_TRUSTED_PROXIES` hanya ke IP/CIDR persisnya, dan buat proxy menimpa atau menambahkan alamat klien penghubung yang sebenarnya dengan benar. Jangan pernah mempercayai `0.0.0.0/0`, `::/0`, atau jaringan yang berisi klien yang tidak tepercaya. Tanpa pengaturan ini, pengguna di belakang proxy berbagi throttle login; autentikasi tetap berfungsi. Perubahan kata sandi (termasuk reset CLI) membatalkan sesi yang ada; masuk lagi setelahnya. Pencabutan logout disimpan di database dan bertahan melewati restart.

Upgrade keamanan ini memerlukan login web baru satu kali: token lama tanpa ID sesi unik ditolak, mencegah catatan logout lama di memori hilang dan sesi dihidupkan kembali saat restart. Akun, kata sandi, dan catatan trading dipertahankan.

</details>

<details>
<summary>Pengembangan tanpa Docker</summary>

Gunakan versi Go yang ditentukan dalam [go.mod](../../../go.mod), Node.js 24 sebagaimana digunakan oleh build Docker frontend, dan TA-Lib. Inisialisasi submodule charting sebelum memulai frontend. Konfigurasikan environment menggunakan [.env.example](../../../.env.example).

```bash
# Backend
go build -o nofx .
./nofx

# Frontend, di terminal kedua
cd web
npm ci
npm run dev
```

</details>

## Model dan data

Frontier dan Autopilot menggunakan kembali model yang dikonfigurasikan di NOFX. [Claw402](https://claw402.ai) menyediakan akses ke beberapa model dengan penyelesaian penggunaan dalam USDC di Base; pilih model di Config dan ganti di workspace.

Harga dan candle exchange berasal dari venue yang dipilih. AI500 dan analitik holder yang didukung menggunakan rute Claw402 berbayar. Ketersediaan data bergantung pada pasar dan penyedia: dataset holder Hyperliquid bukan pengganti data Binance, OKX, atau Bitget. Stream aktivitas menampilkan pembacaan data dan progres perencanaan.

Biaya AI, biaya data berbayar, dan dana trading exchange terpisah. Permintaan model dapat menimbulkan biaya bahkan saat tidak ada trade yang ditempatkan.

## Exchange

Frontier saat ini mengekspos Binance, Hyperliquid, OKX, dan Bitget. Runtime NOFX yang lebih luas juga mencakup Bybit, Gate, KuCoin, Aster, dan Lighter. Produk, jenis order, dan izin akun yang tersedia bergantung pada exchange.

Link di bawah adalah link pendaftaran partner yang mendukung pengembangan. Penawaran biaya ditetapkan oleh masing-masing exchange.

| Exchange | Status | Link partner |
| :---- | :----: | :---- |
| <img src="../../../web/public/exchange-icons/binance.jpg" width="20" height="20" style="vertical-align: middle;"/> **Binance** | ✅ | [Daftar](https://www.binance.com/join?ref=NOFXENG) |
| <img src="../../../web/public/exchange-icons/bybit.png" width="20" height="20" style="vertical-align: middle;"/> **Bybit** | ✅ | [Daftar](https://partner.bybit.com/b/83856) |
| <img src="../../../web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX** | ✅ | [Daftar](https://www.okx.com/join/1865360) |
| <img src="../../../web/public/exchange-icons/hyperliquid.png" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** | ✅ | [Daftar](https://app.hyperliquid.xyz/join/AITRADING) |
| <img src="../../../web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget** | ✅ | [Daftar](https://www.bitget.com/referral/register?from=referral&clacCode=c8a43172) |
| <img src="../../../web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin** | ✅ | [Daftar](https://www.kucoin.com/r/broker/CXEV7XKK) |
| <img src="../../../web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate** | ✅ | [Daftar](https://www.gatenode.xyz/share/VQBGUAxY) |
| <img src="../../../web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster** | ✅ | [Daftar](https://www.asterdex.com/en/referral/fdfc0e) |
| <img src="../../../web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter** | ✅ | [Daftar](https://app.lighter.xyz/?referral=68151432) |

## Cara eksekusi bekerja

Rencana dan keputusan strategi menggunakan adapter exchange NOFX yang ada. Model tidak menerima private key dompet atau kredensial exchange dalam prompt-nya.

- **Order yang dapat ditinjau.** Frontier menampilkan detail akun, sizing, entry, dan exit sebelum persetujuan. Autopilot mengikuti strategi dan batas runtime yang dikonfigurasikannya.
- **Sizing yang sadar akun.** Frontier menggunakan leverage yang dipilih dan margin tersedia saat ini, dengan biaya eksekusi dicadangkan. Kuantitas, tick size, dan batas venue tetap berlaku.
- **Exit di sisi exchange.** Runtime menempatkan order stop-loss dan take-profit yang didukung saat fill teramati. Entry dan perlindungan tidak atomik; periksa exchange jika perlindungan gagal.
- **Rekonsiliasi order.** Hasil pengiriman yang tidak pasti diperiksa terhadap exchange, bukan dikirim ulang secara membabi buta. Eksekusi yang belum terselesaikan dapat menjeda entry lebih lanjut.
- **Konfigurasi lokal.** Kredensial exchange disimpan terenkripsi oleh server NOFX. Instalasi Anda juga menyimpan materi penandatanganan, jadi lindungi file dan cadangannya.

## Arsitektur

```text
Desktop browser
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Frontier planning         Autopilot
  Review and approval       Strategy loop
       └────────────┬────────────┘
              Shared execution
              Exchange adapters
                    │
             Your trading accounts

Models and paid data: NOFX provider clients · Claw402
Storage: local configuration, plans and execution records
```

<details>
<summary>Walkthrough antarmuka sebelumnya</summary>

Video ini menunjukkan versi antarmuka yang lebih lama. Navigasi dan desain visual telah berubah sejak saat itu.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Aset brand

- [Tanda logo — SVG](../../../web/public/icons/nofx-flow.svg)
- [Avatar GitHub — PNG, 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [Avatar GitHub — source SVG](../../../web/public/brand/nofx-avatar.svg)
- [Banner README — SVG](../../../docs/assets/nofx-banner.svg)

## Dokumentasi

| Panduan | Isi |
| :---- | :------- |
| [Frontier](../../../docs/features/trade-planning.md) | Perencanaan, eksekusi live, data, dan pemulihan |
| [Memulai](../../../docs/getting-started/README.md) | Panduan deployment dan API exchange |
| [Arsitektur](../../../docs/architecture/README.md) | Desain sistem dan indeks modul |
| [Modul strategi](../../../docs/architecture/STRATEGY_MODULE.md) | Pemilihan koin, prompt AI, dan eksekusi |
| [FAQ](../../../docs/guides/faq.en.md) | Pertanyaan umum |
| [Pemecahan masalah](../../../docs/guides/TROUBLESHOOTING.md) | Mendiagnosis masalah umum |

## Komunitas

[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Dashboard live](https://vergex.trade/explore)

## Kontribusi

Kode, dokumentasi, terjemahan, dan laporan bug semuanya diterima — lihat [Panduan Kontribusi](../../../CONTRIBUTING.md), [Kode Etik](../../../CODE_OF_CONDUCT.md), dan [Kebijakan Keamanan](../../../SECURITY.md).

NOFX melacak kontribusi yang bermakna dan bermaksud memberi penghargaan kepada kontributor seiring ekosistem bertumbuh. Issue prioritas memiliki bobot lebih tinggi.

| Kontribusi | Bobot |
| :---------------- | :----: |
| PR Issue yang Disematkan | ★★★★★★ |
| Kode (PR yang Di-merge) | ★★★★★ |
| Perbaikan Bug | ★★★★ |
| Ide Fitur | ★★★ |
| Laporan Bug | ★★ |
| Dokumentasi | ★★ |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Kontributor"/>
</a>

## Sponsor

<a href="https://github.com/pjl914335852-ux"><img src="https://github.com/pjl914335852-ux.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cat9999aaa"><img src="https://github.com/cat9999aaa.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/1733055465"><img src="https://github.com/1733055465.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/kolal2020"><img src="https://github.com/kolal2020.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/CyberFFarm"><img src="https://github.com/CyberFFarm.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/vip3001003"><img src="https://github.com/vip3001003.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/mrtluh"><img src="https://github.com/mrtluh.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cpcp1117-source"><img src="https://github.com/cpcp1117-source.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/match-007"><img src="https://github.com/match-007.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/leiwuhen1715"><img src="https://github.com/leiwuhen1715.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/SHAOXIA1991"><img src="https://github.com/SHAOXIA1991.png" width="50" height="50" style="border-radius:50%"/></a>

[Menjadi sponsor](https://github.com/sponsors/NoFxAiOS)

<br/>

Jika NOFX berguna bagi Anda, sebuah bintang membantu trader lain menemukannya.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## Lisensi

[AGPL-3.0](../../../LICENSE)

<sub>Trading otomatis melibatkan risiko yang substansial. Strategi berbasis AI bersifat eksperimental dan dapat merugi. Tentukan ukuran posisi dengan tepat, pahami setiap venue, dan jangan pernah trading dengan dana yang tidak sanggup Anda rugikan. [Penafian](../../../DISCLAIMER.md) lengkap.</sub>
