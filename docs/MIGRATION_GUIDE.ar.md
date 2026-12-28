# 📦 دليل ترحيل الوثائق

## ما الذي تغيّر؟

تمت إعادة تنظيم وثائق NOFX في دليل `docs/` منظم لتحسين الترتيب والتنقل.

## 🗺️ مواقع الملفات (القديم → الجديد)

### أدلة النشر
- `DOCKER_DEPLOY.en.md` → `docs/getting-started/docker-deploy.en.md`
- `DOCKER_DEPLOY.md` → `docs/getting-started/docker-deploy.zh-CN.md`
- `CUSTOM_API.md` → `docs/getting-started/custom-api.md`

### وثائق المجتمع
- `HOW_TO_POST_BOUNTY.md` → `docs/community/bounty-guide.md`
- `INTEGRATION_BOUNTY_HYPERLIQUID.md` → `docs/community/bounty-hyperliquid.md`
- `INTEGRATION_BOUNTY_ASTER.md` → `docs/community/bounty-aster.md`

### التعريب (تعدد اللغات)
- `README.zh-CN.md` → `docs/i18n/zh-CN/README.md`
- `README.ru.md` → `docs/i18n/ru/README.md`
- `README.uk.md` → `docs/i18n/uk/README.md`
- `常见问题.md` → `docs/guides/faq.zh-CN.md`

### الدليل الجذري (بدون تغيير)
تبقى هذه الملفات في الجذر لتعرّفها GitHub:
- `README.md` ✅ (يبقى في الجذر)
- `LICENSE` ✅ (يبقى في الجذر)
- `CONTRIBUTING.md` ✅ (يبقى في الجذر)
- `CODE_OF_CONDUCT.md` ✅ (يبقى في الجذر)
- `SECURITY.md` ✅ (يبقى في الجذر)

## 🎯 لماذا هذا التغيير؟

### قبل (❌ مشاكل)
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
└── ... (+15 ملف ماركداون في الجذر!)
```

**المشاكل:**
- 😵 ازدحام شديد (+15 ملفًا في الجذر)
- 🔍 صعوبة العثور على الوثائق المحددة
- 🌍 لغات مختلطة
- 📚 لا يوجد تنظيم واضح

### بعد (✅ فوائد)
```
nofx/
├── README.md              # الصفحة الرئيسية للمشروع
├── LICENSE                # قانوني (تحتاجه GitHub هنا)
├── CONTRIBUTING.md        # رابط تلقائي من GitHub
├── CODE_OF_CONDUCT.md     # رابط تلقائي من GitHub
├── SECURITY.md            # رابط تلقائي من GitHub
│
└── docs/                  # 📦 مركز الوثائق
    ├── README.md          # الصفحة الرئيسية للوثائق
    ├── getting-started/   # 🚀 أدلة الإعداد
    ├── guides/            # 📘 أدلة الاستخدام
    ├── community/         # 👥 وثائق المساهمة
    ├── i18n/              # 🌍 الترجمات
    └── architecture/      # 🏗️ الوثائق التقنية
```

**الفوائد:**
- ✅ دليل جذري نظيف
- ✅ تصنيف منطقي
- ✅ تنقل سهل
- ✅ هيكل قابل للتوسع
- ✅ مظهر احترافي

## 📚 هيكل الوثائق الجديد

### المستوى الجذري
الملفات التي تحتاج GitHub لرؤيتها:
- `README.md` - الصفحة الرئيسية للمشروع
- `LICENSE` - رخصة المصدر المفتوح
- `CONTRIBUTING.md` - دليل المساهمين
- `CODE_OF_CONDUCT.md` - معايير المجتمع
- `SECURITY.md` - سياسة الأمان

### مستوى docs/

**التنقل:**
- `docs/README.md` - **ابدأ من هنا!** مركز الوثائق الرئيسي

**الفئات:**

1. **`getting-started/`** - النشر والإعداد
   - نشر Docker (EN/中文)
   - إعداد واجهة API المخصصة

2. **`guides/`** - أدلة الاستخدام والدروس
   - الأسئلة الشائعة (中文)
   - استكشاف الأخطاء (مخطط)
   - أمثلة الإعداد (مخطط)

3. **`community/`** - المساهمة والمكافآت
   - دليل المكافآت
   - مهام المكافآت النشطة
   - تقدير المساهمين

4. **`i18n/`** - الترجمات الدولية
   - `zh-CN/` - الصينية المبسطة
   - `ru/` - الروسية
   - `uk/` - الأوكرانية

5. **`architecture/`** - الوثائق التقنية
   - تصميم النظام (مخطط)
   - مرجع API (مخطط)
   - مخطط قاعدة البيانات (مخطط)

## 🔗 تحديث روابطك

### إذا كنت قد حفظت روابط قديمة:

| الرابط القديم | الرابط الجديد |
|---------------|---------------|
| `DOCKER_DEPLOY.en.md` | `docs/getting-started/docker-deploy.en.md` |
| `README.zh-CN.md` | `docs/i18n/zh-CN/README.md` |
| `HOW_TO_POST_BOUNTY.md` | `docs/community/bounty-guide.md` |

### إذا كنت قد أضفت روابط في وثائقك الخاصة:

**حدّث الروابط النسبية:**
```markdown
<!-- قديم -->
[Docker Deployment](DOCKER_DEPLOY.en.md)

<!-- جديد -->
[Docker Deployment](docs/getting-started/docker-deploy.en.md)
```

**روابط GitHub تُعاد توجيهها تلقائيًا!**
- قديم: `github.com/NoFxAiOS/nofx/blob/main/DOCKER_DEPLOY.en.md`
- ستُعاد توجيهها إلى: `github.com/.../docs/getting-started/docker-deploy.en.md`

## 🛠️ للمساهمين

### استنساخ/سحب آخر التحديثات

```bash
# سحب آخر التغييرات
git pull origin dev

# إشاراتك المرجعية القديمة لا تزال تعمل!
# Git تتبع نقل الملفات (git mv)
```

### العثور على الوثائق

**استخدم مركز التنقل:**
1. ابدأ من [docs/README.md](README.md)
2. تصفح حسب الفئة
3. استخدم قسم التنقل السريع

**أو ابحث:**
```bash
# البحث عن جميع وثائق ماركداون
find docs -name "*.md"

# البحث في المحتوى
grep -r "keyword" docs/
```

### إضافة وثائق جديدة

**اتبع الهيكل:**

```bash
# أدلة البدء
docs/getting-started/your-guide.md

# أدلة الاستخدام
docs/guides/your-tutorial.md

# وثائق المجتمع
docs/community/your-doc.md

# الترجمات
docs/i18n/ja/README.md  # مثال ياباني
```

**حدّث التنقل:**
- أضف رابطًا في README الفئة المناسبة
- أضفه إلى مركز `docs/README.md` الرئيسي

## 📝 رسائل الالتزام (Commit Messages)

تم تسجيل إعادة التنظيم هذه كالتالي:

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

## 🆘 هل تحتاج مساعدة؟

**لا تجد وثيقة ما؟**
1. تحقق من مركز التنقل [docs/README.md](README.md)
2. ابحث في مستودع GitHub
3. اسأل في [Telegram](https://t.me/nofx_dev_community)

**رابط معطل؟**
- أبلغ عنه في [مشكلات GitHub](https://github.com/NoFxAiOS/nofx/issues)
- سنصلحه في أقرب وقت!

**تريد المساهمة في الوثائق؟**
- راجع [دليل المساهمة](../CONTRIBUTING.md)
- تحقق من [docs/community/](community/README.md)

---

**تاريخ الترحيل:** 2025-11-01
**المشرفون:** Tinkle Community

[→ العودة إلى الصفحة الرئيسية للوثائق](README.md)
