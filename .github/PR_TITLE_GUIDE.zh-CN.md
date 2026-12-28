# PR 标题指南

## 📋 概述

我们使用 **Conventional Commits** 规范来保持 PR 标题的一致性，但这是**建议性**的，而非强制要求，不会阻止你的 PR 被合并。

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

## 📖 详细说明

### Type（类型）- 必填

描述变更的类型：

| 类型 | 说明 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat(trader): add stop-loss feature` |
| `fix` | 修复缺陷 | `fix(api): handle null response` |
| `docs` | 文档变更 | `docs: update installation guide` |
| `style` | 代码格式调整（不改变功能） | `style: format code with prettier` |
| `refactor` | 代码重构（既非新功能也非修复） | `refactor(exchange): simplify connection logic` |
| `perf` | 性能优化 | `perf(ai): optimize prompt processing` |
| `test` | 新增或修改测试 | `test(trader): add unit tests` |
| `chore` | 构建流程或辅助工具变更 | `chore: update dependencies` |
| `ci` | CI/CD 相关变更 | `ci: add test coverage report` |
| `security` | 安全修复 | `security: update vulnerable dependencies` |
| `build` | 构建系统或外部依赖变更 | `build: upgrade webpack to v5` |

### Scope（范围）- 可选

描述变更所影响的模块：

| 范围 | 说明 |
|------|------|
| `exchange` | 交易所相关 |
| `trader` | 交易员 / 交易策略 |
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

**说明：** 如果变更涉及多个范围，可以省略 scope，或选择与变更最相关的一个。

### Description（描述）- 必填

- 使用一般现在时（用 `add` 而非 `added`）
- 首字母小写
- 末尾不要加句号
- 简洁地描述改动内容

---

## 🎯 完整示例

### ✅ 推荐 PR 标题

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

| 不佳标题 | 问题 | 改进后 |
|----------|------|--------|
| `update code` | 过于笼统 | `refactor(trader): simplify order execution logic` |
| `Fixed bug` | 首字母大写、不具体 | `fix(api): handle edge case in login` |
| `Add new feature.` | 带句号、不具体 | `feat(ui): add dark mode toggle` |
| `changes` | 未遵循格式 | `chore: update dependencies` |
| `feat: Added new trading algo` | 时态错误 | `feat(trader): add new trading algorithm` |

---

## 🤖 自动检查行为

### 当 PR 标题不符合格式时

1. **不会阻止合并** ✅
   - 该检查被标记为「提示性」（advisory）
   - PR 依然可以被审阅和合并

2. **给出友好提醒** 💬
   - 机器人会在 PR 中留言
   - 提供格式说明与示例
   - 建议如何改进标题

3. **随时可以修改** 🔄
   - 修改 PR 标题后会重新检查
   - 无需关闭并重新打开 PR

### 留言示例

如果你的 PR 标题是 `update workflow`，会收到如下留言：

```markdown
## ⚠️ PR 标题格式建议

你的 PR 标题未遵循 Conventional Commits 格式，
但这不会阻止你的 PR 被合并。

**当前标题：** `update workflow`

**推荐格式：** `type(scope): description`

### 有效类型：
feat, fix, docs, style, refactor, perf, test, chore, ci, security, build

### 常用范围（可选）：
exchange, trader, ai, api, ui, frontend, backend, security, deps,
workflow, github, actions, config, docker, build, release

### 示例：
- feat(trader): add new trading strategy
- fix(api): resolve authentication issue
- docs: update README
- chore(deps): update dependencies
- ci(workflow): improve GitHub Actions

**说明：** 这只是为了提升一致性的建议，
你的 PR 仍可被审阅和合并。
```

---

## 🔧 配置详情

### 支持的类型

配置在 `.github/workflows/pr-checks.yml` 中：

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

### 新增范围

如需新增 scope：

1. 在 `.github/workflows/pr-checks.yml` 的 `scopes` 部分添加该项
2. 更新 `.github/workflows/pr-checks-run.yml` 中的正则表达式（可选）
3. 更新本文档

---

## 📚 为什么使用 Conventional Commits？

### 好处

1. **自动生成变更日志** 📝
   - 自动生成版本变更记录
   - 清晰区分不同类型的变更

2. **语义化版本控制** 🔢
   - `feat` → MINOR 版本（1.1.0）
   - `fix` → PATCH 版本（1.0.1）
   - `BREAKING CHANGE` → MAJOR 版本（2.0.0）

3. **可读性更好** 👀
   - 一眼看懂 PR 的用途
   - 更便于浏览 Git 历史

4. **团队协作** 🤝
   - 统一的提交风格
   - 降低沟通成本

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
- **Angular 提交规范：** https://github.com/angular/angular/blob/main/CONTRIBUTING.md#commit
- **语义化版本：** https://semver.org/

---

## ❓ 常见问题

### 问：必须遵循这个格式吗？

**答：** 不必。这是建议而非强制要求，不会阻止你的 PR 被合并。不过遵循该格式有助于提升项目可维护性。

### 问：如果忘记按格式写怎么办？

**答：** 机器人会在 PR 留言中提醒你，你可以随时修改标题。

### 问：一个 PR 里能包含多种类型的变更吗？

**答：** 可以，但建议：
- 选择最重要的一种类型
- 或考虑拆分为多个 PR（更便于审阅）

### 问：可以省略 scope 吗？

**答：** 可以。`requireScope: false` 表示范围为可选项。

示例：`docs: update README`（不带范围完全没问题）

### 问：如何新增类型或范围？

**答：** 提交 PR 修改 `.github/workflows/pr-checks.yml`，并在本指南中说明新增项的含义。

### 问：如何标注破坏性变更（Breaking Changes）？

**答：** 在描述中添加 `BREAKING CHANGE:`，或在类型后加 `!`：

```
feat!: remove deprecated API
feat(api)!: change authentication method

BREAKING CHANGE: The old /auth endpoint is removed
```

---

## 📊 统计

想查看项目中的提交类型分布？运行：

```bash
git log --oneline --no-merges | \
  grep -oE '^[a-f0-9]+ (feat|fix|docs|style|refactor|perf|test|chore|ci|security|build)' | \
  cut -d' ' -f2 | sort | uniq -c | sort -rn
```

---

## ✅ 快速检查清单

提交 PR 前，检查标题是否满足：

- [ ] 包含有效类型（feat、fix、docs 等）
- [ ] 首字母小写
- [ ] 使用一般现在时（用 `add` 而非 `added`）
- [ ] 简洁（建议 50 个字符以内）
- [ ] 准确描述变更内容

**请记住：** 这些是建议，不是硬性要求！
