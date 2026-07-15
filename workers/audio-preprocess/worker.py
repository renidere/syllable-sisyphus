"""audio-preprocess worker.

Iteration 1: no real audio processing. It proves the seam by writing a stub
analysis result to ``ANALYSIS_DIR/<attempt_id>.json``. The real work (ffmpeg
normalize to 16 kHz mono, VAD, RMS/peak/noise-floor/speech-ratio metrics) lands
later — see ``docs/audio-pipeline.md``.
"""

import json
import os
import pathlib
import re
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent))
from consumer import run_worker  # noqa: E402

STREAM = "jobs:audio"

# attempt_id becomes part of an output filename; reject anything that could escape
# ANALYSIS_DIR (path separators, leading dot, "..", empty). A raised error is
# dead-lettered by the consumer rather than writing outside the directory.
_SAFE_ATTEMPT_ID = re.compile(r"^[A-Za-z0-9_-][A-Za-z0-9._-]*$")


def handle(_r, job: dict) -> None:
    analysis_dir = pathlib.Path(os.environ.get("ANALYSIS_DIR", "./data/analysis"))
    analysis_dir.mkdir(parents=True, exist_ok=True)
    attempt_id = job.get("attempt_id", "")
    if not _SAFE_ATTEMPT_ID.match(attempt_id):
        raise ValueError(f"unsafe attempt_id: {attempt_id!r}")
    result = {
        "attempt_id": attempt_id,
        "stage": "preprocess",
        "valid_audio": None,
        "note": "stub result — no audio processing in iteration 1",
        "job": job,
    }
    out = analysis_dir / f"{attempt_id}.json"
    out.write_text(json.dumps(result, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"[{STREAM}] processed {attempt_id} -> {out}", flush=True)


if __name__ == "__main__":
    run_worker(STREAM, handle)
