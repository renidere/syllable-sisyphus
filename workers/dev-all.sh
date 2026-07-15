#!/usr/bin/env bash
# Run all Python audio workers together. Prefers the local .venv if present.
# Load .env from the repo root so REDIS_URL / ANALYSIS_DIR match the Go side.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"

if [ -f "$root/.env" ]; then set -a; . "$root/.env"; set +a; fi
py="$here/.venv/bin/python"; [ -x "$py" ] || py="python3"

cd "$root"  # so ./data/analysis resolves from the repo root
"$py" "$here/audio-preprocess/worker.py" &
"$py" "$here/asr/worker.py" &
"$py" "$here/aligner/worker.py" &
"$py" "$here/scorer/worker.py" &
wait
