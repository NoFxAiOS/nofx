# 📦 文档迁移指南

**语言：** [English](MIGRATION_GUIDE.md) | [中文](MIGRATION_GUIDE.zh-CN.md)

## 发生了什么变化？

NOFX 文档已重新组织到结构化的 `docs/` 目录中，以便更好地组织和导航。

## 🗺️ 文件位置（旧 → 新）

### 部署指南
- `DOCKER_DEPLOY.en.md` → `docs/getting-started/docker-deploy.en.md`
- `DOCKER_DEPLOY.md` → `docs/getting-started/docker-deploy.zh-CN.md`
- `CUSTOM_API.md` → `docs/getting-started/custom-api.md`

### 社区文档
- `HOW_TO_POST_BOUNTY.md` → `docs/community/bounty-guide.md`
- `INTEGRATION_BOUNTY_HYPERLIQUID.md` → `docs/community/bounty-hyperliquid.md`
- `INTEGRATION_BOUNTY_ASTER.md` → `docs/community/bounty-aster.md`

### 国际化
- `README.zh-CN.md` → `docs/i18n/zh-CN/README.md`
- `README.ru.md` → `docs/i18n/ru/README.md`
- `README.uk.md` → `docs/i18n/uk/README.md`
- `常见问题.md` → `docs/guides/faq.zh-CN.md`

### 根目录（不变）
这些文件保留在根目录中以便 GitHub 识别：
- `README.md` ✅（保留在根目录）
- `LICENSE` ✅（保留在根目录）
- `CONTRIBUTING.md` ✅（保留在根目录）
- `CODE_OF_CONDUCT.md` ✅（保留在根目录）
- `SECURITY.md` ✅（保留在根目录）

## 🎯 为什么要进行此更改？

### 之前（❌ 问题）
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
└── ...（根目录中有 15+ 个 markdown 文件！）
```

**问题：**
- 😵 太杂乱（根目录中有 15+ 个文件）
- 🔍 难以找到特定文档
- 🌍 语言混杂
- 📚 没有清晰的组织结构

### 之后（✅ 优势）
```
nofx/
├── README.md              # 项目主页
├── LICENSE                # 法律文件（GitHub 需要放在这里）
├── CONTRIBUTING.md        # GitHub 自动链接
├── CODE_OF_CONDUCT.md     # GitHub 自动链接
├── SECURITY.md            # GitHub 自动链接
│
└── docs/                  # 📚 文档中心
    ├── README.md          # 文档首页
    ├── getting-started/   # 🚀 设置指南
    ├── guides/            # 📘 用户指南
    ├── community/         # 👥 贡献文档
    ├── i18n/              # 🌍 翻译
    └── architecture/      # 🏗️ 技术文档
```

**优势：**
- ✅ 干净的根目录
- ✅ 逻辑分类
- ✅ 易于导航
- ✅ 可扩展的结构
- ✅ 专业的外观

## 📚 新的文档结构

### 根级别
GitHub 需要看到的文件：
- `README.md` - 主项目页面
- `LICENSE` - 开源许可证
- `CONTRIBUTING.md` - 贡献者指南
- `CODE_OF_CONDUCT.md` - 社区标准
- `SECURITY.md` - 安全政策

### docs/ 级别

**导航：**
- `docs/README.md` - **从这里开始！** 主文档中心

**分类：**

1. **`getting-started/`** - 部署和设置
   - Docker 部署（EN/中文）
   - 自定义 API 配置

2. **`guides/`** - 使用指南和教程
   - FAQ（中文）
   - 故障排除（计划中）
   - 配置示例（计划中）

3. **`community/`** - 贡献和赏金
   - 赏金指南
   - 活跃赏金任务
   - 贡献者认可

4. **`i18n/`** - 国际翻译
   - `zh-CN/` - 简体中文
   - `ru/` - 俄语
   - `uk/` - 乌克兰语

5. **`architecture/`** - 技术文档
   - 系统设计（计划中）
   - API 参考（计划中）
   - 数据库模式（计划中）

## 🔗 更新您的链接

### 如果您收藏了旧链接：

| 旧链接 | 新链接 |
|----------|----------|
| `DOCKER_DEPLOY.en.md` | `docs/getting-started/docker-deploy.en.md` |
| `README.zh-CN.md` | `docs/i18n/zh-CN/README.md` |
| `HOW_TO_POST_BOUNTY.md` | `docs/community/bounty-guide.md` |

### 如果您在自己的文档中添加了链接：

**更新相对链接：**
```markdown
<!-- 旧 -->
[Docker 部署](DOCKER_DEPLOY.en.md)

<!-- 新 -->
[Docker 部署](docs/getting-started/docker-deploy.en.md)
```

**GitHub URL 会自动重定向！**
- 旧：`github.com/NoFxAiOS/nofx/blob/main/DOCKER_DEPLOY.en.md`
- 将重定向到：`github.com/.../docs/getting-started/docker-deploy.en.md`

## 🛠️ 给贡献者

### 克隆/拉取最新版本

```bash
# 拉取最新更改
git pull origin dev

# 您的旧书签仍然有效！
# Git 跟踪了文件移动（git mv）
```

### 查找文档

**使用导航中心：**
1. 从 [docs/README.md](README.md) 开始
2. 按类别浏览
3. 使用快速导航部分

**或搜索：**
```bash
# 查找所有 markdown 文档
find docs -name "*.md"

# 搜索内容
grep -r "keyword" docs/
```

### 添加新文档

**遵循结构：**

```bash
# 入门指南
docs/getting-started/your-guide.md

# 用户指南
docs/guides/your-tutorial.md

# 社区文档
docs/community/your-doc.md

# 翻译
docs/i18n/ja/README.md  # 日语示例
```

**更新导航：**
- 在相关类别的 README 中添加链接
- 添加到 `docs/README.md` 主中心

## 📝 提交消息

此重组的提交消息为：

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

## 🆘 需要帮助？

**找不到文档？**
1. 查看 [docs/README.md](README.md) 导航中心
2. 搜索 GitHub 仓库
3. 在 [Telegram](https://t.me/nofx_dev_community) 中提问

**链接失效？**
- 在 [GitHub Issues](https://github.com/NoFxAiOS/nofx/issues) 中报告
- 我们会尽快修复！

**想要贡献文档？**
- 查看 [贡献指南](../CONTRIBUTING.md)
- 查看 [docs/community/](community/README.md)

---

**迁移日期：** 2025-11-01
**维护者：** Tinkle Community

[← 返回文档首页](README.md)
