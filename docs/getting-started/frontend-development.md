# Frontend Development Guide

How to install dependencies and run the frontend checks from a fresh fork. For the overall contributor workflow, see [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Prerequisites

- **Node.js 24** (the version used by the frontend CI jobs and Docker build) - check with `node --version`
- npm (bundled with Node.js)
- Git

CI runs these same frontend commands in `.github/workflows/planning.yml` and `.github/workflows/pr-checks-comment.yml`.

## 1. Initialize the charting submodule (repository root)

The frontend charting assets live in a Git submodule. Clone with submodules:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
```

...or, in an existing clone, from the repository root:

```bash
git submodule update --init web/vendor/charting
```

Why this matters: `npm run dev` and `npm run build` both run `web/scripts/prepare-charting.mjs` first (the `predev`/`prebuild` hooks in `web/package.json`). Without the charting source it exits with:

```text
Error: Chart source missing. Run git submodule update --init web/vendor/charting before building NOFX.
```

**Missing access?** If the submodule clone fails (authentication/permission), you cannot build or start the frontend until the access problem is resolved - fix the GitHub access for the submodule, or work on backend/docs changes that do not need the charting assets.

## 2. Install dependencies (web/)

npm commands run inside the `web/` directory:

```bash
cd web
npm install
```

## 3. Run the checks

| Command (in `web/`) | What it does | Runs to completion? |
|---|---|---|
| `npm test` | `vitest run` (unit/component tests) | ✅ Yes |
| `npm run build` | `tsc && vite build` (typecheck + production build; runs prepare-charting first) | ✅ Yes |
| `npm run lint` | ESLint over the web sources | ✅ Yes |
| `npm run format:check` | Prettier check | ✅ Yes |
| `npm run dev` | Vite dev server (http://localhost:3000) | ⚠️ Long-running - stop with Ctrl+C |

Git and submodule commands run at the repository root; npm commands run in `web/`.

## Troubleshooting

- **`Chart source missing`** - run `git submodule update --init web/vendor/charting` from the repository root (step 1), then retry.
- **Wrong Node version** - frontend CI uses Node 24; older Node versions can fail on current tooling. Upgrade Node and reinstall (`rm -rf node_modules` in `web/`, then `npm install`).
- **`tsc` errors during build** - they are type errors in the reported files; `npm run build` intentionally typechecks before bundling.
