# 📦 Panduan Migrasi Dokumentasi

## Apa yang Berubah?

Dokumentasi NOFX telah direorganisasi ke dalam direktori `docs/` yang terstruktur untuk organisasi dan navigasi yang lebih baik.

## 🗺️ Lokasi File (Lama → Baru)

### Panduan Deployment
- `DOCKER_DEPLOY.en.md` → `docs/getting-started/docker-deploy.en.md`
- `DOCKER_DEPLOY.md` → `docs/getting-started/docker-deploy.zh-CN.md`
- `CUSTOM_API.md` → `docs/getting-started/custom-api.md`

### Dokumentasi Komunitas
- `HOW_TO_POST_BOUNTY.md` → `docs/community/bounty-guide.md`
- `INTEGRATION_BOUNTY_HYPERLIQUID.md` → `docs/community/bounty-hyperliquid.md`
- `INTEGRATION_BOUNTY_ASTER.md` → `docs/community/bounty-aster.md`

### Internasionalisasi
- `README.zh-CN.md` → `docs/i18n/zh-CN/README.md`
- `README.ru.md` → `docs/i18n/ru/README.md`
- `README.uk.md` → `docs/i18n/uk/README.md`
- `常见问题.md` → `docs/guides/faq.zh-CN.md`

### Direktori Root (Tidak Berubah)
File-file ini tetap di root untuk pengenalan GitHub:
- `README.md` ✅ (tetap di root)
- `LICENSE` ✅ (tetap di root)
- `CONTRIBUTING.md` ✅ (tetap di root)
- `CODE_OF_CONDUCT.md` ✅ (tetap di root)
- `SECURITY.md` ✅ (tetap di root)

## 🎯 Mengapa Perubahan Ini?

### Sebelumnya (❌ Masalah)
```
nofx/
├── README.md
├── README.zh-CN.md
├── README.ru.md
├── README.uk.md
├── DOCKER_DEPLOY.md
├── DOCKER_DEPLOY.en.md
├── CUSTOM_API.md
├── HOW_TO_POST_BOUNTY.md
├── INTEGRATION_BOUNTY_HYPERLIQUID.md
├── INTEGRATION_BOUNTY_ASTER.md
├── 常见问题.md
└── ... (15+ file markdown di root!)
```

**Masalah:**
- 😵 Terlalu berantakan (15+ file di root)
- 🔍 Sulit menemukan dokumentasi spesifik
- 🌍 Bahasa tercampur
- 📚 Tidak ada organisasi yang jelas

### Sesudahnya (✅ Manfaat)
```
nofx/
├── README.md              # Halaman proyek
├── LICENSE                # Legal (GitHub memerlukannya di sini)
├── CONTRIBUTING.md        # GitHub auto-link
├── CODE_OF_CONDUCT.md     # GitHub auto-link
├── SECURITY.md            # GitHub auto-link
│
└── docs/                  # 📚 Hub dokumentasi
    ├── README.md          # Beranda dokumentasi
    ├── getting-started/   # 🚀 Panduan setup
    ├── guides/            # 📘 Panduan pengguna
    ├── community/         # 👥 Dokumentasi kontribusi
    ├── i18n/              # 🌍 Terjemahan
    └── architecture/      # 🏗️ Dokumentasi teknis
```

**Manfaat:**
- ✅ Direktori root yang bersih
- ✅ Kategorisasi logis
- ✅ Navigasi mudah
- ✅ Struktur yang scalable
- ✅ Tampilan profesional

## 📚 Struktur Dokumentasi Baru

### Level Root
File yang perlu dilihat GitHub:
- `README.md` - Halaman proyek utama
- `LICENSE` - Lisensi open source
- `CONTRIBUTING.md` - Panduan kontributor
- `CODE_OF_CONDUCT.md` - Standar komunitas
- `SECURITY.md` - Kebijakan keamanan

### Level docs/

**Navigasi:**
- `docs/README.md` - **Mulai dari sini!** Hub dokumentasi utama

**Kategori:**

1. **`getting-started/`** - Deployment dan setup
   - Docker deployment (EN/中文)
   - Konfigurasi Custom API

2. **`guides/`** - Panduan penggunaan dan tutorial
   - FAQ (中文)
   - Troubleshooting (direncanakan)
   - Contoh konfigurasi (direncanakan)

3. **`community/`** - Kontribusi dan bounty
   - Panduan bounty
   - Tugas bounty aktif
   - Pengakuan kontributor

4. **`i18n/`** - Terjemahan internasional
   - `zh-CN/` - Simplified Chinese
   - `ru/` - Russian
   - `uk/` - Ukrainian

5. **`architecture/`** - Dokumentasi teknis
   - Desain sistem (direncanakan)
   - Referensi API (direncanakan)
   - Skema database (direncanakan)

## 🔗 Memperbarui Link Anda

### Jika Anda mem-bookmark link lama:

| Link Lama | Link Baru |
|-----------|-----------|
| `DOCKER_DEPLOY.en.md` | `docs/getting-started/docker-deploy.en.md` |
| `README.zh-CN.md` | `docs/i18n/zh-CN/README.md` |
| `HOW_TO_POST_BOUNTY.md` | `docs/community/bounty-guide.md` |

### Jika Anda menautkan di dokumentasi Anda sendiri:

**Perbarui link relatif:**
```markdown
<!-- Lama -->
[Docker Deployment](DOCKER_DEPLOY.en.md)

<!-- Baru -->
[Docker Deployment](docs/getting-started/docker-deploy.en.md)
```

**URL GitHub akan otomatis redirect!**
- Lama: `github.com/NoFxAiOS/nofx/blob/main/DOCKER_DEPLOY.en.md`
- Akan redirect ke: `github.com/.../docs/getting-started/docker-deploy.en.md`

## 🛠️ Untuk Kontributor

### Cloning/Pulling Terbaru

```bash
# Pull perubahan terbaru
git pull origin dev

# Bookmark lama Anda masih berfungsi!
# Git melacak perpindahan file (git mv)
```

### Menemukan Dokumentasi

**Gunakan hub navigasi:**
1. Mulai dari [docs/README.md](README.md)
2. Jelajahi berdasarkan kategori
3. Gunakan bagian navigasi cepat

**Atau cari:**
```bash
# Temukan semua dokumentasi markdown
find docs -name "*.md"

# Cari konten
grep -r "keyword" docs/
```

### Menambahkan Dokumentasi Baru

**Ikuti strukturnya:**

```bash
# Panduan getting started
docs/getting-started/your-guide.md

# Panduan pengguna
docs/guides/your-tutorial.md

# Dokumentasi komunitas
docs/community/your-doc.md

# Terjemahan
docs/i18n/ja/README.md  # Contoh Japanese
```

**Perbarui navigasi:**
- Tambahkan link di README kategori yang relevan
- Tambahkan ke hub utama `docs/README.md`

## 📝 Pesan Commit

Reorganisasi ini di-commit sebagai:

```
docs: reorganize documentation into structured docs/ directory

- Move deployment guides to docs/getting-started/
- Move community docs to docs/community/
- Move translations to docs/i18n/
- Create navigation hub at docs/README.md
- Update all internal links in README.md
- Add GitHub issue/PR templates

BREAKING CHANGE: Direct links to moved files will need updating
(though GitHub redirects should work)

Closes #XXX
```

## 🆘 Butuh Bantuan?

**Tidak bisa menemukan dokumen?**
1. Periksa hub navigasi [docs/README.md](README.md)
2. Cari di repo GitHub
3. Tanya di [Telegram](https://t.me/nofx_dev_community)

**Link rusak?**
- Laporkan di [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)
- Kami akan memperbaikinya secepatnya!

**Ingin berkontribusi dokumentasi?**
- Lihat [Panduan Kontribusi](../CONTRIBUTING.md)
- Periksa [docs/community/](community/README.md)

---

**Tanggal Migrasi:** 2025-11-01
**Maintainer:** Tinkle Community

[← Kembali ke Beranda Dokumentasi](README.md)
