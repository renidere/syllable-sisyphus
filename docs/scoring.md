# Scoring

How the app judges an attempt — and, just as important, how it does **not**.

## The philosophy

Automatic phoneme scoring is uncertain (see [edge-cases.md](./edge-cases.md)). So the
user never sees a false-precise number. Instead, every target lands in one of four
coarse verdicts:

```
засчитано            clear — the sound was there and distinct
сомнительно          doubtful — present but weak / blurred
повторить            eaten / merged — repeat it
не удалось оценить    could not evaluate (bad audio, no alignment)
```

Say **"In 'фонарь' the final 'р' came out weak — repeat it slower"**, never
**"you pronounced 'р' 73.4% correctly"**. This is a hard rule, enforced in the Coach
prompt (`agents.BuildCoachSystemPrompt`) and expected in the UI.

## Internal metrics

Under the hood the workers do produce continuous signals; they drive the verdicts and
progress charts, but are not shown as raw percentages:

```
target_accuracy      per-sound clarity
ending_clarity       word-final consonants (a dedicated concern)
contrast_separation  minimal-pair distinctness (р/л, с/ш, …)
speech_rate          syllables/sec
pause_control        pause ratio / placement
volume_stability     loudness consistency
generalization_score trained vs untrained words (the real transfer signal)
```

## Recording-quality gate

Diction scoring runs **only** if the recording is usable (loud enough, not clipped,
low noise, speech actually present). A bad mic must degrade to
`не удалось оценить`, never to a low diction score — otherwise the user is punished
for hardware. This gate is stage 2 of the [audio pipeline](./audio-pipeline.md).

## What counts as progress

Not just "better than yesterday". Track transfer across levels:

```
звук → слог → слово → фраза → стих → пересказ → свободная речь
```

The headline signal is **trained vs untrained words**: if only trained words improve,
the skill has not generalized; if untrained words improve too, it is becoming
automatic. Keep separate control recordings (day 1 / 7 / 14 / 30) to compare real
audio, not only numbers.
