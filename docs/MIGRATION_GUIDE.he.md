# 📦 מדריך העברת התיעוד

## מה השתנה?

התיעוד של NOFX אורגן מחדש לתיקיית `docs/` מסודרת, כדי לשפר את הארגון ואת הניווט.

## 🗺️ מיקומי קבצים (ישן → חדש)

### מדריכי פריסה
- `DOCKER_DEPLOY.en.md` → `docs/getting-started/docker-deploy.en.md`
- `DOCKER_DEPLOY.md` → `docs/getting-started/docker-deploy.zh-CN.md`
- `CUSTOM_API.md` → `docs/getting-started/custom-api.md`

### תיעוד קהילתי
- `HOW_TO_POST_BOUNTY.md` → `docs/community/bounty-guide.md`
- `INTEGRATION_BOUNTY_HYPERLIQUID.md` → `docs/community/bounty-hyperliquid.md`
- `INTEGRATION_BOUNTY_ASTER.md` → `docs/community/bounty-aster.md`

### בינאום (i18n)
- `README.zh-CN.md` → `docs/i18n/zh-CN/README.md`
- `README.ru.md` → `docs/i18n/ru/README.md`
- `README.uk.md` → `docs/i18n/uk/README.md`
- `常见问题.md` → `docs/guides/faq.zh-CN.md`

### ספריית השורש (ללא שינוי)
הקבצים האלה נשארים בספריית השורש כדי ש־GitHub יזהה אותם:
- `README.md` ✅ (נשאר בספריית השורש)
- `LICENSE` ✅ (נשאר בספריית השורש)
- `CONTRIBUTING.md` ✅ (נשאר בספריית השורש)
- `CODE_OF_CONDUCT.md` ✅ (נשאר בספריית השורש)
- `SECURITY.md` ✅ (נשאר בספריית השורש)

## 🎯 למה השינוי הזה?

### לפני (❌ בעיות)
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
└── ... (יותר מ־15 קובצי markdown בספריית השורש!)
```

**בעיות:**
- 😵 עמוס מדי (יותר מ־15 קבצים בספריית השורש)
- 🔍 קשה למצוא תיעוד ספציפי
- 🌍 שפות מעורבבות
- 📚 ללא ארגון ברור

### אחרי (✅ יתרונות)
```
nofx/
├── README.md              # דף הבית של הפרויקט
├── LICENSE                # רישיון (GitHub דורש אותו כאן)
├── CONTRIBUTING.md        # GitHub מקשר אוטומטית
├── CODE_OF_CONDUCT.md     # GitHub מקשר אוטומטית
├── SECURITY.md            # GitHub מקשר אוטומטית
│
└── docs/                  # 📚 מרכז התיעוד
    ├── README.md          # דף הבית של התיעוד
    ├── getting-started/   # 🚀 מדריכי התחלה
    ├── guides/            # 📘 מדריכי שימוש
    ├── community/         # 👥 תיעוד קהילתי
    ├── i18n/              # 🌍 תרגומים
    └── architecture/      # 🏗️ תיעוד טכני
```

**יתרונות:**
- ✅ ספריית שורש נקייה
- ✅ קטגוריזציה לוגית
- ✅ ניווט קל
- ✅ מבנה ניתן להרחבה
- ✅ מראה מקצועי

## 📚 מבנה התיעוד החדש

### רמת השורש
קבצים ש־GitHub צריך לראות:
- `README.md` - דף הבית הראשי של הפרויקט
- `LICENSE` - רישיון קוד פתוח
- `CONTRIBUTING.md` - מדריך לתורמים
- `CODE_OF_CONDUCT.md` - כללי קהילה
- `SECURITY.md` - מדיניות אבטחה

### רמת docs/

**ניווט:**
- `docs/README.md` - **התחילו כאן!** מרכז התיעוד הראשי

**קטגוריות:**

1. **`getting-started/`** - פריסה והגדרה
   - פריסת Docker (EN/中文)
   - הגדרת Custom API

2. **`guides/`** - מדריכי שימוש והדרכות
   - שאלות נפוצות (中文)
   - פתרון תקלות (מתוכנן)
   - דוגמאות תצורה (מתוכנן)

3. **`community/`** - תרומה ומענקים
   - מדריך מענקים
   - משימות מענק פעילות
   - הכרה בתורמים

4. **`i18n/`** - תרגומים בינלאומיים
   - `zh-CN/` - סינית מפושטת
   - `ru/` - רוסית
   - `uk/` - אוקראינית

5. **`architecture/`** - תיעוד טכני
   - עיצוב מערכת (מתוכנן)
   - הפניה ל־API (מתוכנן)
   - סכמת מסד נתונים (מתוכנן)

## 🔗 עדכון הקישורים שלכם

### אם שמרתם קישורים ישנים:

| קישור ישן | קישור חדש |
|----------|----------|
| `DOCKER_DEPLOY.en.md` | `docs/getting-started/docker-deploy.en.md` |
| `README.zh-CN.md` | `docs/i18n/zh-CN/README.md` |
| `HOW_TO_POST_BOUNTY.md` | `docs/community/bounty-guide.md` |

### אם קישרתם בתיעוד שלכם:

**עדכנו קישורים יחסיים:**
```markdown
<!-- Old -->
[Docker Deployment](DOCKER_DEPLOY.en.md)

<!-- New -->
[Docker Deployment](docs/getting-started/docker-deploy.en.md)
```

**כתובות GitHub מופנות אוטומטית!**
- ישן: `github.com/NoFxAiOS/nofx/blob/main/DOCKER_DEPLOY.en.md`
- יופנה אל: `github.com/.../docs/getting-started/docker-deploy.en.md`

## 🛠️ לתורמים

### משיכה/שליפה של העדכונים האחרונים

```bash
# Pull latest changes
git pull origin dev

# Your old bookmarks still work!
# Git tracked the file moves (git mv)
```

### מציאת תיעוד

**השתמשו במרכז הניווט:**
1. התחילו ב־[docs/README.md](README.md)
2. עיינו לפי קטגוריה
3. השתמשו בסעיף הניווט המהיר

**או חפשו:**
```bash
# Find all markdown docs
find docs -name "*.md"

# Search content
grep -r "keyword" docs/
```

### הוספת תיעוד חדש

**עקבו אחר המבנה:**

```bash
# Getting started guides
docs/getting-started/your-guide.md

# User guides
docs/guides/your-tutorial.md

# Community docs
docs/community/your-doc.md

# Translations
docs/i18n/ja/README.md  # Japanese example
```

**עדכנו את הניווט:**
- הוסיפו קישור ב־README של הקטגוריה הרלוונטית
- הוסיפו ל־`docs/README.md` במרכז הראשי

## 📝 הודעות commit

הארגון מחדש נעשה ב־commit הבא:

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

## 🆘 צריכים עזרה?

**לא מוצאים מסמך?**
1. בדקו את מרכז הניווט [docs/README.md](README.md)
2. חפשו במאגר GitHub
3. שאלו ב־[Telegram](https://t.me/nofx_dev_community)

**קישור שבור?**
- דווחו ב־[GitHub Issues](https://github.com/NoFxAiOS/nofx/issues)
- נתקן בהקדם האפשרי!

**רוצים לתרום לתיעוד?**
- ראו את [מדריך התרומה](../CONTRIBUTING.md)
- בדקו את [docs/community/](community/README.md)

---

**תאריך העברה:** 2025-11-01
**מתחזקים:** Tinkle Community

[← חזרה לדף הבית של התיעוד](README.md)
