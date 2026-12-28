<p align="center">
  <img src="../../../docs/assets/nofx-banner.svg" alt="nofx — ذكاء يتداول. نظام تداول مفتوح تشغّله بنفسك." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">البدء</a> ·
  <a href="#documentation">التوثيق</a> ·
  <a href="#community">المجتمع</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="نجوم GitHub"></a>
  <a href="../../../LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="الرخصة: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="مجتمع تيليجرام"></a>
</p>

<p align="center">
  <a href="../../../README.md">English</a> ·
  <a href="../zh-CN/README.md">中文</a> ·
  <a href="../ja/README.md">日本語</a> ·
  <a href="../ko/README.md">한국어</a> ·
  <a href="../ru/README.md">Русский</a> ·
  <a href="../uk/README.md">Українська</a> ·
  <a href="../vi/README.md">Tiếng Việt</a> ·
  <strong>العربية</strong>
</p>

NOFX نظام تداول مفتوح المصدر تشغّله على جهازك الخاص. استخدم **Frontier** لمراجعة صفقة مع الذكاء الاصطناعي، ومقارنة نقاط الدخول على الرسم البياني، والموافقة على الأمر بنفسك. استخدم **Autopilot** لتشغيل استراتيجية بشكل مستمر. كلاهما يستخدم النماذج التي وضعتها وحسابات المنصات التي ربطتها.

مبني مع [Vergex](https://vergex.trade). الوصول إلى الذكاء الاصطناعي والبيانات عبر [Claw402](https://claw402.ai).

## التشغيل محليًا

**تثبيت بسطر واحد — Linux / macOS**

ثبّت Docker مع Compose وشغّله، ثم نفّذ:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

افتح **http://127.0.0.1:3000** في متصفح سطح المكتب.

المثبّت ينشئ مفاتيح البيئة المفقودة ويشغّل NOFX باستخدام صور Docker المنشورة. لا حاجة لإعداد Go أو Node.js. تابع مع [جلستك الأولى](#your-first-session)، أو راجع [بناء من المصدر وخيارات أخرى](#source-builds-and-other-options).

## Frontier

رسم بياني ومحادثة وصفقة يمكنك فحصها قبل وضعها.

1. **اختر سوقًا.** تصفّح الأدوات الأعلى حجمًا، أو ابحث برموز المنصة الأصلية، أو استخدم قائمة Binance AI500. الأسواق المرتبطة بالأسهم تظهر حيث تدعمها المنصة.
2. **قارن طرق الدخول.** اطلب خطط market و limit والسلّم المرجّح و TWAP. شاهد أسعار الدخول ووقف الخسارة والأهداف والرافعة وقيمة المركز والهامش المقدّر معًا.
3. **راجع وتداول.** اختر خطة لتركيز الرسم البياني. راجع الحساب الحالي وتفاصيل الأمر، ثم وافق صراحةً على التنفيذ.
4. **أدر المركز.** تحقّق من المراكز الحية وأوامر المنصة أسفل الرسم البياني، مع أدوات للدخول اليدوي وإغلاق المراكز.

يدعم Frontier **عقود Binance الدائمة USDT و Hyperliquid و OKX و Bitget**. يمكنك تصفّح الأسواق العامة قبل ربط حساب تنفيذ؛ التداول يتطلب حسابًا مطابقًا. توليد خطة لا يرسل أمرًا.

| الدخول | كيف يعمل |
| :---- | :----------- |
| **Market** | الدخول بسعر السوق المتاح بعد الموافقة؛ السعر المعروض تقدير. |
| **Limit** | إرسال دخول بسعر تختاره. |
| **Ladder** | تقسيم المركز على مستويات أسعار مرجّحة. |
| **TWAP** | إطلاق تسلسل محدود من الأوامر عبر الزمن، ضمن حدود السعر المعتمدة. |

أوامر Limit والشرائح المجدولة قد تبقى غير منفّذة. [تفاصيل التنفيذ والاستعادة](../../../docs/features/trade-planning.md).

## Autopilot

للإستراتيجيات التي تريد تشغيلها باستمرار، اضبط تاجرًا بنموذج وحساب منصة واستراتيجية. يقرأ Autopilot السوق ويتخذ القرارات ويوجّه الأوامر عبر وقت تشغيل منصة NOFX. تُظهر لوحة التحكم المراكز والأداء وسجل القرارات.

**يتطلب Frontier موافقة على كل صفقة. يمكن لـ Autopilot وضع صفقات أثناء تشغيله.** بدء Autopilot أو إيقافه فعل منفصل.

| المساحة | ماذا تفعل فيها |
| :-------- | :---------------- |
| **Config** | ربط النماذج وتمويل محفظة الذكاء الاصطناعي وإدارة حسابات التداول. |
| **Frontier** | استكشاف الأسواق ومقارنة خطط الدخول ووضع أوامر مُراجَعة. |
| **Dashboard** | متابعة التجار المشغّلين والمراكز وسجل القرارات. |
| **Strategy** | ضبط اختيار السوق والمؤشرات وحجم المركز وتعليمات التداول. |
| **Leaderboard** | مقارنة أداء التجار المنشور. |

## جلستك الأولى

1. **أنشئ حسابك المحلي.** سجّل الدخول إلى النسخة التي شغّلتها للتو.
2. **اضبط الذكاء الاصطناعي في Config.** اختر نموذجًا. مع Claw402 أنشئ محفظة رسوم ذكاء اصطناعي أو استوردها، واحفظ مفتاحها الخاص ومول عنونها بـ **USDC على Base**. هذا الرصيد يدفع طلبات النموذج والبيانات المدفوعة.
3. **أضف حساب تداول.** ربط المنصة التي تريد استخدامها. تحقّق من حقوق الحساب والرصيد المتاح. أموال التداول تبقى منفصلة عن محفظة رسوم الذكاء الاصطناعي.
4. **افتح Frontier.** اختر المنصة والحساب والسوق. ولّد خططًا وقارنها على الرسم البياني وراجع أمرًا عندما تكون مستعدًا.

للتداول المستمر، اضبط Autopilot وشغّله بشكل منفصل.

### تحديث تثبيت المثبّت

بعد إيقاف تجار Autopilot النشطين ومراجعة أي تنفيذ Frontier جارٍ، نفّذ هذه الأوامر من مجلد التثبيت (افتراضيًا `~/nofx`):

```bash
docker compose pull
docker compose up -d
```

احتفظ بـ `.env` ومجلد `data/` عند الترقية؛ فهما يحتويان الإعداد ومادة التشفير وحالة التطبيق المحفوظة.

بعد إعادة التشغيل، تحقّق من المراكز والأوامر في المنصة وسوّ أي تنفيذ وُسم بأنه يحتاج انتباهًا قبل وضع صفقة أخرى. إيقاف عملية لا يغلق مراكزها.

## البناء من المصدر وخيارات أخرى

<details>
<summary>المطورون: البناء والتحديث من المصدر</summary>

استخدم هذا الخيار عند تطوير NOFX أو اختبار تغييرات المصدر قبل تحديث الصور المنشورة. ثبّت Git و Docker مع Compose، وشغّل Docker:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

ينشئ سكربت الإقلاع `.env` عند الحاجة ويولّد مفاتيح التشفير المفقودة. إذا استنسخت بلا تحت-وحدات، نفّذ `git submodule update --init web/vendor/charting` قبل البناء. أصول رسم TradingView تخضع لرخصتها؛ راجع [ملاحظات تكامل الرسم](../../../docs/features/trade-planning.md#harness-chart-and-plugins).

لتحديث تثبيت من المصدر، أوقف تجار Autopilot النشطين وراجع تنفيذ Frontier الجاري، ثم:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows و Railway والنشر عن بعد</summary>

**Windows**

استخدم Docker Desktop وبيئة Bash مثل WSL2، ثم شغّل المثبّت بسطر واحد أعلاه.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**النشر عن بعد**

جميع تهيئةات Compose (المصدر والإنتاج والمستقر) تربط الواجهة والـ API بـ `127.0.0.1` افتراضيًا. للوصول عن بعد، استخدم نفق SSH (`ssh -N -L 3000:127.0.0.1:3000 user@your-server` ثم افتح `http://127.0.0.1:3000`) أو وكيلًا عكسيًا HTTPS مصادقًا. لـ HTTPS بشهادات تلقائية، أضف طبقة `docker-compose.https.yml` (راجع [الوصول عن بعد و HTTPS وإعداد أول تشغيل](../../../docs/getting-started/https.md)). إنشاء الحساب الأول (المالك) يتطلب رمز الإعداد المطبوع في سجل الخادم (`docker compose logs nofx | grep "Setup token"`) أو `NOFX_SETUP_TOKEN` الذي ضبطته، فلا يمكن المطالبة بنسخة بمجرد الوصول إليها.

خادم Go الأصلي أيضًا يربط بـ `127.0.0.1` افتراضيًا (`NOFX_API_BIND_ADDRESS`). يستمع Docker صراحةً على واجهته الداخلية ليصل إليه وكيل الواجهة؛ `NOFX_BIND_ADDRESS` يتحكم في منافذ المضيف المنشورة بشكل مستقل.

**إشعار ترقية:** المنافذ المنشورة سابقًا قد تصبح loopback فقط عند إعادة إنشاء الحاويات بتهيئة Compose الجديدة. اضبط نفقك/وكيل HTTPS أولًا؛ لا تعيد HTTP علنيًا نصيًا فقط ليعمل العنوان القديم. `NOFX_BIND_ADDRESS` تجاوز صريح لنشر شبكي مؤمّن. يجب أن يغطي TLS حركة المتصفح إلى الوكيل؛ تشفير حقول التطبيق (`TRANSPORT_ENCRYPTION`) لا يحمي كلمات المرور أو رموز bearer وليس بديلًا عن HTTPS.

رؤوس IP العميل المحوّلة تُتجاهل افتراضيًا. إذا استخدمت وكيلًا عكسيًا، اضبط `NOFX_TRUSTED_PROXIES` على عناوينه/شبكاته فقط، ودع الوكيل يستبدل أو يلحق عنوان العميل الحقيقي بشكل صحيح. لا تثق أبدًا بـ `0.0.0.0/0` أو `::/0` أو شبكة تضم عملاء غير موثوقين. بدون هذا الضبط، يتشارك المستخدمون خلف الوكيل خنق تسجيل الدخول؛ المصادقة ما زالت تعمل. تغييرات كلمة المرور (بما فيها إعادة تعيين CLI) تُبطل الجلسات القائمة؛ سجّل الدخول من جديد بعدها. إبطالات الخروج مخزنة في قاعدة البيانات وتنجو من إعادة التشغيل.

ت هذه الترقية الأمنية تتطلب تسجيل دخول ويب جديدًا مرة واحدة: الرموز القديمة بلا معرفات جلسة فريدة تُرفض، منعًا لفقد سجلات الخروج القديمة في الذاكرة وحياتها من جديد بعد إعادة التشغيل. الحسابات وكلمات المرور وسجلات التداول محفوظة.

</details>

<details>
<summary>التطوير بدون Docker</summary>

استخدم إصدار Go المحدد في [go.mod](../../../go.mod)، و Node.js 24 كما تستخدمه بناءات واجهة Docker، و TA-Lib. هيّئ تحت-وحدة الرسم قبل بدء الواجهة. اضبط البيئة باستخدام [.env.example](../../../.env.example).

```bash
# الخلفية
go build -o nofx .
./nofx

# الواجهة، في طرفية ثانية
cd web
npm ci
npm run dev
```

</details>

## النماذج والبيانات

يعيد Frontier و Autopilot استخدام النماذج المضبوطة في NOFX. يوفّر [Claw402](https://claw402.ai) الوصول إلى عدة نماذج مع تسوية الاستخدام بـ USDC على Base؛ اختر النموذج في Config وبدّله في المساحة.

أسعار المنصات والشموع تأتي من المنصة المختارة. AI500 وتحليلات الحاملين المدعومة تستخدم مسارات Claw402 المدفوعة. توافر البيانات يعتمد على السوق والمزوّد: مجموعة حاملّي Hyperliquid ليست بديلًا عن بيانات Binance أو OKX أو Bitget. يعرض بث النشاط قراءات البيانات وتقدم التخطيط.

رسوم الذكاء الاصطناعي ورسوم البيانات المدفوعة وأموال تداول المنصة منفصلة. طلبات النموذج قد تكلف حتى لو لم توضع صفقة.

## المنصات

يعرض Frontier حاليًا Binance و Hyperliquid و OKX و Bitget. وقت تشغيل NOFX الأوسع يشمل أيضًا Bybit و Gate و KuCoin و Aster و Lighter. المنتجات وأنواع الأوامر وصلاحيات الحساب تعتمد على المنصة.

الروابط أدناه روابط تسجيل شراكة تدعم التطوير. عروض الرسوم تحددها كل منصة.

| المنصة | الحالة | رابط الشراكة |
| :---- | :----: | :---- |
| <img src="../../../web/public/exchange-icons/binance.jpg" width="20" height="20" style="vertical-align: middle;"/> **Binance** | ✅ | [تسجيل](https://www.binance.com/join?ref=NOFXENG) |
| <img src="../../../web/public/exchange-icons/bybit.png" width="20" height="20" style="vertical-align: middle;"/> **Bybit** | ✅ | [تسجيل](https://partner.bybit.com/b/83856) |
| <img src="../../../web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX** | ✅ | [تسجيل](https://www.okx.com/join/1865360) |
| <img src="../../../web/public/exchange-icons/hyperliquid.png" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** | ✅ | [تسجيل](https://app.hyperliquid.xyz/join/AITRADING) |
| <img src="../../../web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget** | ✅ | [تسجيل](https://www.bitget.com/referral/register?from=referral&clacCode=c8a43172) |
| <img src="../../../web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin** | ✅ | [تسجيل](https://www.kucoin.com/r/broker/CXEV7XKK) |
| <img src="../../../web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate** | ✅ | [تسجيل](https://www.gatenode.xyz/share/VQBGUAxY) |
| <img src="../../../web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster** | ✅ | [تسجيل](https://www.asterdex.com/en/referral/fdfc0e) |
| <img src="../../../web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter** | ✅ | [تسجيل](https://app.lighter.xyz/?referral=68151432) |

## كيف يعمل التنفيذ

تستخدم الخطط وقرارات الإستراتيجية محوّلات منصة NOFX القائمة. لا يستلم النموذج مفاتيح المحفظة الخاصة أو بيانات المنصة في برومته.

- **أوامر قابلة للمراجعة.** يعرض Frontier تفاصيل الحساب والحجم والدخول والخروج قبل الموافقة. يتبع Autopilot إستراتيجيته المضبوطة وحدود وقت تشغيله.
- **حجم واعٍ بالحساب.** يستخدم Frontier الرافعة المختارة والهامش المتاح الحالي، مع حجز تكاليف التنفيذ. تبقى كمية الأمر وحجم النبضة وحدود المنصة سارية.
- **خروج على جهة المنصة.** يضع وقت التشغيل أوامر وقف الخسارة وجني الأرباح المدعومة كلما رُصد تنفيذ. الدخول والحماية ليسا ذريين؛ افحص المنصة إذا فشلت الحماية.
- **تسوية الأوامر.** نتائج الإرسال غير المؤكدة تُفحص مقابل المنصة بدل إعادة الإرسال عمياء. التنفيذات غير المحلولة قد توقف الدخول التالي.
- **إعداد محلي.** بيانات المنصة مخزنة مشفّرة بخادم NOFX. تثبيتك يحتوي أيضًا مادة التوقيع، فاحمِ ملفاته ونسخه.

## البنية

```text
متصفح سطح المكتب
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  تخطيط Frontier          Autopilot
  المراجعة والموافقة       حلقة الإستراتيجية
       └────────────┬────────────┘
              التنفيذ المشترك
              محوّلات المنصات
                    │
             حسابات تداولك

النماذج والبيانات المدفوعة: عملاء مزوّد NOFX · Claw402
التخزين: إعداد محلي وخطط وسجلات تنفيذ
```

<details>
<summary>جولة واجهة أقدم</summary>

يظهر هذا الفيديو إصدارًا أقدم من الواجهة. تغيّر التنقل والتصميم البصري منذ ذلك الحين.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## أصول العلامة

- [شعار — SVG](../../../web/public/icons/nofx-flow.svg)
- [صورة GitHub — PNG، 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [صورة GitHub — مصدر SVG](../../../web/public/brand/nofx-avatar.svg)
- [لافتة README — SVG](../../../docs/assets/nofx-banner.svg)

## التوثيق

| الدليل | المحتويات |
| :---- | :------- |
| [Frontier](../../../docs/features/trade-planning.md) | التخطيط والتنفيذ الحي والبيانات والاستعادة |
| [البدء](../../../docs/getting-started/README.md) | أدلة النشر وواجهات منصات API |
| [البنية](../../../docs/architecture/README.md) | تصميم النظام وفهرس الوحدات |
| [وحدة الإستراتيجية](../../../docs/architecture/STRATEGY_MODULE.md) | اختيار العملات وبرومبات الذكاء الاصطناعي والتنفيذ |
| [الأسئلة الشائعة](../../../docs/guides/faq.en.md) | أسئلة متكررة |
| [استكشاف الأخطاء](../../../docs/guides/TROUBLESHOOTING.md) | تشخيص المشاكل الشائعة |

## المجتمع

[تيليجرام](https://t.me/nofx_dev_community) · [تويتر/X](https://x.com/vergex_ai) · [المشاكل](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [لوحة حية](https://vergex.trade/explore)

## المساهمة

الشفرة والتوثيق والترجمات وتقارير الأخطاء مرحّب بها كلها — راجع [دليل المساهمة](../../../CONTRIBUTING.md)، [مدونة السلوك](../../../CODE_OF_CONDUCT.md)، [سياسة الأمان](../../../SECURITY.md).

يتتبع NOFX المساهمات ذات المعنى ويعزم مكافأة المساهمين مع نمو النظام. المشاكل ذات الأولوية تحمل وزنًا أعلى.

| المساهمة | الوزن |
| :---- | :----: |
| PRs للمشاكل المثبتة | ★★★★★★ |
| شفرة (PRs مدموجة) | ★★★★★ |
| إصلاحات أخطاء | ★★★★ |
| أفكار ميزات | ★★★ |
| تقارير أخطاء | ★★ |
| توثيق | ★★ |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="المساهمون"/>
</a>

## الرعاة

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

[كن راعيًا](https://github.com/sponsors/NoFxAiOS)

<br/>

إذا كان NOFX مفيدًا لك، فالنجمة تساعد متداولين آخرين على العثور عليه.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## الرخصة

[AGPL-3.0](../../../LICENSE)

<sub>التداول الآلي ينطوي على مخاطر كبيرة. الإستراتيجيات المدفوعة بالذكاء الاصطناعي تجريبية وقد تخسر أموالًا. حجم مراكزك بشكل مناسب، افهم كل منصة، ولا تتداول أبدًا بأموال لا تحتمل خسارتها. الإخلاء الكامل في [disclaimer](../../../DISCLAIMER.md).</sub>