# 📦 คู่มือการย้ายตำแหน่งเอกสาร (Documentation Migration Guide)

## มีอะไรเปลี่ยนแปลง?

เอกสารของ NOFX ได้ถูกจัดระเบียบใหม่เป็นไดเรกทอรี `docs/` ที่มีโครงสร้างชัดเจน เพื่อการจัดระเบียบและการนำทางที่ดีขึ้น

## 🗺️ ตำแหน่งไฟล์ (เดิม → ใหม่)

### คู่มือการดีพลอย (Deployment Guides)
- `DOCKER_DEPLOY.en.md` → `docs/getting-started/docker-deploy.en.md`
- `DOCKER_DEPLOY.md` → `docs/getting-started/docker-deploy.zh-CN.md`
- `CUSTOM_API.md` → `docs/getting-started/custom-api.md`

### เอกสารชุมชน (Community Docs)
- `HOW_TO_POST_BOUNTY.md` → `docs/community/bounty-guide.md`
- `INTEGRATION_BOUNTY_HYPERLIQUID.md` → `docs/community/bounty-hyperliquid.md`
- `INTEGRATION_BOUNTY_ASTER.md` → `docs/community/bounty-aster.md`

### การแปลภาษา (Internationalization)
- `README.zh-CN.md` → `docs/i18n/zh-CN/README.md`
- `README.ru.md` → `docs/i18n/ru/README.md`
- `README.uk.md` → `docs/i18n/uk/README.md`
- `常见问题.md` → `docs/guides/faq.zh-CN.md`

### ไดเรกทอรีหลัก (ไม่เปลี่ยนแปลง)
ไฟล์เหล่านี้ยังอยู่ที่ root เพื่อให้ GitHub จดจำ:
- `README.md` ✅ (ยังอยู่ที่ root)
- `LICENSE` ✅ (ยังอยู่ที่ root)
- `CONTRIBUTING.md` ✅ (ยังอยู่ที่ root)
- `CODE_OF_CONDUCT.md` ✅ (ยังอยู่ที่ root)
- `SECURITY.md` ✅ (ยังอยู่ที่ root)

## 🎯 ทำไมจึงเปลี่ยน?

### ก่อนหน้า (❌ ปัญหา)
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
└── ... (ไฟล์ markdown 15+ ไฟล์กองอยู่ที่ root!)
```

**ปัญหา:**
- 😵 รกเกินไป (ไฟล์ 15+ ไฟล์ใน root)
- 🔍 หาเอกสารเฉพาะเรื่องยาก
- 🌍 ภาษาปนกันมั่ว
- 📚 ไม่มีการจัดระเบียบที่ชัดเจน

### หลังจากนี้ (✅ ประโยชน์)
```
nofx/
├── README.md              # หน้าแรกของโปรเจกต์
├── LICENSE                # ด้านกฎหมาย (GitHub ต้องการให้อยู่ที่นี่)
├── CONTRIBUTING.md        # GitHub ลิงก์อัตโนมัติ
├── CODE_OF_CONDUCT.md     # GitHub ลิงก์อัตโนมัติ
├── SECURITY.md            # GitHub ลิงก์อัตโนมัติ
│
└── docs/                  # 📚 ศูนย์กลางเอกสาร
    ├── README.md          # หน้าแรกของเอกสาร
    ├── getting-started/   # 🚀 คู่มือติดตั้ง
    ├── guides/            # 📘 คู่มือการใช้งาน
    ├── community/         # 👥 เอกสารการมีส่วนร่วม
    ├── i18n/              # 🌍 คำแปลภาษา
    └── architecture/      # 🏗️ เอกสารเชิงเทคนิค
```

**ประโยชน์:**
- ✅ root สะอาดหมดจด
- ✅ จัดหมวดหมู่อย่างมีเหตุผล
- ✅ นำทางง่าย
- ✅ โครงสร้างรองรับการขยายตัว
- ✅ ดูเป็นมืออาชีพ

## 📚 โครงสร้างเอกสารใหม่

### ระดับ Root
ไฟล์ที่ GitHub ต้องเห็น:
- `README.md` - หน้าหลักของโปรเจกต์
- `LICENSE` - สัญญาอนุญาตโอเพนซอร์ส
- `CONTRIBUTING.md` - คู่มือผู้มีส่วนร่วม
- `CODE_OF_CONDUCT.md` - มาตรฐานชุมชน
- `SECURITY.md` - นโยบายความปลอดภัย

### ระดับ docs/

**การนำทาง:**
- `docs/README.md` - **เริ่มต้นที่นี่!** ศูนย์กลางเอกสารหลัก

**หมวดหมู่:**

1. **`getting-started/`** - การดีพลอยและติดตั้ง
   - Docker deployment (EN/中文)
   - การตั้งค่า Custom API

2. **`guides/`** - คู่มือใช้งานและบทเรียน
   - FAQ (中文)
   - Troubleshooting (วางแผนไว้)
   - ตัวอย่างการตั้งค่า (วางแผนไว้)

3. **`community/`** - การมีส่วนร่วมและ bounties
   - คู่มือ bounty
   - งาน bounty ที่เปิดอยู่
   - การยกย่องผู้มีส่วนร่วม

4. **`i18n/`** - คำแปลภาษาต่างประเทศ
   - `zh-CN/` - จีนตัวย่อ
   - `ru/` - รัสเซีย
   - `uk/` - ยูเครน

5. **`architecture/`** - เอกสารเชิงเทคนิค
   - การออกแบบระบบ (วางแผนไว้)
   - API reference (วางแผนไว้)
   - Database schema (วางแผนไว้)

## 🔗 การอัปเดตลิงก์ของคุณ

### หากคุณบุ๊กมาร์กลิงก์เดิมไว้:

| ลิงก์เดิม | ลิงก์ใหม่ |
|----------|----------|
| `DOCKER_DEPLOY.en.md` | `docs/getting-started/docker-deploy.en.md` |
| `README.zh-CN.md` | `docs/i18n/zh-CN/README.md` |
| `HOW_TO_POST_BOUNTY.md` | `docs/community/bounty-guide.md` |

### หากคุณลิงก์ไว้ในเอกสารของตัวเอง:

**อัปเดต relative links:**
```markdown
<!-- เดิม -->
[Docker Deployment](DOCKER_DEPLOY.en.md)

<!-- ใหม่ -->
[Docker Deployment](docs/getting-started/docker-deploy.en.md)
```

**URL ของ GitHub จะ redirect อัตโนมัติ!**
- เดิม: `github.com/NoFxAiOS/nofx/blob/main/DOCKER_DEPLOY.en.md`
- จะ redirect ไปที่: `github.com/.../docs/getting-started/docker-deploy.en.md`

## 🛠️ สำหรับผู้มีส่วนร่วม

### การ clone/pull ล่าสุด

```bash
# ดึงการเปลี่ยนแปลงล่าสุด
git pull origin dev

# บุ๊กมาร์กเดิมของคุณยังใช้ได้!
# Git ติดตามการย้ายไฟล์ (git mv)
```

### การค้นหาเอกสาร

**ใช้ศูนย์นำทาง:**
1. เริ่มที่ [docs/README.md](README.md)
2. เลือกตามหมวดหมู่
3. ใช้ส่วน quick navigation

**หรือค้นหา:**
```bash
# หาเอกสาร markdown ทั้งหมด
find docs -name "*.md"

# ค้นหาเนื้อหา
grep -r "keyword" docs/
```

### การเพิ่มเอกสารใหม่

**ยึดโครงสร้างนี้:**

```bash
# คู่มือ getting started
docs/getting-started/your-guide.md

# คู่มือการใช้งาน
docs/guides/your-tutorial.md

# เอกสารชุมชน
docs/community/your-doc.md

# คำแปลภาษา
docs/i18n/ja/README.md  # ตัวอย่างภาษาญี่ปุ่น
```

**อัปเดตการนำทาง:**
- เพิ่มลิงก์ใน README ของหมวดหมู่ที่เกี่ยวข้อง
- เพิ่มใน `docs/README.md` ศูนย์กลางหลัก

## 📝 ข้อความคอมมิต

การจัดระเบียบนี้ถูกคอมมิตเป็น:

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

## 🆘 ต้องการความช่วยเหลือ?

**หาเอกสารไม่เจอ?**
1. ดูที่ [docs/README.md](README.md) ศูนย์นำทาง
2. ค้นหาใน GitHub repo
3. ถามใน [Telegram](https://t.me/nofx_dev_community)

**ลิงก์เสีย?**
- แจ้งได้ที่ [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)
- เราจะแก้ให้เร็วที่สุด!

**อยากมีส่วนร่วมเขียนเอกสาร?**
- ดู [Contributing Guide](../CONTRIBUTING.md)
- ดู [docs/community/](community/README.md)

---

**วันที่ย้ายเอกสาร:** 2025-11-01
**ผู้ดูแล:** Tinkle Community

[← กลับไปหน้ารวมเอกสาร](README.md)
