# Decision records

A decision record keeps lasting rationale: the problem, what was proposed or decided, the alternatives considered, and the consequences. This file sets where records live, when to write one, and the headings they carry.

## Layout

A record's path is `{lifecycle}/{class}/YYYY-MM-DD-kebab-slug.md`. The date is when the topic was first proposed, and the slug is lowercase kebab-case.

The lifecycle folder is the record's status:

- [proposed/](proposed/AGENTS.md): proposals not yet built, or only partly built.
- [implemented/](implemented/AGENTS.md): decisions that shipped, kept current with the code.
- [rejected/](rejected/AGENTS.md): proposals that were declined.
- [archived/](archived/AGENTS.md): implemented records frozen as history.

Keep only decision records under each class folder (no `.gitkeep` or stray notes).

## Classes

| Class | For |
|---|---|
| `feature` | a new user-facing capability |
| `bug-fix` | corrects a defect or closes a gap a postmortem surfaced |
| `simplification` | removes code, behavior, or surface area without adding a capability |
| `architecture` | structural decision about the shipped source: packages, runtime boundaries |
| `process` | tooling, policy, or workflow around the code |
| `testing` | test infrastructure and strategy |

## When to write one

Write a record only when all three hold: the choice is **hard to reverse**, **surprising without context**, and the **result of a real trade-off**. Routine or easily reversible changes are exempt.

## Header and status

Line 1 is `# Decision: <title>`, line 2 is blank, and line 3 matches the lifecycle folder: `Status: proposed`, `Status: implemented`, or `Status: rejected — <reason>`. An archived record keeps `Status: implemented` and adds `Archived: YYYY-MM-DD` on line 4.

## Body skeleton

Every record opens with `## Problem` (including a `### Constraints` subsection when external facts or measured limits need separation from chosen rules). Each lifecycle then requires (and `implemented/` forbids) these `##` sections:

| Lifecycle | Requires | Forbids |
|---|---|---|
| `proposed/` | `Problem`, `Proposal`, `Alternatives considered`, `Acceptance criteria`, `Risks` (plus optional `Open questions`) | |
| `implemented/` | `Problem`, `Decision`, `Alternatives considered`, `Consequences` | `Proposal`, `Plan`, `Migration plan`, `Acceptance criteria` |
| `rejected/` | `Problem`, `Proposal`, `Alternatives considered` | |

**Alternatives considered** is mandatory and carries comparative analysis using a three-column trade-off table (`Choice | What we give up | What would let us revisit`). Mechanical acceptance criteria name the deliberate mutation that makes each check fail.

## Moving between lifecycles

Moving `proposed/` -> `implemented/` rewrites `Proposal` into `Decision`, folds `Acceptance criteria` and `Risks` into `Consequences`, and updates `Status:`. Moving, archiving, or deleting a record repairs or removes inbound links outside `archived/` in the same change.

## Supersession check

On every new record, check existing records outside `archived/` that state something the new record changes, and amend them in the same change to link the new record.

## Archiving

Archive complete implemented records kept for historical value by moving them to `archived/<class>/`, adding `Archived: YYYY-MM-DD`, and recording their SHA-256 in [archived/manifest.json](archived/manifest.json) (run `agents doccheck` with `--seal` on the archived record path). Sealed records stay frozen.
