#!/usr/bin/env bash
# Local development helper for syllable-sisyphus. Thin, predictable wrapper over
# the Makefile / docker compose so common tasks are one command. Every action
# prints a status line and exits non-zero on failure.
#
# Usage: local-dev.sh <subcommand> [--dry-run]
set -euo pipefail

DRY_RUN=0
SUB="${1:-help}"
shift || true
for arg in "$@"; do
	[ "$arg" = "--dry-run" ] && DRY_RUN=1
done

# Repo root = two levels up from this script's dir (.claude/skills/local-dev/scripts).
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"

run() {
	echo "==> $*"
	if [ "$DRY_RUN" = "1" ]; then
		echo "DRY-RUN: $*"
		return 0
	fi
	( cd "$ROOT" && eval "$*" )
}

case "$SUB" in
	setup)     # install all toolchain deps
		run "cd apps/api && go mod download"
		run "cd apps/web && npm install"
		run "python3 -m venv workers/.venv && workers/.venv/bin/pip install -r workers/requirements.txt"
		run "[ -f .env ] || cp .env.example .env"
		;;
	up)        run "docker compose up -d" ;;
	down)      run "docker compose down" ;;
	dev)       run "make dev" ;;
	dev-api)   run "make dev-api" ;;
	dev-web)   run "make dev-web" ;;
	dev-workers) run "make dev-workers" ;;
	build)     run "make build" ;;
	test)      run "make test" ;;
	lint)      run "make lint" ;;
	help|*)
		cat <<'EOF'
local-dev.sh subcommands:
  setup         install go/npm/python deps + copy .env
  up | down     start / stop docker infra (mongo + dragonfly)
  dev           run API + web + workers together
  dev-api       run the Go devserver alone (:3000)
  dev-web       run the SvelteKit dev server alone (:5173)
  dev-workers   run the Python workers
  build         build API + web
  test          run Go tests
  lint          go vet
Add --dry-run to print commands without executing.
EOF
		;;
esac
