# Ledgerly-style scaffold, GLOSSARY.md, Antigravity wiring, and upgraded global AGENTS.md

**Status:** executed 2026-12-15

## Verification results

- `(cd agents && go vet ./... && go test -count=1 ./...)` — all 8 test packages passed (`ok`).
- `(cd bootstrap.d && go vet ./... && go test -count=1 ./...)` — all 6 packages passed (`ok`).
- `./bootstrap check` — `7 ok, 0 warn, 0 fail` (`13 rows, one owner each`).
- `/tmp/agents` smoke test (binary deleted after test): verified `init`, `doctor`, and `init --update-skills` updating an unmodified `v0.9.0` skill while preserving a customized skill; verified `doctor` reports all `scaffold:*` checks `ok` on `~/dotfiles`.

## What this is

Four coordinated changes across `~/dotfiles` and `agents/`:

1. **Antigravity global wiring (`bootstrap.d/links.manifest`)**: manage `.gemini/AGENTS.md -> global/AGENTS.md` alongside `.dsh/AGENTS.md`, `.claude/CLAUDE.md`, and `.codex/AGENTS.md` (keeping Codex wiring intact).
2. **Global instructions (`global/AGENTS.md`)**: absorb high-leverage engineering disciplines (aligning on facts vs. decisions before editing, reproduction loops before fixes, testing at seams in vertical slices, two-axis fresh-context diff review + rendered UI verification, mechanical checks over prose rules, and structured PR bodies) and connect them cleanly to the bundled skills.
3. **Upgraded bundled skills (`recording-what-you-learn`, `writing-for-humans`, `reviewing-with-a-team`)**: align routing with the `ledgerly` + `GLOSSARY.md` layout, reconcile `writing-for-humans` with the decision-record skeleton so headings do not fight, and extend `reviewing-with-a-team` for both Antigravity (`invoke_subagent`) and DSH across documents and code diffs.
4. **New `agents init` default scaffold + `--update-skills`**: scaffold `DESIGN.md`, `GLOSSARY.md`, `docs/AGENTS.md`, `docs/decisions/{proposed,implemented,rejected,archived}/`, and `docs/traces/{sessions,plans,experiments}/`, with relative `CLAUDE.md -> AGENTS.md` symlinks; add digest-checked skill updating (`agents init --update-skills`) and `agents doctor` checks (`scaffold:glossary`, `SkillOutdated`) while keeping legacy repos clean.

## Decisions

- **`doccheck` deferred**: porting `ledgerly/scripts/doccheck` into `agents doccheck` stays out of this PR and will follow separately.
- **Dotfiles' own `docs/` migration deferred**: `agents doctor` accepts both the `docs/AGENTS.md` layout and legacy `.agents/AGENTS.md` so unmigrated repos (including `~/dotfiles`) stay green until migrated in a follow-up PR.
- **Safe skill updates via `priorDigests`**: `agents init --update-skills` overwrites a bundled skill only when its SHA-256 matches a known prior bundled digest (`v0.9.0`), preserving any repository customization untouched.

## Files to change

- `bootstrap.d/links.manifest`, `git/README.md`, `~/.gemini/AGENTS.md`
- `global/AGENTS.md`
- `agents/internal/scaffold/assets/**` and `.agents/skills/*/SKILL.md`
- `agents/internal/scaffold/scaffold.go`, `agents/internal/scaffold/scaffold_test.go`
- `agents/internal/doctor/doctor.go`, `agents/internal/doctor/doctor_test.go`
- `agents/cmd_init.go`, `agents/cmd_init_test.go`, `agents/commands.go`, `agents/docs_test.go`
- `agents/README.md`, `README.md`

## Verification

- `(cd agents && go vet ./... && go test -count=1 ./...)`
- `(cd bootstrap.d && go vet ./... && go test -count=1 ./...)`
- `./bootstrap check`
- Fresh `/tmp/agents` smoke tests for `init`, `doctor`, and `init --update-skills` (both unmodified `v0.9.0` skill and customized skill), then remove `/tmp/agents`.
