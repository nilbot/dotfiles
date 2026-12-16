---
name: reviewing-with-a-team
description: Use when work needs fresh-context independent verification — either Mode 1 (a durable document, decision record, plan, migration, or policy) or Mode 2 (a non-trivial code diff or UI change). Covers harness dispatch (Antigravity fresh subagents, DSH team roles, or sequential fallback), the review lenses, and the delivery gate.
whenToUse: When reviewing durable documents whose failure is expensive, or before closing non-trivial code and UI changes. Skip when a single mechanical check settles a tiny edit (for example, a single typo or a red-to-green unit test you already verified directly).
---

# Reviewing with a team

## What this is

A procedure for verifying work through fresh-context readers who do not share the author's implementation history or confirmation bias.

- **Mode 1** verifies durable documents, decision records, plans, and migrations (using `writing-for-humans` as the content bar).
- **Mode 2** verifies non-trivial code diffs and UI changes on two separated axes (Spec and Standards) plus rendered UI verification when UI changed.

## Choosing a mode

- **Mode 1 (Documents & plans)** when at least two hold: the artifact is long-lived and others will act on it; being wrong is expensive to undo (a migration, deletion, or release); evidence spans multiple files or systems; or a prior attempt failed for an unnamed reason. Skip for drafts you are about to rewrite.
- **Mode 2 (Code diffs & UI)** for any non-trivial code change, multi-file feature/refactor, or user-facing UI change before closing out.

---

## Mode 1: Durable documents, plans, and migrations

**Order of what a review must establish:** first, truth and completeness (`writing-for-humans` Part 1); second, argument flow and comparative analysis; third, sentence readability. A review returning only prose nitpicks has not reviewed the content.

### The premise pass, before any lens

List what the artifact **assumes exists**: every build target, path, command, and mechanism it treats as background. For each, answer:

1. **Who decided this** — a person, a document, or nobody.
2. **Where is it written** — the exact path, or "nowhere".
3. **Has it been executed** — or is it an approved change nobody applied yet.

Watch for two traps: a file header defending its own existence is a decision to re-test rather than a fact; and an already-approved change that invalidates a premise must be resolved before reviewing the artifact ten times against a retired shape.

### Three lenses, three questions

Run all three lenses in parallel with fresh context when the harness allows.

1. **Independent derivation — "produce the list yourself first."**
   Write your own inventory of everything the work touches (files, tests, build targets, config, docs). Hand the reviewer the task and an empty page without your list, and ask for theirs in the same shape: path, one-line reason, and anything unverified flagged. Every entry only one list has is a finding.

2. **Adversarial attack — "find what is wrong."**
   Every finding cites evidence (file/command for code; quoted step/case for a plan) and ends with **the alternative** (the fix or choice that avoids the failure). State that praise is not wanted. Probe unconsidered states: concurrent writers, deleted files, half-written records, version skew, boundary inputs, and violated assumptions.
   Give two explicit guardrails:
   - Any reproduction happens **only under `/tmp`**, deleting scratch trees afterwards.
   - Stay **read-only on the real checkout** ("reproduce this" is not permission to edit).

3. **Cold reader — "you have never seen this repository."**
   Hand over the text alone unless the task checks external claims. Ask for every place the text forced them to reconstruct missing context, quoting the sentence and stating what is missing. Ask them to summarize in three sentences what the text said; any gap between their summary and your intent is a content defect that outranks prose style.

### The delivery gate

**Nothing is delivered until a cold reader has read the exact text being delivered.**

If findings cause a **rewrite** (changing meaning, structure, claim, constraint, order, or an example carrying weight), re-run the cold reader — and re-run whichever lens triggered a mechanism change — before shipping. Typo fixes, broken link repairs, or line-number updates do not reopen the gate. If no fresh cold reader ran after a rewrite, deliver only with an explicit note that the final revision is unreviewed.

---

## Mode 2: Non-trivial code diffs and UI changes

A code change can pass one axis and fail the other (clean code that misses a spec requirement, or spec-complete code that breaks repo standards). Reviewing both in one prompt lets one axis mask the other, so split them into two parallel fresh-context read-only reviewers over the exact diff (`git diff <base>..HEAD` plus uncommitted changes if any).

### Axis 1: Spec reviewer

Give the Spec reviewer the diff and the originating spec, plan, or decision record (skip this axis only if no spec/issue exists, and state that plainly). Ask them to report, quoting the spec line for each finding:

1. Requirements asked for that are missing or partial.
2. Behavior in the diff that was not requested (scope creep or unflagged taste calls).
3. Requirements that look implemented but behave wrongly on edge cases or contracts.

### Axis 2: Standards reviewer

Give the Standards reviewer the diff and the repository's standards files (`AGENTS.md`, subtree `AGENTS.md`, `CODING_STANDARDS.md`, `CONTRIBUTING.md`, `DESIGN.md`), plus the **code smell baseline** below. Rules: **documented repo standards override the baseline**; **skip anything already enforced by linters, typecheckers, or CI**; and **mark baseline smells as labeled judgment calls** rather than hard violations.

Code smell baseline (`what it is -> how to fix`):
- **Mysterious Name**: name hides purpose -> rename; if none fits, clarify responsibility.
- **Duplicated Code**: same logic shape in multiple hunks/files -> extract shared helper.
- **Feature Envy**: method reaches into another module's data more than its own -> move onto the data owner.
- **Data Clumps**: same fields/params travel together repeatedly -> bundle into a domain type.
- **Primitive Obsession**: raw string/number standing in for a domain concept -> wrap in a small type.
- **Repeated Switches**: identical type switch/if-cascade in multiple sites -> use polymorphism or one shared map.
- **Shotgun Surgery**: one logical change forces scattered edits across many files -> consolidate into one deep module.
- **Divergent Change**: one file edited for unrelated reasons -> split by reason to change.
- **Speculative Generality**: hooks/abstractions built for unrequested needs -> delete and inline.
- **Message Chains**: long `a.b().c().d()` walks -> hide behind a clean seam method.
- **Middle Man**: pass-through wrapper adding no depth -> remove and call target directly.
- **Refused Bequest**: implementer ignores or breaks inherited contract -> replace inheritance with composition.

### Aggregation and UI verification

Present `## Spec` and `## Standards` as two separate sections without merging or cross-axis reranking, followed by a one-line summary of findings per axis and the worst issue within each axis.

**UI Visual Critic check:** Whenever user-facing UI changed, unit tests are insufficient. Verify the rendered result directly via the harness browser agent or screenshots across affected viewports (desktop and mobile) and interactive states, using independent **Aesthetic** (layout, overflow, spacing, contrast) and **Usage** (keyboard/touch flows, affordances, copy) checks when stakes warrant it.

---

## Running it across harnesses

Choose the dispatch path matching the current harness:

- **Antigravity (`invoke_subagent`)**: Spawn parallel **fresh-context** read-only subagents (`research` or read-only role prompts) — one per lens in Mode 1, or Spec + Standards (plus UI Critic if UI changed) in Mode 2. **Do not rely on Orchestrator's planner/executor split as a reviewer**: Orchestrator shares one conversation trajectory and inherits the author's assumptions and rejected paths.
- **DSH Team (`team_task_create`)**: Create one task per lens (`team_task_create`) and name its owner in each teammate's spawn prompt; teammates claim with `team_task_get` and update with `team_task_update`. Keep reviewers read-only and report findings in their final message.
- **Single-agent / no subagents fallback**: Run the lenses sequentially in order (Mode 1: derivation -> attack -> cold read; Mode 2: Spec -> Standards -> rendered UI check). State plainly which lenses ran and which did not.

Shared rules for every harness:
- **One writer per file.** Only the author edits files; reviewers stay strictly read-only.
- **Keep the artifact frozen while read.** Editing mid-review invalidates line references.
- **Fold findings yourself.** Reviewers return concrete findings; deciding what to accept and writing the fix stays with the author.
- **Ban filler.** Tell reviewers not to summarize the document back or offer generic praise.
