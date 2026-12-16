# How does Two-Tier Agent Context prevent scaffold drift?

## Context

2026-08-29, designing fleet migration and scaffold evolution across repositories initialized with `agents init`.

When `agents` improves its root instructions (e.g. contributor-friendly doctor checks, new harness pointers, 4-store documentation layout), updating existing repositories previously required manual, repo-by-repo edits because automated AST/regex tools risk clobbering human-authored domain rules.

## Answer

Two-Tier Agent Context solves this by physically separating the machine-managed routing layer from the human-managed domain guidelines.

### 1. The Monolithic Failure Mode

In monolithic setups, `AGENTS.md` mixes:
- Machine wiring instructions (`agents doctor`, `.agents/hooks.json`).
- Documentation pointers (`docs/qna/`, `docs/plans/`, `docs/design/`).
- Repository-specific engineering standards (Go idioms, Python `uv`, test rules, safety gates).

Deterministic migration scripts cannot safely update such files:
- Blind overwrite clobbers custom domain rules.
- `writeIfAbsent` freezes files, leaving repositories on stale scaffold conventions indefinitely.
- Comment delimiters (`<!-- agents:start -->`) break easily when humans edit or reorder sections.

### 2. The Two-Tier Isolation Boundary

Two-Tier separates these concerns into two distinct files:
- **Tier 1 (Root Router — `AGENTS.md` & `CLAUDE.md`)**:
  Lightweight (~24 lines), strictly canonical across all repositories. Contains only the Bootstrap Protocol, documentation pointers, and conditional doctor directives. Managed by `agents` scaffold tooling.
- **Tier 2 (Domain Context — `.agents/AGENTS.md` & `docs/`)**:
  100% owned and maintained by the repository author. Contains all domain engineering rules, safety invariants, and tech stack requirements.

### 3. Solving the Indirection Hop via Bootstrap Protocol

Harnesses auto-load root `AGENTS.md` at session start, but do not automatically fetch secondary files. To ensure agents never skip `.agents/AGENTS.md`, root `AGENTS.md` places the Bootstrap Protocol directly in its preamble:

```markdown
# Agent context

Durable context for this repo lives in `docs/`. Read it before assuming;
it is the record, and this file is only the pointer to it.

- `docs/qna/` — answers indexed by the question you would ask again
- `docs/plans/` — implementation plans
- `docs/journal/` — dated record of what happened
- `docs/design/` — the design still in force

## Repository Architecture & Guidelines
- Domain engineering guidelines, commenting standards, and safety constraints
  are defined in `.agents/AGENTS.md`.
```

That block is the preamble of the v1 canonical router, verbatim — not the whole
of it. A repository with `.agents/layout.json` (schema `agents.layout/v2`) gets
the manifest-pointing router instead, which names the manifest rather than the
four `docs/` paths, because the v2 stores may live anywhere. Use
`agents layout show --router` for the complete bytes of whichever router the
resolved layout uses; it prints nothing and exits non-zero when a manifest is
present but did not resolve, so a restore never silently falls back to v1 bytes.
`agents layout path <role>` resolves one store without a second copy of the map
in prose.

A v1 repository becomes v2 through `agents layout migrate`, not by hand: the dry
run is the default and prints the plan, `--apply --backup-tag <name>` moves each
store with `git mv` and writes the manifest, and a run that stopped mid-way is
continued with `--resume --apply` — `--apply` freezes the journal before it
touches the first store, and `--resume` continues that frozen plan rather than
planning again (a dry run writes nothing at all). The command deliberately stops at the mechanical half: it reports
the markdown links the move breaks, in every markdown file `git ls-files`
tracks rather than only the stores — a link in a root `README.md` pointing into a
store, or a link from a moved store into the archive that stays behind, breaks
just as completely — and the rewrite, the rule extraction, and the router
reconciliation stay with the `migrating-fleet-context` skill below, under human
approval.

### 4. LLM Sorter as Drift Reconciliation

When external contributors add domain rules directly to root `AGENTS.md`, the repository enters an unpartitioned drift state.

Rather than failing or clobbering, the LLM migration engine (the `migrating-fleet-context` skill, driven by the operator):
1. Detects drift against the canonical router for the resolved layout — `DefaultAgentsMD` on a v1 repository, the manifest-pointing router on v2.
2. Extracts human-authored rules and appends them to `.agents/AGENTS.md`.
3. Restores root `AGENTS.md` to canonical form, taking the bytes from `agents layout show --router` rather than embedding a second copy of the text.
4. Presents an interactive diff for explicit human approval.

## Follow-up, 2026-09-21

**The isolation boundary stands; the machinery that chose between two routers
does not.** The layout schema was deleted, in the refactor that cut the `agents`
tool to six commands. Everything §3 and §4 do with it now names something that is
gone: `agents layout show --router`, `agents layout path` and `agents layout
migrate` were all removed on 2026-09-21, `.agents/layout.json` and its
`agents.layout/v2` schema were removed with them, and the `migrating-fleet-context`
skill was archived to `docs/archive/skills/` — its own README saying the tool "no
longer has a layout schema", so "no command it names still exists".

There is nothing to run instead, because there is nothing left to resolve or
migrate. Measured on a fresh repository, `agents init` writes one fixed set of
stores, and the complete router bytes are now the `scaffold.DefaultAgentsMD`
constant in `agents/internal/scaffold/scaffold.go` — one shape, not one of two.
Every repository the tool writes today is that shape, so the deleted migration
has no source state to migrate from.

The asymmetry the entry exists to describe is unchanged. The root router is still
machine-managed, `.agents/AGENTS.md` is still human-owned, and a human editing
the wrong one still produces the drift this answers. What has gone is the
detection and repair: steps 1 and 3 of §4 were both built on the deleted router
command, so what remains is a procedure with no tool behind it.

## Follow-up, 2026-12-15

**`agents init` moved from `.agents/AGENTS.md` + 4 stores to the `ledgerly` + `GLOSSARY.md` layout.**
Newly initialized repositories now get `DESIGN.md`, `GLOSSARY.md`,
`docs/AGENTS.md` (with `docs/decisions/` and `docs/traces/`), and relative
`CLAUDE.md -> AGENTS.md` symlinks alongside each `AGENTS.md`, while `.agents/`
holds only executable skills and machine wiring. `agents init --update-skills`
updates unmodified older bundled skills without overwriting repository
customizations, and `agents doctor` still accepts `.agents/AGENTS.md` on legacy
repositories.

## Follow-up, 2026-12-16

Per-repo skill bundling and `--update-skills` were retired in favor of global
craft skills under `global/skills/`, symlinked individually into
`~/.agents/skills/` via `bootstrap.d/links.manifest`. `agents init` now writes
only repository templates and `.agents/skills/.gitkeep` for repo-local skills.
See [the 2026-12-16 simplification](../decisions/implemented/simplification/2026-12-16-global-craft-skills.md).
