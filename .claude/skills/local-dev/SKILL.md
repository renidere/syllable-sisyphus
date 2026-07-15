---
name: local-dev
description: >-
  Bring up local development infrastructure and run common tasks for the
  syllable-sisyphus monorepo (Go API + SvelteKit web + Python audio workers +
  MongoDB/Dragonfly). Use whenever the user wants to start or stop the local
  infra, run the dev servers or workers, build, or run tests. Trigger phrases:
  "start the app", "spin up local infra", "подними инфру", "запусти приложение",
  "run the dev server", "run the workers", "run the tests", "запусти тесты",
  "build the app". Prefer this over reconstructing docker compose / make commands
  by hand.
compatibility: >-
  Linux/macOS with bash, Docker (with the `docker compose` plugin), Go 1.25+,
  Node 20+, and Python 3.11+. Docker must be running for `up`/`down`/`dev`.
---

# Local development for syllable-sisyphus

Thin wrapper over the repo `Makefile` and `docker compose` for the everyday loop.
Each action prints a status line and exits non-zero on failure.

## Dispatch

```bash
<skill-dir>/scripts/local-dev.sh <subcommand> [--dry-run]
```

`--dry-run` prints the exact commands (prefixed `DRY-RUN:`) and runs nothing — use
it to preview before touching Docker.

## Subcommands

| Subcommand    | Runs                                              |
| ------------- | ------------------------------------------------- |
| `setup`       | `go mod download` + `npm install` + venv + `.env` |
| `up` / `down` | `docker compose up -d` / `down` (mongo+dragonfly)  |
| `dev`         | `make dev` — API :3000 + web :5173 + workers       |
| `dev-api`     | Go devserver alone (:3000)                        |
| `dev-web`     | SvelteKit dev server alone (:5173)                |
| `dev-workers` | the Python workers                                |
| `build`       | `make build`                                      |
| `test`        | `make test` (Go tests)                            |
| `lint`        | `make lint` (`go vet`)                            |

## First run

```bash
<skill-dir>/scripts/local-dev.sh setup
<skill-dir>/scripts/local-dev.sh up
<skill-dir>/scripts/local-dev.sh dev
```

Then `curl localhost:3000/api/health` should return `{"status":"ok"}` and
`http://localhost:5173` shows the API health status.
