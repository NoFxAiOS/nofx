# 📦 ドキュメント移行ガイド

## 変更点

NOFX のドキュメントは、より良い整理とナビゲーションのために構造化された `docs/` ディレクトリへ再編されました。

## 🗺️ ファイルの場所（旧 → 新）

### デプロイガイド
- `DOCKER_DEPLOY.en.md` → `docs/getting-started/docker-deploy.en.md`
- `DOCKER_DEPLOY.md` → `docs/getting-started/docker-deploy.zh-CN.md`
- `CUSTOM_API.md` → `docs/getting-started/custom-api.md`

### コミュニティドキュメント
- `HOW_TO_POST_BOUNTY.md` → `docs/community/bounty-guide.md`
- `INTEGRATION_BOUNTY_HYPERLIQUID.md` → `docs/community/bounty-hyperliquid.md`
- `INTEGRATION_BOUNTY_ASTER.md` → `docs/community/bounty-aster.md`

### 国際化
- `README.zh-CN.md` → `docs/i18n/zh-CN/README.md`
- `README.ru.md` → `docs/i18n/ru/README.md`
- `README.uk.md` → `docs/i18n/uk/README.md`
- `常见问题.md` → `docs/guides/faq.zh-CN.md`

### ルートディレクトリ（変更なし）
GitHub の認識のためにルートに留まります：
- `README.md` ✅（ルートに留まる）
- `LICENSE` ✅（ルートに留まる）
- `CONTRIBUTING.md` ✅（ルートに留まる）
- `CODE_OF_CONDUCT.md` ✅（ルートに留まる）
- `SECURITY.md` ✅（ルートに留まる）

## 🎯 なぜこの変更を行ったのか

### 変更前（❌ 問題点）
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
└── ... (ルートに15個以上のマークダウンファイル！)
```

**問題点：**
- 😵 散らかりすぎ（ルートに15個以上のファイル）
- 🔍 特定のドキュメントが見つかりにくい
- 🌍 言語が混在
- 📚 明確な整理がない

### 変更後（✅ 利点）
```
nofx/
├── README.md              # プロジェクトホームページ
├── LICENSE                # ライセンス（GitHub での認識に必要）
├── CONTRIBUTING.md        # GitHub が自動リンク
├── CODE_OF_CONDUCT.md     # GitHub が自動リンク
├── SECURITY.md            # GitHub が自動リンク
│
└── docs/                  # 📚 ドキュメントハブ
    ├── README.md          # ドキュメントホーム
    ├── getting-started/   # 🚀 セットアップガイド
    ├── guides/            # 📘 ユーザーガイド
    ├── community/         # 👥 コントリビューションドキュメント
    ├── i18n/              # 🌍 翻訳
    └── architecture/      # 🏗️ 技術ドキュメント
```

**利点：**
- ✅ クリーンなルートディレクトリ
- ✅ 論理的な分類
- ✅ 簡単なナビゲーション
- ✅ スケーラブルな構造
- ✅ プロフェッショナルな外観

## 📚 新しいドキュメント構造

### ルートレベル
GitHub が認識する必要があるファイル：
- `README.md` - メインプロジェクトページ
- `LICENSE` - オープンソースライセンス
- `CONTRIBUTING.md` - コントリビューターガイド
- `CODE_OF_CONDUCT.md` - コミュニティ規約
- `SECURITY.md` - セキュリティポリシー

### docs/ レベル

**ナビゲーション：**
- `docs/README.md` - **ここから始めてください！** メインドキュメントハブ

**カテゴリ：**

1. **`getting-started/`** - デプロイとセットアップ
   - Docker デプロイ（EN/中文）
   - カスタム API 設定

2. **`guides/`** - 使用ガイドとチュートリアル
   - FAQ（中文）
   - トラブルシューティング（予定）
   - 設定例（予定）

3. **`community/`** - コントリビューションとバウンティ
   - バウンティガイド
   - 進行中のバウンティタスク
   - コントリビューターの認定

4. **`i18n/`** - 国際翻訳
   - `zh-CN/` - 簡体字中国語
   - `ru/` - ロシア語
   - `uk/` - ウクライナ語

5. **`architecture/`** - 技術ドキュメント
   - システム設計（予定）
   - API リファレンス（予定）
   - データベーススキーマ（予定）

## 🔗 リンクの更新

### 古いリンクをブックマークしている場合：

| 古いリンク | 新しいリンク |
|----------|----------|
| `DOCKER_DEPLOY.en.md` | `docs/getting-started/docker-deploy.en.md` |
| `README.zh-CN.md` | `docs/i18n/zh-CN/README.md` |
| `HOW_TO_POST_BOUNTY.md` | `docs/community/bounty-guide.md` |

### 自分のドキュメントにリンクしている場合：

**相対リンクを更新してください：**
```markdown
<!-- 旧 -->
[Docker Deployment](DOCKER_DEPLOY.en.md)

<!-- 新 -->
[Docker Deployment](docs/getting-started/docker-deploy.en.md)
```

**GitHub URL は自動的にリダイレクトされます！**
- 旧: `github.com/NoFxAiOS/nofx/blob/main/DOCKER_DEPLOY.en.md`
- リダイレクト先: `github.com/.../docs/getting-started/docker-deploy.en.md`

## 🛠️ コントリビューター向け

### 最新の変更を取得

```bash
# 最新の変更を取得
git pull origin dev

# 古いブックマークはまだ動作します！
# Git がファイルの移動を追跡しています（git mv）
```

### ドキュメントを探す

**ナビゲーションハブを使用：**
1. [docs/README.md](README.md) から始める
2. カテゴリ別に閲覧
3. クイックナビゲーションセクションを使用

**または検索：**
```bash
# すべてのマークダウンドキュメントを検索
find docs -name "*.md"

# コンテンツを検索
grep -r "keyword" docs/
```

### 新しいドキュメントを追加

**構造に従ってください：**

```bash
# 入門ガイド
docs/getting-started/your-guide.md

# ユーザーガイド
docs/guides/your-tutorial.md

# コミュニティドキュメント
docs/community/your-doc.md

# 翻訳
docs/i18n/ja/README.md  # 日本語の例
```

**ナビゲーションを更新：**
- 関連するカテゴリの README にリンクを追加
- `docs/README.md` メインハブに追加

## 📝 コミットメッセージ

この再編成は以下の内容でコミットされました：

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

## 🆘 お困りの場合

**ドキュメントが見つからない場合：**
1. [docs/README.md](README.md) ナビゲーションハブを確認
2. GitHub リポジトリを検索
3. [Telegram](https://t.me/nofx_dev_community) で質問

**リンクが壊れている場合：**
- [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues) で報告
- できるだけ早く修正します！

**ドキュメントにコントリビュートしたい場合：**
- [コントリビューティングガイド](../CONTRIBUTING.md) を参照
- [docs/community/](community/README.md) を確認

---

**移行日:** 2025-11-01
**メンテナー:** Tinkle Community

[← ドキュメントホームに戻る](README.md)
