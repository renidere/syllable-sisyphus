# Tech stack & commands

## Versions

| Tier    | Tech                                                        |
| ------- | ---------------------------------------------------------- |
| Web     | SvelteKit 2 · Svelte 5 · Vite 6 · TypeScript · adapter-node |
| API     | Go 1.25 · chi v5 · mongo-driver/v2 · go-redis v9 · caarlos0/env v11 |
| Auth    | golang-jwt/jwt/v5 (HS256 access tokens) · golang.org/x/crypto (bcrypt) |
| Workers | Python 3.11+ · redis-py · (later: ffmpeg, faster-whisper, librosa, MFA) |
| Infra   | MongoDB 8 · Dragonfly (Redis) · Ollama (opt-in) · Docker Compose |
| Testing | Go stdlib `testing` · testcontainers-go (+ mongodb module) · @playwright/test |

## Layout

```
apps/api    Go module `syllable/api`  (cmd/{devserver,server,worker}, internal/*, pkg/config)
apps/web    SvelteKit app `syllable-web`
workers     Python workers + shared consumer.py + .venv
data        exercises/ (committed), recordings/ + analysis/ (git-ignored)
```

## Command reference

Everything runs through the `Makefile` (or the
[`local-dev`](../.claude/skills/local-dev/SKILL.md) skill).

| Command                 | What it does                                       |
| ----------------------- | -------------------------------------------------- |
| `make up` / `down`      | start / stop docker infra (mongo + dragonfly)      |
| `make dev`              | API :3000 + web :5173 + Python workers together    |
| `make dev-api`          | Go devserver alone (`go run ./cmd/devserver`)      |
| `make dev-web`          | SvelteKit dev server alone (`npm run dev`)          |
| `make dev-workers`      | the Python workers (`workers/dev-all.sh`)          |
| `make build`            | `go build ./...` + `npm run build`                 |
| `make test`             | fast Go unit tests (`go test ./...`) — **no Docker** |
| `make test-integration` | Go integration tests (`go test -tags integration ./...`) — testcontainers Mongo, **needs Docker** |
| `make lint`             | `go vet ./...`                                     |

**Two test layers** (see [testing.md](./testing.md)): `make test` is the fast default
and touches no Docker; `make test-integration` spins up a real Mongo via
testcontainers and requires Docker. The Playwright API-level E2E suite runs via the
[`run-e2e`](../.claude/skills/run-e2e/SKILL.md) skill (needs `make up` + the
devserver, i.e. Docker) or `cd apps/web && E2E_API_URL=http://localhost:3000 npx
playwright test`.

The local LLM is opt-in: `docker compose --profile llm up` starts Ollama; otherwise
the app uses the in-process emulator (`LLM_EMULATOR=true`).

## First run

```sh
cp .env.example .env
python3 -m venv workers/.venv && workers/.venv/bin/pip install -r workers/requirements.txt
(cd apps/web && npm install)
make up
make dev
```

Verify: `curl localhost:3000/api/health` → `{"status":"ok"}`, and
`http://localhost:5173` shows the API health status.
