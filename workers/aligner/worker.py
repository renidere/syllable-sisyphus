"""aligner worker (stub).

Iteration 1: no forced alignment. Real work will run the Montreal Forced Aligner
(Russian model/dictionary) over expected text + audio to get word/phone timecodes
— see ``docs/audio-pipeline.md``. Clearly-marked TODO; nothing enqueues to
``jobs:aligner`` yet.
"""

import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent))
from consumer import run_worker  # noqa: E402

STREAM = "jobs:aligner"


def handle(_r, job: dict) -> None:
    # TODO(iteration >=3): forced-align expected_text against audio -> phone timings.
    print(f"[{STREAM}] TODO align {job.get('attempt_id')}", flush=True)


if __name__ == "__main__":
    run_worker(STREAM, handle)
