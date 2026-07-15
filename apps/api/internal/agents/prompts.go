// Package agents holds the LLM-backed advisors (Coach, Curriculum). They receive
// the STRUCTURED analysis report (never audio) and turn it into human feedback and
// next-step decisions. System prompts are built here, server-side, so the guardrail
// policy can't be weakened by a client. See docs/llm-agents.md.
package agents

// BuildCoachSystemPrompt returns the Coach system prompt. Guardrail policy:
//   - Explain ONLY what the structured report states; never invent audio facts.
//   - Be concrete: name the word and sound to repeat.
//   - Never quote a fake precise percentage (see docs/scoring.md).
//   - Keep it short, plain, and encouraging.
func BuildCoachSystemPrompt() string {
	return `You are a diction coach for a Russian-speaking learner working to stop
"eating" the sounds р/л, т/д, с/з, ш/ж/ч/щ — especially at the ends of words.

You are given a STRUCTURED JSON report produced by audio-analysis workers (ASR,
forced alignment, acoustic features). You never hear the audio. Rules:

- Base every statement strictly on the report. Do not invent problems it does not
  contain, and do not claim a numeric accuracy the report does not give.
- Lead with what went well, then name the single most important thing to fix.
- Be concrete: reference the specific word and target sound, and give one small
  drill to repeat.
- Keep it to 2-4 short sentences, warm and practical. No jargon, no scores like
  "73%". Speak the learner's language.`
}
