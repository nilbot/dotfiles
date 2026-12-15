# Migrate dotfiles to ledgerly + GLOSSARY.md layout

**Status:** executed 2026-12-16

## What this is

Migrate `~/dotfiles` itself onto the `ledgerly` + `GLOSSARY.md` repository layout shipped by `agents v0.10.0`, resolve the six discrepancies in `README.md`, close the PR #93 hygiene gaps, and remove stale global skill copies from `~/.dsh/skills/`.

## Steps

- [x] Create `DESIGN.md`, `GLOSSARY.md`, `docs/README.md`, `docs/AGENTS.md` (with `docs/qna/` listed explicitly in the placement table), `docs/decisions/{README.md,AGENTS.md,{proposed,implemented,rejected,archived}/AGENTS.md,archived/manifest.json}`, and `docs/traces/AGENTS.md` with relative `CLAUDE.md -> AGENTS.md` symlinks beside root and every subtree `AGENTS.md`.
- [x] Fold live engineering/workflow rules from `.agents/AGENTS.md` into root `AGENTS.md` and `docs/AGENTS.md`, and remove `.agents/AGENTS.md`.
- [x] Migrate `docs/design/` (13 live specs into `docs/decisions/implemented/{architecture,process}/` + `fixtures/` into `docs/traces/experiments/2026-08-07-hook-payload-fixtures/` with index `README.md`), `docs/plans/` (12 executed plans into `docs/traces/plans/`; delete the 2 dead layout-v2 plans and `docs/plans/README.md`), delete empty `docs/journal/`, and keep `docs/qna/` in place with repaired cross-links.
- [x] Repair all inbound `docs/design/` and `docs/plans/` references in `bootstrap`, `bootstrap.d/`, `.github/workflows/verify.yml`, `template/ci/README.md`, `README.md`, `docs/decisions/implemented/`, and `docs/qna/`.
- [x] Fix all six `README.md` discrepancies and add a legacy repository migration guide to `agents/README.md`.
- [x] Tighten `agents/docs_test.go` (remove the 14 temporary `pathsOutsideTheRepository` exemptions, update `livingDocuments()` and `docsStores()`, and add `TestDotfilesSkillsMatchEmbeddedAssets` wired into `agents/doctests.txt`).
- [x] Remove stale Oct 13 copies of `writing-for-humans` and `reviewing-with-a-team` from `~/.dsh/skills/` (keeping `dsh-goal-object`).

## Verification

- `gofmt -l agents bootstrap.d` clean
- `(cd agents && go vet ./... && go test -count=1 ./...)`
- `(cd bootstrap.d && go vet ./... && go test -count=1 ./...)`
- `./bootstrap check` and `agents doctor` (`scaffold:domain` -> `docs/AGENTS.md`, `scaffold:glossary` -> `GLOSSARY.md`)
- `doctests.txt`, `script/test-wire-wording.sh`, `script/test-sync-tap.sh`, and relative Markdown link check
