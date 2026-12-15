# Documentation standard

This file sets where each fact lives and how documents are written. Decision records also follow [decisions/README.md](decisions/README.md), and traces follow [traces/AGENTS.md](traces/AGENTS.md).

## Document structure

Every document is one kind: a tutorial, a reference, a decision record, or a trace — never a mix. A tutorial leads through ordered steps to one outcome; a reference describes current behavior for lookup.

## One home per fact

Each fact lives in exactly one home, and everywhere else links to it.

| Home | What lives there |
|---|---|
| root [AGENTS.md](../AGENTS.md) | standing orders, repository layout, and commands |
| subtree `AGENTS.md` | orders specific to that subtree |
| [DESIGN.md](../DESIGN.md) | architecture as built: components, package map, and data model |
| [GLOSSARY.md](../GLOSSARY.md) | ubiquitous domain vocabulary (definitions and `_Avoid_` synonyms, zero implementation details) |
| [docs/decisions/](decisions/README.md) | lasting rationale and trade-off debates (`Alternatives considered`) |
| [docs/traces/](traces/AGENTS.md) | chronological evidence: sessions, plans, and experiments |
| [.agents/skills/](../.agents/skills/) | workflows agents execute |

## Docs stay in sync

Docs change with the code, in the same commit. When a change adds a top-level directory, package, command, or API surface, update root `AGENTS.md` and `DESIGN.md` together. Core docs describe only what exists at their commit.

## Writing rules

- **Document current state.** History belongs in `docs/traces/` and commit messages.
- **One physical line per paragraph;** let editors wrap it.
- **No reasoning transcripts:** state the result, not the path that led to it.
- **Name exact files and commands.** Link existing repo paths inline; write paths that do not exist yet as code spans.
- **Mermaid for diagrams.**

## Budgets

Keep root and subtree `AGENTS.md` files lean and bounded (aim for under ~1,500 words at root and ~300–600 words per subtree). When an instruction file grows bloated, relocate detailed rationale to `docs/decisions/` or `DESIGN.md` first, condense second, and justify any ceiling increase.

## Slop checklist

Check every durable document for these before shipping:

- **Duplicated rules:** keep one home and link it.
- **History outside `docs/traces/`:** state current state instead.
- **Status annotations in prose** (such as "done" or "coming soon"): status lives in the active plan and newest session trace.
- **Restated catalogs:** link the list's owner instead of copying it.
- **Paragraph walls:** split a paragraph carrying several independent rules.
- **Emphasis inflation:** bold only the clause that changes behavior.
- **Spec-speak ("should") in implemented records:** an implemented record states what is.
