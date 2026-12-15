---
name: recording-what-you-learn
description: Use when something worth keeping surfaces during work — the human says "save that", a domain term settles, an architecture invariant changes, a run collapses, or an approach is abandoned — or before asserting a claim about an area the repository may already have answered. Covers where knowledge goes, the shape it takes, and why it is documentation rather than a tool's private store.
---

# Recording what you learn

Knowledge about a codebase is **documentation**. It goes in the repository, in plain markdown, committed like anything else. There is no queue, no promotion step, and no separate store to sync.

## Where each kind of knowledge goes

Follow the placement table in the repository's `AGENTS.md` or `docs/AGENTS.md` when present. By default, route findings by what kind of knowledge surfaced:

| What surfaced | Home | Rule |
|---|---|---|
| Domain term defined or synonym retired | `GLOSSARY.md` (or `GLOSSARY-MAP.md` contexts) | Update inline; 1–2 sentences on what it IS + `_Avoid_`, zero implementation details |
| Architecture as built changed (packages, components, data model) | `DESIGN.md` | Update in the same commit as the code |
| Hard-to-reverse or non-obvious trade-off decision | `docs/decisions/` (`docs/decisions/proposed/` or `docs/decisions/implemented/`) | Follow `docs/decisions/README.md`; include `Alternatives considered` |
| Chronological evidence (session outcome, run collapse, spike, postmortem) | `docs/traces/` (`docs/traces/sessions/` or `docs/traces/experiments/`) | Never store secrets, real data, or machine-local paths |
| Recurring mechanical mistake (banned API, broken link, missing check) | Automated check (test, linter, hook, CI gate) | Prefer a deterministic check over adding a prose rule to `AGENTS.md` |

In legacy repositories that use `docs/qna/` (indexed by topic, question-first filenames) and `docs/journal/` (indexed by date) instead of `docs/decisions/` and `docs/traces/`, write to those stores directly. If a repository has neither `docs/` nor `GLOSSARY.md` at all, ask before creating new directories.

## When to write

**The human notices.** "Save that", "good to know", "worth remembering" — that is the strongest trigger because a human just told you this mattered. Write it while the context is still in front of you. Do not batch it, and do not ask whether it is worth it: they already answered that.

**A domain term crystallizes or conflicts.** When the user or code uses a vague or conflicting domain word, settle the canonical term and update `GLOSSARY.md` right away. Bold other glossary terms referenced inside a definition, and exclude general programming concepts.

**The work hits something.** A bug understood, a training run collapsed, a build broken in a way that took real effort to diagnose, an approach abandoned and why, or an architectural trade-off settled. Record it at the moment it resolves, not at session end.

Nothing fires because a session ended. A session ending is not evidence that anything happened.

## When to read

**Before asserting a claim about an area, grep for it.** Not "consider checking" — grep. Confident recall is indistinguishable from knowledge from the inside, which is why the check has to be mechanical rather than a judgement about whether you are sure.

```bash
grep -ril "<distinctive noun>" docs/ DESIGN.md GLOSSARY.md
```

Distinctive nouns are what work: an image name, a flag, a domain term, an error string. Common words return everything and tell you nothing.

## Shape and precision

- **Decision records**: `# Decision: <title>`, `Status:` line matching the folder (`proposed` / `implemented` / `rejected — <reason>`), `## Problem`, lifecycle sections (`Proposal`/`Decision`, mandatory `Alternatives considered`, `Acceptance criteria`/`Consequences`). Only offer a decision record when a choice is hard to reverse, surprising without context, or resolves a real trade-off.
- **Traces / Q&A / Journal**: name by topic or question, not vague summaries. Carry concrete numbers (`136.4 plies to 106.2`, not "got shorter") and exact commands or paths so the next session can verify or disagree. Length is set by the finding, never by a bullet count.

## Subagents will not do this

Subagents inherit `AGENTS.md` but measurably do not act on recording directives (0 of 31 observed subagents followed an inherited directive). If you are dispatching subagents, **the recording is yours**, from what their reports tell you. A child that discovers something will report it and then forget it; nothing downstream picks it up.
