---
name: run-e2e
description: >-
  Bring up the full local stack and run the Playwright end-to-end suite for the
  syllable-sisyphus monorepo (mongo + dragonfly infra, Go API devserver, API-level
  Playwright tests against /api/auth/*). Use when the user wants to run the e2e
  tests, exercise the whole stack against a real browser toolchain, or verify the
  auth flow end-to-end. Trigger phrases: "run e2e", "run the playwright tests",
  "запусти e2e", "прогони e2e", "end-to-end tests", "e2e suite". Prefer this over
  wiring up docker compose + devserver + playwright by hand.
compatibility: >-
  Linux/macOS with bash, Docker (with the `docker compose` plugin; podman-compose
  / docker-compose also work), Go 1.25+, and Node 20+. Docker must be running —
  the suite needs Mongo + Dragonfly. Ports 3000 (API) and 27018/6379 (infra) must
  be free or already serving this stack.
---

# End-to-end tests for syllable-sisyphus

Brings up infra, the Go API devserver, and the Vite frontend, then runs the full
Playwright suite (`apps/web/e2e`): the **API-level** specs drive `/api/*` via
Playwright's `request` fixture, and the **UI** specs (`e2e/ui/*`) drive a real
browser page against the running frontend. One command, safe cleanup.

## Dispatch

```bash
<skill-dir>/scripts/run_e2e.sh [--reuse-servers] [--keep-servers] [--no-infra] [-- <playwright args>]
```

| Flag              | Effect                                                                 |
| ----------------- | ---------------------------------------------------------------------- |
| `--reuse-servers` | Skip starting a devserver if `:3000` already reports `{"status":"ok"}` |
| `--keep-servers`  | Leave the devserver this script started running after the tests finish |
| `--no-infra`      | Assume Docker infra is already up; skip `docker compose up`             |
| `-- <args>`       | Pass everything after `--` to `playwright test`                         |

Default Playwright args: `--project=chromium --reporter=line`.

## What it does

1. `docker compose up -d mongo dragonfly` (idempotent — a running stack is left alone).
2. Starts `go run ./cmd/devserver` (:3000) **in its own process group** and polls
   `/api/health` until it reports `ok` (loud timeout otherwise).
3. Starts `npm run dev` (Vite, :5173) **in its own process group** and polls the
   port until it answers.
4. Installs the Playwright chromium browser if missing.
5. Runs `E2E_API_URL=http://localhost:3000 E2E_FRONTEND_URL=http://localhost:5173
   npx playwright test` from `apps/web`.

Cleanup is surgical: a `trap ... EXIT` kills **only** the devserver and Vite
process groups this script launched. It never `pkill`s by bare word, so other
Mongo/Node/dev processes on the machine are safe.

Both the API-level and the UI specs run: exporting `E2E_FRONTEND_URL` lets the UI
page specs (`e2e/ui/*`, e.g. the login → dashboard flow) `page.goto` the running
frontend; without it those specs skip themselves.

## When to use which skill

- **`run-e2e`** (this skill): whole stack + real browser toolchain — the API-level
  contracts plus the UI flows (login → dashboard) end to end. Slower; needs Docker.
- **`local-dev`**: the everyday loop — `up`/`down`/`dev`/`build`/`test` and the
  fast Go unit suite (`make test`, no Docker). Reach for it first for routine
  build/test work; reach for `run-e2e` when you specifically want the e2e suite.

## Examples

```bash
<skill-dir>/scripts/run_e2e.sh                              # full suite, chromium
<skill-dir>/scripts/run_e2e.sh -- e2e/auth/register.spec.ts # one spec
<skill-dir>/scripts/run_e2e.sh --reuse-servers              # against a running stack
```
