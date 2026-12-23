<p align="center">
  <img src="../../../docs/assets/nofx-banner.svg" alt="nofx — Kecerdasan yang trading. Sistem trading terbuka yang Anda jalankan sendiri." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">Mulai</a> ·
  <a href="#documentation">Dokumentasi</a> ·
  <a href="#community">Komunitas</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="GitHub stars"></a>
  <a href="../../../LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="License: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="Telegram community"></a>
</p>

<p align="center">
  <a href="../../../README.md">English</a> ·
  <a href="../zh-CN/README.md">中文</a> ·
  <a href="../ja/README.md">日本語</a> ·
  <a href="../ko/README.md">한국어</a> ·
  <a href="../ru/README.md">Русский</a> ·
  <a href="../uk/README.md">Українська</a> ·
  <a href="../vi/README.md">Tiếng Việt</a> ·
  <strong>Indonesia</strong>
</p>

NOFX adalah sistem trading open-source yang Anda jalankan di mesin Anda sendiri. Gunakan **Frontier** untuk membahas trade dengan AI, membandingkan entri di chart dan menyetujui order sendiri. Gunakan **Autopilot** untuk menjalankan strategi terus-menerus. Keduanya memakai model dan akun exchange yang Anda konfigurasi.

Dibangun dengan [Vergex](https://vergex.trade). Akses AI dan data melalui [Claw402](https://claw402.ai).

## Jalankan lokal

**Instal satu baris — Linux / macOS**

Instal dan jalankan Docker dengan Compose, lalu jalankan:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

Buka **http://127.0.0.1:3000** di browser desktop Anda.

Installer membuat kunci environment yang hilang dan menjalankan NOFX memakai image Docker terpublikasi. Tanpa setup Go atau Node.js. Lanjut ke [sesi pertama Anda](#your-first-session), atau lihat [build sumber dan opsi lain](#source-builds-and-other-options).

## Frontier

Chart, percakapan dan trade yang bisa Anda inspeksi sebelum dipasang.

1. **Pilih pasar.** Jelajahi instrumen volume teratas, cari simbol exchange asli atau pakai daftar Binance AI500. Pasar terkait saham muncul bila didukung venue.
2. **Bandingkan cara masuk.** Minta rencana market, limit, ladder berbobot dan TWAP. Lihat harga masuk, stop loss, target, leverage, nilai posisi dan estimasi margin bersama-sama.
3. **Tinjau dan trading.** Pilih rencana untuk memusatkan chart. Tinjau akun saat ini dan detail order, lalu setujui eksekusi secara eksplisit.
4. **Kelola posisi.** Periksa posisi live dan order exchange di bawah chart, dengan kontrol untuk entri manual dan menutup posisi.

Frontier mendukung **perpetual USDT Binance, Hyperliquid, OKX dan Bitget**. Anda bisa menjelajahi pasar publik sebelum menghubungkan akun eksekusi; trading memerlukan akun yang cocok. Menghasilkan rencana tidak mengirim order.

| Entri | Cara kerja |
| :---- | :----------- |
| **Market** | Masuk di harga pasar tersedia setelah persetujuan; entri yang ditampilkan adalah estimasi. |
| **Limit** | Kirim entri di harga pilihan Anda. |
| **Ladder** | Bagi posisi di lintas level harga berbobot. |
| **TWAP** | Lepas urutan order terbatas sepanjang waktu, dalam batas harga yang disetujui. |

Order limit dan slice terjadwal bisa tetap tak terisi. [Detail eksekusi dan pemulihan](../../../docs/features/trade-planning.md).

## Autopilot

Untuk strategi yang ingin dijalankan terus, konfigurasi trader dengan model, akun exchange dan strategi. Autopilot membaca pasar, membuat keputusan dan merutekan order lewat runtime exchange NOFX. Dashboard menunjukkan posisi, performa dan riwayat keputusan.

**Frontier memerlukan persetujuan untuk setiap trade. Autopilot bisa memasang trade saat berjalan.** Memulai atau menghentikan Autopilot adalah aksi terpisah.

| Workspace | Yang Anda lakukan di sana |
| :-------- | :---------------- |
| **Config** | Hubungkan model, isi dompet AI dan kelola akun trading. |
| **Frontier** | Jelajahi pasar, bandingkan rencana entri dan pasang order yang ditinjau. |
| **Dashboard** | Ikuti trader berjalan, posisi dan riwayat keputusan. |
| **Strategy** | Konfigurasi pemilihan pasar, indikator, sizing dan instruksi trading. |
| **Leaderboard** | Bandingkan performa trader terpublikasi. |

## Sesi pertama Anda

1. **Buat akun lokal Anda.** Masuk ke instance yang baru Anda jalankan.
2. **Siapkan AI di Config.** Pilih model. Dengan Claw402, buat atau impor dompet biaya AI, simpan kunci privatnya dan isi alamatnya dengan **USDC di Base**. Saldo ini membayar permintaan model dan data berbayar.
3. **Tambah akun trading.** Hubungkan exchange yang ingin dipakai. Periksa ekuitas akun dan saldo tersedia. Dana trading tetap terpisah dari dompet biaya AI.
4. **Buka Frontier.** Pilih exchange, akun dan pasar. Hasilkan rencana, bandingkan di chart dan tinjau order saat siap.

Untuk trading berkelanjutan, konfigurasi dan jalankan Autopilot terpisah.

### Memperbarui instalasi berbasis installer

Setelah menghentikan trader Autopilot aktif dan meninjau eksekusi Frontier yang berjalan, jalankan perintah ini dari direktori instalasi (default `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

Pertahankan `.env` dan direktori `data/` saat upgrade; berisi konfigurasi, materi enkripsi dan status aplikasi tersimpan.

Setelah restart, periksa posisi dan order di exchange dan rekonsiliasi eksekusi yang ditandai perlu perhatian sebelum memasang trade lain. Menghentikan proses tidak menutup posisinya.

## Build sumber dan opsi lain

<details>
<summary>Developer: build dan perbarui dari sumber</summary>

Gunakan opsi ini saat mengembangkan NOFX atau menguji perubahan sumber sebelum image terpublikasi diperbarui. Instal Git dan Docker dengan Compose, dan jalankan Docker:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

Skrip startup membuat `.env` bila perlu dan menghasilkan kunci enkripsi yang hilang. Jika clone tanpa submodule, jalankan `git submodule update --init web/vendor/charting` sebelum build. Aset chart TradingView mengikuti lisensinya; lihat [catatan integrasi chart](../../../docs/features/trade-planning.md#harness-chart-and-plugins).

Untuk memperbarui instalasi sumber, hentikan trader Autopilot aktif dan tinjau eksekusi Frontier berjalan, lalu:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows, Railway dan deployment remote</summary>

**Windows**

Gunakan Docker Desktop dan environment Bash seperti WSL2, lalu jalankan installer satu baris di atas.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**Deployment remote**

Semua konfigurasi Compose (sumber, produksi dan stabil) mem-bind frontend dan API ke `127.0.0.1` secara default. Untuk akses remote, gunakan tunnel SSH (`ssh -N -L 3000:127.0.0.1:3000 user@your-server`, lalu buka `http://127.0.0.1:3000`) atau reverse proxy HTTPS terautentikasi. Untuk HTTPS dengan sertifikat otomatis, tambah overlay `docker-compose.https.yml` (lihat [Akses remote, HTTPS dan setup first-run](../../../docs/getting-started/https.md)). Membuat akun pertama (owner) memerlukan token setup yang dicetak di log server (`docker compose logs nofx | grep "Setup token"`) atau `NOFX_SETUP_TOKEN` yang Anda konfigurasi, sehingga instance tidak bisa diklaim hanya dengan menjangkaunya.

Server Go asli juga default ke `127.0.0.1` (`NOFX_API_BIND_ADDRESS`). Docker secara eksplisit listens di antarmuka internal agar proxy frontend menjangkaunya; `NOFX_BIND_ADDRESS` mengontrol port host terpublikasi secara independen.

**Pemberitahuan upgrade:** port terpublikasi sebelumnya bisa menjadi loopback-only saat kontainer dibuat ulang dengan konfigurasi Compose baru. Siapkan tunnel/proxy HTTPS Anda dulu; jangan kembalikan HTTP plaintext publik hanya agar URL lama bekerja. `NOFX_BIND_ADDRESS` adalah override eksplisit untuk deployment jaringan aman. TLS harus mencakup trafik browser-ke-proxy; enkripsi field aplikasi (`TRANSPORT_ENCRYPTION`) tidak melindungi kata sandi login atau token bearer dan bukan pengganti HTTPS.

Header IP klien yang diteruskan diabaikan secara default. Jika memakai reverse proxy, atur `NOFX_TRUSTED_PROXIES` hanya ke IP/CIDR eksak proxy, dan biarkan proxy menimpa atau menambahkan alamat klien penghubung sebenarnya dengan benar. Jangan pernah mempercayai `0.0.0.0/0`, `::/0`, atau jaringan yang berisi klien tidak terpercaya. Tanpa setelan ini, pengguna di balik proxy berbagi throttle login; autentikasi tetap bekerja. Perubahan kata sandi (termasuk reset CLI) membatalkan sesi ada; masuk lagi setelahnya. Pencabutan logout disimpan di database dan selamat dari restart.

Upgrade keamanan ini memerlukan sekali login web baru: token lama tanpa ID sesi unik ditolak, mencegah catatan logout in-memory lama hilang dan sesi hidup kembali saat restart. Akun, kata sandi dan catatan trading dipertahankan.

</details>

<details>
<summary>Pengembangan tanpa Docker</summary>

Gunakan versi Go yang ditentukan di [go.mod](../../../go.mod), Node.js 24 seperti build Docker frontend, dan TA-Lib. Inisialisasi submodule charting sebelum memulai frontend. Konfigurasi environment memakai [.env.example](../../../.env.example).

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

Frontier dan Autopilot memakai ulang model yang dikonfigurasi di NOFX. [Claw402](https://claw402.ai) memberi akses ke beberapa model dengan pemakaian diselesaikan dalam USDC di Base; pilih model di Config dan ganti di workspace.

Harga dan candle exchange datang dari venue terpilih. AI500 dan analitik holder yang didukung memakai rute Claw402 berbayar. Ketersediaan data bergantung pasar dan penyedia: dataset holder Hyperliquid bukan pengganti data Binance, OKX atau Bitget. Stream aktivitas menunjukkan pembacaan data dan progres perencanaan.

Biaya AI, biaya data berbayar dan dana trading exchange terpisah. Permintaan model bisa menimbulkan biaya meski tidak ada trade dipasang.

## Exchange

Frontier saat ini menampilkan Binance, Hyperliquid, OKX dan Bitget. Runtime NOFX yang lebih luas juga mencakup Bybit, Gate, KuCoin, Aster dan Lighter. Produk tersedia, tipe order dan izin akun bergantung exchange.

Tautan di bawah adalah tautan pendaftaran mitra yang mendukung pengembangan. Penawaran biaya ditetapkan tiap exchange.

| Exchange | Status | Tautan mitra |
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

Rencana dan keputusan strategi memakai adapter exchange NOFX yang ada. Model tidak menerima kunci privat dompet atau kredensial exchange di promptnya.

- **Order yang bisa ditinjau.** Frontier menunjukkan akun, sizing, entri dan keluar sebelum persetujuan. Autopilot mengikuti strategi terkonfigurasi dan batas runtime-nya.
- **Sizing sadar-akun.** Frontier memakai leverage terpilih dan margin tersedia saat ini, dengan biaya eksekusi dicadangkan. Kuantitas, tick size dan batas venue tetap berlaku.
- **Keluar di sisi exchange.** Runtime memasang order stop-loss dan take-profit yang didukung saat fill teramati. Entri dan proteksi tidak atomik; inspeksi exchange bila proteksi gagal.
- **Rekonsiliasi order.** Hasil pengiriman tidak pasti diperiksa terhadap exchange alih-alih dikirim ulang buta. Eksekusi belum terselesaikan bisa menjeda entri berikutnya.
- **Konfigurasi lokal.** Kredensial exchange disimpan terenkripsi oleh server NOFX. Instalasi Anda juga memegang materi penandatanganan, jadi lindungi file dan backup-nya.

## Arsitektur

```text
Browser desktop
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Perencanaan Frontier     Autopilot
  Tinjau dan setujui       Loop strategi
       └────────────┬────────────┘
              Eksekusi bersama
              Adapter exchange
                    │
             Akun trading Anda

Model dan data berbayar: klien penyedia NOFX · Claw402
Penyimpanan: konfigurasi lokal, rencana dan catatan eksekusi
```

<details>
<summary>Jelajah antarmuka sebelumnya</summary>

Video ini menunjukkan versi antarmuka sebelumnya. Navigasi dan desain visual telah berubah sejak itu.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## Aset merek

- [Logo mark — SVG](../../../web/public/icons/nofx-flow.svg)
- [Avatar GitHub — PNG, 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [Avatar GitHub — sumber SVG](../../../web/public/brand/nofx-avatar.svg)
- [Banner README — SVG](../../../docs/assets/nofx-banner.svg)

## Dokumentasi

| Panduan | Isi |
| :---- | :------- |
| [Frontier](../../../docs/features/trade-planning.md) | Perencanaan, eksekusi live, data dan pemulihan |
| [Mulai](../../../docs/getting-started/README.md) | Panduan deployment dan API exchange |
| [Arsitektur](../../../docs/architecture/README.md) | Desain sistem dan indeks modul |
| [Modul strategi](../../../docs/architecture/STRATEGY_MODULE.md) | Pemilihan koin, prompt AI dan eksekusi |
| [FAQ](../../../docs/guides/faq.en.md) | Pertanyaan umum |
| [Troubleshooting](../../../docs/guides/TROUBLESHOOTING.md) | Mendiagnosis masalah umum |

## Komunitas

[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Dashboard live](https://vergex.trade/explore)

## Berkontribusi

Kode, dokumentasi, terjemahan, dan laporan bug semuanya diterima — lihat [Panduan Berkontribusi](../../../CONTRIBUTING.md), [Kode Etik](../../../CODE_OF_CONDUCT.md), dan [Kebijakan Keamanan](../../../SECURITY.md).

NOFX melacak kontribusi bermakna dan berniat memberi penghargaan kepada kontributor saat ekosistem tumbuh. Issue prioritas berbobot lebih tinggi.

| Kontribusi | Bobot |
| :---- | :----: |
| PR Issue Pinned | ★★★★★★ |
| Kode (PR termerge) | ★★★★★ |
| Perbaikan bug | ★★★★ |
| Ide fitur | ★★★ |
| Laporan bug | ★★ |
| Dokumentasi | ★★ |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributors"/>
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

[Jadi sponsor](https://github.com/sponsors/NoFxAiOS)

<br/>

Jika NOFX berguna bagi Anda, satu bintang membantu trader lain menemukannya.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## Lisensi

[AGPL-3.0](../../../LICENSE)

<sub>Trading otomatis melibatkan risiko substansial. Strategi berbasis AI bersifat eksperimental dan bisa kehilangan uang. Ukur posisi dengan tepat, pahami tiap venue, dan jangan pernah trading dana yang tidak mampu Anda hilangkan. Disclaimer penuh di [disclaimer](../../../DISCLAIMER.md).</sub>