# Audio workers

Python workers that consume analysis jobs from Redis Streams and write structured
results the Go API assembles. They are the heavy end of the seam described in
[../docs/audio-pipeline.md](../docs/audio-pipeline.md).

| Worker            | Stream         | Job (iteration 1)                    | Real work later                         |
| ----------------- | -------------- | ------------------------------------ | --------------------------------------- |
| `audio-preprocess`| `jobs:audio`   | writes stub `data/analysis/<id>.json`| ffmpeg normalize, VAD, RMS/peak metrics |
| `asr`             | `jobs:asr`     | logs TODO                            | faster-whisper transcript vs expected   |
| `aligner`         | `jobs:aligner` | logs TODO                            | Montreal Forced Aligner (ru) timings    |
| `scorer`          | `jobs:scorer`  | logs TODO                            | per-sound scores + issue map            |

Shared consume loop: [`consumer.py`](./consumer.py) (`run_worker(stream, handler)`).

## Run

```sh
python3 -m venv workers/.venv
workers/.venv/bin/pip install -r workers/requirements.txt
make dev-workers        # or: workers/dev-all.sh
```

Workers read `REDIS_URL` and `ANALYSIS_DIR` from the repo-root `.env`.
