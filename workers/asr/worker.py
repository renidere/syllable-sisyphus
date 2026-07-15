"""asr worker (stub).

Iteration 1: no transcription. Real work will run faster-whisper / whisper.cpp on
the preprocessed audio and compare the transcript against the expected text — see
``docs/audio-pipeline.md``. Nothing enqueues to ``jobs:asr`` yet; this only proves
the loop shape and stays a clearly-marked TODO.
"""

import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent))
from consumer import run_worker  # noqa: E402

STREAM = "jobs:asr"


def handle(_r, job: dict) -> None:
    # TODO(iteration >=2): transcribe job["audio_path"], diff vs expected_text.
    print(f"[{STREAM}] TODO transcribe {job.get('attempt_id')}", flush=True)


if __name__ == "__main__":
    run_worker(STREAM, handle)
