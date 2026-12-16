---
name: writing-for-humans
description: Use before drafting or shipping a durable document a person will read twice — a decision record, a design document, an implementation plan, a specification, or a migration guide. Covers what the text must mean, how required content fits the document skeleton, and the sentence habits worth fixing last.
whenToUse: Durable documents (`docs/decisions/`, `DESIGN.md`, plans, specs, architecture docs, migrations). Skip for routine session replies (already governed by global `AGENTS.md`), status pings, and notes nobody else reads.
---

# Writing for humans

## What this is

Rules for durable documents a person reads to make or verify a decision. The author was present for the work and the reader was not; the defects below come from that gap.

**Work in this order.** Content, then structure, then sentences.

1. **What the text means** — whether it is true, complete, and about the thing that was asked. Documents fail here most expensively, and sentence-level rules are blind to it.
2. **How it reads** — the order, the headings, the joins between sections, and the required comparative analysis.
3. **The sentences** — the habits that tire readers. Fix these last, and never at the cost of the first two.

Optimizing sentence style before fixing content introduces defects: in one measured rewrite of a design document, reducing mean sentence length from 24.8 to 18.4 words and removing every em-dash still shipped nine content defects, including a count in the opening sentence that contradicted the list below it.

## Part 1: what the text means

Nine checks. Six have a test you can run against the page; the other three are questions to hold against the request that produced the text.

- **Every claim carries its evidence.** Name the file, the command, or the measurement. Where you have none, mark the claim unverified or cut it. A sentence that cannot be false is decoration: replace it with the check the reader can run.
- **The strength of a claim matches its evidence.** Words such as "all", "never", "exactly", "every", "always", "nobody", "only", and "none": check each against the evidence. An unmeasured "exactly" overstates what the text knows.
- **The numbers agree with the page.** Recount every count and every list against the items present, and check every date against the event it describes. A first sentence promising four items above a list of five is a content defect, not a typo.
- **Every item sits in the right category.** Ask whether everything beneath a heading belongs there, and whether the introduction's promise covers all the contents. A rule the repository chose, filed under facts about the platform, tells the reader the reverse of the truth.
- **Terms are defined before use, and used the same way twice.** Check against `GLOSSARY.md` when present. Check the first appearance of each term, and verify the second use means the first.
- **The text answers the question that was asked.** Re-read the original request. Long work drifts into answering the question the work turned into.
- **Nothing load-bearing is missing.** Ask what a reader must supply in order to act: a decision, a path, a threshold, an owner, a date. Each missing item is a gap.
- **A decision carries its options, the case against, and a recommendation.** A question handed to a reader without the alternatives, what each costs, and which you recommend is work you moved rather than done. If you call a choice small, say what makes it small; if you cannot say, you have not analysed it. Raising a premise a second time requires stating what changed since the last time.
- **The scope is stated.** Say what the text does not cover, because silence reads as coverage.

## Part 2: how it reads

**Scope.** This part governs durable documents (`docs/decisions/`, `DESIGN.md`, plans, specs). A commit message carries one paragraph and none of these headings.

Open with two or three plain sentences: what the thing is, and why it matters. Then ensure the document carries these five causal elements — constraints force a trade-off, the trade-off forces a plan, the plan raises verification, and open questions sit at the end:

1. **Constraints.** What is true of the world that we cannot change (platform behavior, measured failures, external limits), with the file, command, or measurement proving each one. Separate external facts from rules the project chose to adopt.
2. **Trade-off analysis.** Given those constraints: what we choose, what we give up, and what would let us revisit it, written as a comparative table with those three columns. If you cannot fill the middle column, you have not found the trade-off.
3. **Plan and order of changes.** What happens, in what sequence, and why that sequence.
4. **Verification.** How we know it works, then the specific checks. For mechanical checks, state each check beside the deliberate mutation (change to code or data) that must make it fail, and run that mutation once. For non-mechanical claims, state the evidence that would falsify them.
5. **Open questions, then the ideal shape.** What the document could not settle, followed by what the design becomes if named constraints disappear.

### Mapping into a repository skeleton

Never invent conflicting headings when the repository defines a document skeleton (`docs/decisions/README.md`). Place the five elements inside the skeleton's required headings:

| Element | In `docs/decisions/proposed/` | In `docs/decisions/implemented/` | In a freeform plan or memo |
|---|---|---|---|
| Constraints | `## Problem` (or `### Constraints` under it) | `## Problem` (or `### Constraints` under it) | `## Constraints` |
| Order of changes / choice | `## Proposal` | `## Decision` | `## Plan and order of changes` |
| Comparative 3-column trade-off table | `## Alternatives considered` | `## Alternatives considered` | `## Trade-off decisions` |
| Failure-mutation verification | `## Acceptance criteria` | `## Consequences` | `## Verification` |
| Unresolved items & ideal shape | `## Risks` / `## Open questions` | `## Consequences` | `## Open questions` |

**Section shape and joins.** In a document of more than a page, give each section three beats: the claim, the evidence for it, and what follows from it (which joins it to the next section).

**Terms and subjects.** Never coin private metaphors ("the anchor", "the guardrail", "the landing zone"); use `GLOSSARY.md` terms or define shorthand at first use. Never drop actors or objects ("it was decided", "the check fails"): name who decided, which check, and what requires it.

**Headings.** Read only the headings. Together they must carry the argument; a heading naming only a role ("The fact that decides everything") carries nothing.

## Slop checklist

Check every durable document for these before shipping:

- **Duplicated rules:** keep one home per fact and link it.
- **History outside `docs/traces/`:** state current state in core docs and implemented records.
- **Status annotations in prose:** ("done", "coming soon") belong in the active plan or newest session trace, not inside core docs.
- **Restated catalogs:** link the list's owner instead of copying it.
- **Paragraph walls:** split a paragraph carrying several independent rules; keep one physical line per paragraph where repo style specifies it.
- **Emphasis inflation:** bold only the clause that changes behavior.
- **Spec-speak ("should") in implemented records:** state what the system does, not what it ought to do.

## Part 3: the sentences

Fix these after Parts 1 and 2 are sound.

**Antithesis and correlative pairs.** Shapes such as "not X but Y", "X rather than Y", "X, not Y", "either X or Y", "the more X, the less Y", "not only A but also B", and paired opposite clauses read as a run of verdicts. Count by reading: more than two in one headed section (or one paragraph in shorter prose), and rewrite until two or fewer remain.

- Tired: "It is not that the check is missing, but that nothing can report it."
- Direct: "Nothing can report the check's absence, because whatever would report it lives inside the check."

**Cramming.** A sentence carrying three or four facts joined by dashes, colons, and semicolons forces the reader to suspend each clause. Split into short sentences that carry their steps.

## The checks you can run yourself

1. **Mechanical Part 1 check:** recount numbers and lists, verify each item sits under the right heading, and check first appearance of every term.
2. **Headings only:** confirm the outline carries the argument.
3. **First paragraph only:** confirm each section's opening paragraph states what the section is about.
4. **Antithesis count:** count by reading; rewrite any section with more than two.

Reader comprehension cannot be checked by the author alone. Hand the finished text to a fresh cold-reader subagent or teammate using `reviewing-with-a-team`.
