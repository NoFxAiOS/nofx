# PR 标题指南

## 📋 概述

我们使用 **Conventional Commits**（约定式提交）格式来保持 PR 标题的一致性，但这是**推荐**而非强制要求。它不会阻止你的 PR 被合并。

## ✅ 推荐格式

```
type(scope): description
```

### 示例

```
feat(trader): add new trading strategy
fix(api): resolve authentication issue
docs: update README
chore(deps): update dependencies
ci(workflow): improve GitHub Actions
```

---

## 📖 详细指南

### Type（类型）- 必填

描述变更的类型：

| 类型 | 描述 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat(trader): add stop-loss feature` |
| `fix` | 修复缺陷 | `fix(api): handle null response` |
| `docs` | 文档变更 | `docs: update installation guide` |
| `style` | 代码格式化（不涉及功能变更） | `style: format code with prettier` |
| `refactor` | 代码重构（既不是新功能也不是修复） | `refactor(exchange): simplify connection logic` |
| `perf` | 性能优化 | `perf(ai): optimize prompt processing` |
| `test` | 添加或修改测试 | `test(trader): add unit tests` |
| `chore` | 构建流程或辅助工具变更 | `chore: update dependencies` |
| `ci` | CI/CD 相关变更 | `ci: add test coverage report` |
| `security` | 安全修复 | `security: update vulnerable dependencies` |
| `build` | 构建系统或外部依赖变更 | `build: upgrade webpack to v5` |

### Scope（范围）- 可选

描述变更影响的范围：

| 范围 | 描述 |
|------|------|
| `exchange` | 交易所相关 |
| `trader` | 交易器/交易策略 |
| `ai` | AI 模型相关 |
| `api` | API 接口 |
| `ui` | 用户界面 |
| `frontend` | 前端代码 |
| `backend` | 后端代码 |
| `security` | 安全相关 |
| `deps` | 依赖项 |
| `workflow` | GitHub Actions 工作流 |
| `github` | GitHub 配置 |
| `actions` | GitHub Actions |
| `config` | 配置文件 |
| `docker` | Docker 相关 |
| `build` | 构建相关 |
| `release` | 发布相关 |

**注意：** 如果变更涉及多个范围，可以省略 scope 或选择最相关的一个。

### Description（描述）- 必填

- 使用现在时（"add" 而不是 "added"）
- 以小写字母开头
- 末尾不加句号
- 简洁描述变更内容

---

## 🎯 完整示例

### ✅ 好的 PR 标题

```
feat(trader): add risk management system
fix(exchange): resolve connection timeout issue
docs: add API documentation for trading endpoints
style: apply consistent code formatting
refactor(ai): simplify prompt processing logic
perf(backend): optimize database queries
test(api): add integration tests for auth
chore(deps): update TypeScript to 5.0
ci(workflow): add automated security scanning
security(api): fix SQL injection vulnerability
build(docker): optimize Docker image size
```

### ⚠️ 需要改进的标题

| 不好的标题 | 问题 | 改进后 |
|-----------|------|--------|
| `update code` | 过于模糊 | `refactor(trader): simplify order execution logic` |
| `Fixed bug` | 首字母大写，不够具体 | `fix(api): handle edge case in login` |
| `Add new feature.` | 有句号，不够具体 | `feat(ui): add dark mode toggle` |
| `changes` | 不符合格式 | `chore: update dependencies` |
| `feat: Added new trading algo` | 时态错误 | `feat(trader): add new trading algorithm` |

---

## 🤖 自动检查行为

### 当 PR 标题不符合格式时

1. **不会阻止合并** ✅
   - 检查被标记为"建议性"
   - PR 仍然可以被审核和合并

2. **提供友好提醒** 💬
   - 机器人会在 PR 上发表评论
   - 提供格式指导和示例
   - 建议如何改进标题

3. **可以随时更新** 🔄
   - 更新 PR 标题后重新检查
   - 无需关闭并重新打开 PR

### 评论示例

如果你的 PR 标题是 `update workflow`，你会收到如下评论：

```markdown
## ⚠️ PR Title Format Suggestion

Your PR title doesn't follow the Conventional Commits format,
but this won't block your PR from being merged.

**Current title:** `update workflow`

**Recommended format:** `type(scope): description`

### Valid types:
feat, fix, docs, style, refactor, perf, test, chore, ci, security, build

### Common scopes (optional):
exchange, trader, ai, api, ui, frontend, backend, security, deps,
workflow, github, actions, config, docker, build, release

### Examples:
- feat(trader): add new trading strategy
- fix(api): resolve authentication issue
- docs: update README
- chore(deps): update dependencies
- ci(workflow): improve GitHub Actions

**Note:** This is a suggestion to improve consistency.
Your PR can still be reviewed and merged.
```

---

## 🔧 配置详情

### 支持的类型

在 `.github/workflows/pr-checks.yml` 中配置：

```yaml
types: |
  feat
  fix
  docs
  style
  refactor
  perf
  test
  chore
  ci
  security
  build
```

### 支持的范围

```yaml
scopes: |
  exchange
  trader
  ai
  api
  ui
  frontend
  backend
  security
  deps
  workflow
  github
  actions
  config
  docker
  build
  release
```

### 添加新的范围

如果你需要添加新的范围：

1. 将其添加到 `.github/workflows/pr-checks.yml` 的 `scopes` 部分
2. 更新 `.github/workflows/pr-checks-run.yml` 中的正则表达式（可选）
3. 更新本文档

---

## 📚 为什么要使用 Conventional Commits？

### 好处

1. **自动化变更日志** 📝
   - 自动生成版本变更日志
   - 清晰分类不同类型的变更

2. **语义化版本控制** 🔢
   - `feat` → MINOR 版本（1.1.0）
   - `fix` → PATCH 版本（1.0.1）
   - `BREAKING CHANGE` → MAJOR 版本（2.0.0）

3. **更好的可读性** 👀
   - 一目了然地了解 PR 的目的
   - 更容易浏览 Git 历史记录

4. **团队协作** 🤝
   - 统一的提交风格
   - 减少沟通成本

### 示例：自动生成的变更日志

```markdown
## v1.2.0 (2025-11-02)

### Features
- **trader**: add risk management system (#123)
- **ui**: add dark mode toggle (#125)

### Bug Fixes
- **api**: resolve authentication issue (#124)
- **exchange**: fix connection timeout (#126)

### Documentation
- update API documentation (#127)
```

---

## 🎓 学习资源

- **Conventional Commits：** https://www.conventionalcommits.org/
- **Angular 提交指南：** https://github.com/angular/angular/blob/main/CONTRIBUTING.md#commit
- **语义化版本控制：** https://semver.org/

---

## ❓ 常见问题

### 问：我必须遵循这个格式吗？

**答：** 不必。这是推荐而非强制要求。它不会阻止你的 PR 被合并。但是，遵循该格式可以提高项目的可维护性。

### 问：如果我忘记了怎么办？

**答：** 机器人会在 PR 评论中提醒你。你可以随时更新标题。

### 问：一个 PR 中可以包含多种类型的变更吗？

**答：** 可以，但建议：
- 选择最重要的类型
- 或者考虑拆分为多个 PR（更易于审核）

### 问：可以省略 scope 吗？

**答：** 可以。`requireScope: false` 表示 scope 是可选的。

示例：`docs: update README`（不写 scope 也没没问题）

### 问：如何添加新的类型或范围？

**答：** 提交 PR 修改 `.github/workflows/pr-checks.yml`，并在本指南中记录新条目的用途。

### 问：如何表示 Breaking Changes（不兼容变更）？

**答：** 在描述中添加 `BREAKING CHANGE:` 或在类型后添加 `!`：

```
feat!: remove deprecated API
feat(api)!: change authentication method

BREAKING CHANGE: The old /auth endpoint is removed
```

---

## 📊 统计

想查看项目中提交类型的分布？运行：

```bash
git log --oneline --no-merges | \
  grep -oE '^[a-f0-9]+ (feat|fix|docs|style|refactor|perf|test|chore|ci|security|build)' | \
  cut -d' ' -f2 | sort | uniq -c | sort -rn
```

---

## ✅ 快速检查清单

提交 PR 前，请检查你的标题是否：

- [ ] 包含有效的类型（feat、fix、docs 等）
- [ ] 以小写字母开头
- [ ] 使用现在时（"add" 而不是 "added"）
- [ ] 简洁（最好在 50 个字符以内）
- [ ] 准确描述变更内容

**记住：** 这些是建议，不是硬性要求！
