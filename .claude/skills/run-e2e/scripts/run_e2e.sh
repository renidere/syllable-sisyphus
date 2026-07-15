#!/usr/bin/env bash
# Bring up the local stack and run the API-level Playwright e2e suite.
#
# What it does, and why the shape is what it is:
#   - Infra (mongo + dragonfly) is started via `docker compose up -d` — idempotent,
#     so a stack that is already up is left alone.
#   - The API devserver is started BY THIS SCRIPT in its own process group. A
#     `trap ... EXIT` kills ONLY that group. We never `pkill -f devserver` by bare
#     word: this machine runs other Mongo/dev processes and that would kill them.
#   - Reuse-detection is a health probe (curl), never a process match.
#   - The Playwright chromium browser is installed if missing.
#
# Vite (the SvelteKit frontend) is started BY THIS SCRIPT the same way as the
# devserver — its own process group, killed by the same `trap ... EXIT`. The
# API-level specs (hitting /api/* via Playwright's `request` fixture) don't need
# it, but the UI page specs (e.g. e2e/ui/dashboard.spec.ts) do: they page.goto
# against E2E_FRONTEND_URL, which we export below.
#
# Usage:
#   run_e2e.sh [--reuse-servers] [--keep-servers] [--no-infra] [-- <playwright args>]
#
#   --reuse-servers  Don't start a devserver if :3000 already reports {"status":"ok"}.
#   --keep-servers   Leave the devserver we started running after the tests finish.
#   --no-infra       Assume docker infra is already up; skip `compose up`.
#   -- <args>        Everything after `--` is passed to `playwright test`.
#                    Default args: --project=chromium --reporter=line
#
# Examples:
#   run_e2e.sh                                     # full suite, chromium project
#   run_e2e.sh -- e2e/auth/register.spec.ts        # one spec
#   run_e2e.sh --reuse-servers -- --project=chromium --reporter=line
set -uo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
API_DIR="$REPO_ROOT/apps/api"
WEB_DIR="$REPO_ROOT/apps/web"
API_URL="http://localhost:3000"
WEB_URL="http://localhost:5173"

REUSE_SERVERS=0
KEEP_SERVERS=0
RUN_INFRA=1
PW_ARGS=()

while [[ $# -gt 0 ]]; do
  case "$1" in
    --reuse-servers) REUSE_SERVERS=1; shift ;;
    --keep-servers)  KEEP_SERVERS=1; shift ;;
    --no-infra)      RUN_INFRA=0; shift ;;
    --) shift; PW_ARGS=("$@"); break ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done
[[ ${#PW_ARGS[@]} -eq 0 ]] && PW_ARGS=(--project=chromium --reporter=line)

log()  { printf '\n\033[1;36m==> %s\033[0m\n' "$*"; }
warn() { printf '\033[1;33m[warn] %s\033[0m\n' "$*" >&2; }

# docker compose / podman-compose / docker-compose, whichever exists.
compose() {
  if docker compose version >/dev/null 2>&1; then docker compose "$@";
  elif command -v podman-compose >/dev/null 2>&1; then podman-compose "$@";
  elif command -v docker-compose >/dev/null 2>&1; then docker-compose "$@";
  else echo "no compose command found" >&2; return 1; fi
}

# 200-any: the endpoint answered at all.
http_ok() { curl -s -o /dev/null --max-time 3 "$1"; }
# Health specifically reports ok (devserver up AND Mongo+Redis reachable).
health_ok() { curl -s --max-time 3 "$API_URL/api/health" 2>/dev/null | grep -q '"status":"ok"'; }

wait_for_health() { # timeout_s
  local timeout="${1:-120}" waited=0
  until health_ok; do
    sleep 2; waited=$((waited+2))
    if [[ $waited -ge $timeout ]]; then
      warn "TIMED OUT after ${timeout}s waiting for $API_URL/api/health to report ok."
      warn "Infra down, or Mongo unreachable (health stays 'degraded'). Last devserver log:"
      [[ -f "$API_LOG" ]] && tail -n 30 "$API_LOG" >&2
      return 1
    fi
  done
  log "API devserver healthy ($API_URL/api/health -> ok)"
}

wait_for_web() { # timeout_s — Vite answers on :5173 at all.
  local timeout="${1:-120}" waited=0
  until http_ok "$WEB_URL"; do
    sleep 2; waited=$((waited+2))
    if [[ $waited -ge $timeout ]]; then
      warn "TIMED OUT after ${timeout}s waiting for $WEB_URL (Vite) to answer."
      [[ -f "$WEB_LOG" ]] && tail -n 30 "$WEB_LOG" >&2
      return 1
    fi
  done
  log "Vite frontend up ($WEB_URL)"
}

# --- Surgical server lifecycle -----------------------------------------------
# `go run ./cmd/devserver` compiles then execs a child binary that actually holds
# :3000, so killing the `go run` pid alone leaves the port held. We launch the
# devserver via `setsid` so it leads its own process group, remember that group,
# and on cleanup signal the WHOLE group. This only ever touches the process WE
# started — never another project's Mongo/devserver.
SERVER_PGID=""
API_LOG="$(mktemp -t run-e2e-devserver.XXXXXX.log 2>/dev/null || echo /tmp/run-e2e-devserver.log)"

start_server() {
  log "Starting API devserver (:3000) in its own process group"
  setsid bash -c "cd '$API_DIR' && exec go run ./cmd/devserver" >"$API_LOG" 2>&1 &
  SERVER_PGID=$!   # setsid makes the child a group leader: pgid == this pid
  wait_for_health 120
}

stop_server() {
  [[ -z "$SERVER_PGID" ]] && return 0
  log "Stopping the API devserver we started (process group $SERVER_PGID)"
  kill -TERM "-$SERVER_PGID" 2>/dev/null || true
  local waited=0
  while kill -0 "-$SERVER_PGID" 2>/dev/null; do
    sleep 1; waited=$((waited+1)); [[ $waited -ge 10 ]] && break
  done
  kill -KILL "-$SERVER_PGID" 2>/dev/null || true
  SERVER_PGID=""
}

# Vite gets the identical treatment: `npm run dev` execs a Node child that holds
# :5173, so we launch it via `setsid` (own process group) and signal the WHOLE
# group on cleanup — never touching another project's Node/Vite.
VITE_PGID=""
WEB_LOG="$(mktemp -t run-e2e-vite.XXXXXX.log 2>/dev/null || echo /tmp/run-e2e-vite.log)"

start_vite() {
  log "Starting Vite frontend (:5173) in its own process group"
  setsid bash -c "cd '$WEB_DIR' && exec npm run dev" >"$WEB_LOG" 2>&1 &
  VITE_PGID=$!
  wait_for_web 120
}

stop_vite() {
  [[ -z "$VITE_PGID" ]] && return 0
  log "Stopping the Vite frontend we started (process group $VITE_PGID)"
  kill -TERM "-$VITE_PGID" 2>/dev/null || true
  local waited=0
  while kill -0 "-$VITE_PGID" 2>/dev/null; do
    sleep 1; waited=$((waited+1)); [[ $waited -ge 10 ]] && break
  done
  kill -KILL "-$VITE_PGID" 2>/dev/null || true
  VITE_PGID=""
}

cleanup() {
  if [[ $KEEP_SERVERS -eq 1 && ( -n "$SERVER_PGID" || -n "$VITE_PGID" ) ]]; then
    warn "--keep-servers: leaving devserver (pgid $SERVER_PGID) and Vite (pgid $VITE_PGID) running."
  else
    stop_vite
    stop_server
  fi
  rm -f "$API_LOG" "$WEB_LOG" 2>/dev/null || true
}
trap cleanup EXIT

# 1. Infrastructure: mongo + dragonfly. Idempotent — a running stack is untouched.
# Our Mongo publishes host :27018 (not the default :27017) to avoid colliding with
# a work/other MongoDB on the dev machine. `compose up` is still best-effort, NOT
# the readiness gate: if even 27018 is already served, publishing fails with "port
# already allocated" though the stack may be reachable. So we warn and let the
# health probe below be the authoritative signal; a genuinely-down Mongo surfaces
# as a loud health timeout.
if [[ $RUN_INFRA -eq 1 ]]; then
  log "Bringing up docker infra: mongo + dragonfly (detached, best-effort)"
  if ! ( cd "$REPO_ROOT" && compose up -d mongo dragonfly ); then
    warn "compose up returned non-zero (often a port already served by an existing"
    warn "Mongo/Dragonfly) — continuing; the health probe decides if the stack is up."
  fi
fi

# 2. Dev server (the Go devserver).
if [[ $REUSE_SERVERS -eq 1 ]] && health_ok; then
  warn "Reusing the already-running devserver (:3000 reports ok); not managing its lifecycle."
else
  start_server || { warn "Could not bring the devserver up healthy."; exit 1; }
fi

# 3. Vite frontend (:5173) — needed by the UI page specs.
if [[ $REUSE_SERVERS -eq 1 ]] && http_ok "$WEB_URL"; then
  warn "Reusing the already-running Vite (:5173 answers); not managing its lifecycle."
else
  start_vite || { warn "Could not bring Vite up."; exit 1; }
fi

# 4. Playwright chromium (no-op if already installed).
log "Ensuring Playwright chromium is installed"
( cd "$WEB_DIR" && npx playwright install chromium >/dev/null 2>&1 ) \
  || warn "playwright install reported an issue; continuing"

# 5. Run the suite (API-level + UI). E2E_FRONTEND_URL makes the UI specs run;
# without it they skip themselves.
log "Running Playwright: ${PW_ARGS[*]}"
( cd "$WEB_DIR" && E2E_API_URL="$API_URL" E2E_FRONTEND_URL="$WEB_URL" npx playwright test "${PW_ARGS[@]}" )
RESULT=$?

if [[ $RESULT -ne 0 ]]; then
  warn "Playwright exited non-zero. If failures look like connection errors, confirm"
  warn "Mongo is reachable ($API_URL/api/health should be 'ok', not 'degraded')."
fi
exit $RESULT
