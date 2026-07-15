# <Plan title>

## Overview

2–4 lines: what we're building and the shape of the change.

## Context

Current state and why this is needed. Name the branch, and the key files/functions
with `path:line` so a fresh agent can start cold. Link relevant docs
([../architecture.md](../architecture.md), [../edge-cases.md](../edge-cases.md), …).

## Decisions (agreed)

Bullet the choices already settled with the user, so they aren't re-litigated
mid-execution (approach picked, scope cuts, non-goals).

## Development approach

The order tasks land in and why (e.g. backend first so the path compiles before the
consumer switches). Keep the green-build invariant: each task ends with a build/test
command in its checklist and only ticks its boxes once that passes.

---

<!--
Tasks use `### Task N:` + `- [ ]` sub-items so the `plan-execute` skill can run them
one at a time. Tick `- [x]` as work lands. Every task ends with an explicit **gate** —
the literal command that proves the task is done. A task is not ticked because it
"looks done"; it is ticked when its gate is green. The LAST task is always
"Docs + plan archival" — update docs and move this plan to `docs/plans/completed/`.
-->

### Task 1: <title> — <file/area>

**Files:**
- Modify: `path/to/file`
- Add: `path/to/new-file`

- [ ] concrete step, referencing the pattern to mirror (`otherfile:line`)
- [ ] concrete step
- [ ] test asserting the new behaviour
- [ ] **gate:** `<literal verify command>` green

### Task 2: <title> — <file/area>

**Files:**
- Modify: `path/to/file`

- [ ] step
- [ ] **gate:** `<literal verify command>` green

### Task N (final): Docs + plan archival

**Files:**
- Modify: relevant docs, this plan

- [ ] update README/docs to reflect the shipped change
- [ ] move this plan to `docs/plans/completed/`
- [ ] **gate:** links resolve; `docs/plans/completed/` holds this file

## Verification

How to confirm the change works end-to-end (run it, exercise the flow, run tests).
See [../techstack.md](../techstack.md) for commands.
