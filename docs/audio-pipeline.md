# Audio pipeline

The heavy analysis that turns a recording into a structured report. It runs in the
Python workers (`workers/`), never in the browser or the Go API. The Go side only
enqueues jobs and (later) assembles the results. See
[architecture.md](./architecture.md) for where this sits and
[scoring.md](./scoring.md) for what the numbers mean.

## Stages

```
1. Normalize      webm/opus → wav, mono, 16 kHz, trim silence, detect clipping   (ffmpeg)
2. Fast metrics   duration, RMS, peak, noise floor, speech ratio, pause count    (librosa)
3. VAD            speech/silence segmentation                                    (silero / webrtcvad)
4. ASR            transcript + word confidence; diff vs expected text            (faster-whisper)
5. Forced align   expected text + audio → word/phone timecodes                   (MFA, ru model)
6. Scoring        per-sound verdicts + issue map from 2/4/5                       (heuristics)
```

Stage 2 always runs (it gates whether diction scoring is even meaningful — see
[edge-cases.md](./edge-cases.md)). Stages 4–6 grow in later iterations. Iteration 1
ships no real processing: `audio-preprocess` writes a stub result to prove the seam.

## The Go↔Python job envelope (the seam)

The Go API enqueues jobs onto **Redis Streams**; the Python workers consume them.
The envelope is the single contract between the two languages — keep it in sync with
`apps/api/internal/analysis/envelope.go` and `workers/consumer.py`.

**Streams** (one per stage) and the shared consumer group:

| Stream         | Worker             | Consumer group |
| -------------- | ------------------ | -------------- |
| `jobs:audio`   | `audio-preprocess` | `workers`      |
| `jobs:asr`     | `asr`              | `workers`      |
| `jobs:aligner` | `aligner`          | `workers`      |
| `jobs:scorer`  | `scorer`           | `workers`      |

**Envelope** (the `data` field of each stream entry is this JSON):

```json
{
  "attempt_id": "attempt_123",
  "exercise_id": "rl_001",
  "audio_path": "data/recordings/attempt_123.webm",
  "expected_text": "ра ла ра ла ра ла",
  "stage": "preprocess",
  "target_sounds": ["р", "л"]
}
```

The **raw audio never travels through the envelope** — only its path under
`RECORDINGS_DIR`, which both sides mount as the shared `data/` volume.

**Producer (Go)** — `analysis.Queue.EnqueueAnalysis` does `XADD jobs:audio * data <json>`.

**Consumer (Python)** — `run_worker(stream, handler)` creates the group
(`XGROUP CREATE … MKSTREAM`), blocks on `XREADGROUP`, calls `handler(redis, job)`,
writes `data/analysis/<attempt_id>.json`, and `XACK`s. A handler exception is logged
and the loop continues (the message stays pending for redelivery).

## Result file

Each worker writes/updates `data/analysis/<attempt_id>.json`, a
`models.AnalysisResult` (see [exercise-format.md](./exercise-format.md)). The Go API
reads it back when the client polls `GET /api/attempts/{id}/analysis`, and the Coach
agent explains it ([llm-agents.md](./llm-agents.md)).

## Tool choices

- **ffmpeg** — format conversion / normalization / silence trim.
- **librosa** — RMS, peak, spectral features, ZCR.
- **silero-vad / webrtcvad** — voice activity detection.
- **faster-whisper** (or whisper.cpp) — ASR; a sanity check, never the sole judge.
- **Montreal Forced Aligner** with the Russian acoustic model + dictionary — word/
  phone timings; extend the dictionary for exercise-specific words.

GPU is used for ASR/LLM; CPU/RAM handles alignment + the queue. Deep analysis a few
seconds after recording is fine — do not force everything real-time.
