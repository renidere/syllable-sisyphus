"""scorer worker (stub).

Iteration 1: no scoring. Real work will combine ASR match, alignment timings and
audio features into the per-sound scores + issue map documented in
``docs/scoring.md``. Clearly-marked TODO; nothing enqueues to ``jobs:scorer`` yet.
"""

import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent.parent))
from consumer import run_worker  # noqa: E402

STREAM = "jobs:scorer"


def handle(_r, job: dict) -> None:
    # TODO(iteration >=3): derive засчитано/сомнительно/повторить from features.
    print(f"[{STREAM}] TODO score {job.get('attempt_id')}", flush=True)


if __name__ == "__main__":
    run_worker(STREAM, handle)
