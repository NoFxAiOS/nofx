# 前端开发指南

本文说明如何从零开始的 Fork 安装依赖并运行前端检查。整体贡献流程见 [CONTRIBUTING.md](../../CONTRIBUTING.md)（英文）。

## 前置条件

- **Node.js 24**（前端 CI 与 Docker 构建使用的版本）——用 `node --version` 检查
- npm（随 Node.js 附带）
- Git

CI 在 `.github/workflows/planning.yml` 与 `.github/workflows/pr-checks-comment.yml` 中运行同样的前端命令。

## 1. 初始化图表子模块（在仓库根目录执行）

前端图表资源位于一个 Git 子模块中。克隆时请带上子模块：

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
```

或在已有克隆中，在仓库根目录执行：

```bash
git submodule update --init web/vendor/charting
```

为什么重要：`npm run dev` 和 `npm run build` 都会先运行 `web/scripts/prepare-charting.mjs`（`web/package.json` 中的 `predev`/`prebuild` hooks）。缺少图表源码时它会报错退出：

```text
Error: Chart source missing. Run git submodule update --init web/vendor/charting before building NOFX.
```

**没有访问权限？** 如果子模块克隆失败（认证/权限问题），在解决访问问题之前无法构建或启动前端——请先修复该子模块的 GitHub 访问权限，或先做不需要图表资源的后端/文档工作。

## 2. 安装依赖（在 web/ 目录）

npm 命令在 `web/` 目录内执行：

```bash
cd web
npm install
```

## 3. 运行检查

| 命令（在 `web/` 内执行） | 作用 | 是否能跑完 |
|---|---|---|
| `npm test` | `vitest run`（单元/组件测试） | ✅ 能 |
| `npm run build` | `tsc && vite build`（类型检查 + 生产构建；会先运行 prepare-charting） | ✅ 能 |
| `npm run lint` | 对 web 源码运行 ESLint | ✅ 能 |
| `npm run format:check` | Prettier 检查 | ✅ 能 |
| `npm run dev` | Vite 开发服务器（http://localhost:3000） | ⚠️ 长时间运行——用 Ctrl+C 停止 |

Git 与子模块命令在仓库根目录执行；npm 命令在 `web/` 内执行。

## 故障排查

- **`Chart source missing`** —— 在仓库根目录运行 `git submodule update --init web/vendor/charting`（见步骤 1），然后重试。
- **Node 版本不对** —— 前端 CI 使用 Node 24，旧版本可能因当前工具链失败。请升级 Node 并重新安装（在 `web/` 内删除 `node_modules` 后重新 `npm install`）。
- **构建时 `tsc` 报错** —— 是已报告文件中的类型错误；`npm run build` 会在打包前故意先做类型检查。
