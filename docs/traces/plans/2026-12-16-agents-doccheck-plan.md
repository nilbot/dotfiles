# Implementation plan: `agents doccheck` and `v0.11.0`

**Status:** executed 2026-12-16

## Checklist

- [x] Port `ledgerly/scripts/doccheck` into pure-stdlib `agents/internal/doccheck/` with optional `.agents/doccheck.json` config and zero-config defaults.
- [x] Add `agents doccheck` command (`[--config <path>]`, `--seal <path>`, `--stdin`) with `TestDoccheckCommandExitContract` in `agents/doctests.txt`.
- [x] Add `.agents/doccheck.json`, annotate synthetic secret fixtures cleanly, and wire `agents doccheck` into `.github/workflows/verify.yml`.
- [x] Update `README.md`, `AGENTS.md`, `DESIGN.md`, `agents/README.md`, `docs/decisions/README.md`, `docs/decisions/archived/AGENTS.md`, and scaffold decision docs, and add `.github/release-notes/v0.11.0.md`.
- [x] Run full verification suite and fresh-context Spec/Standards reviews, commit on `feat/agents-doccheck`, open & merge PR B, tag/release `v0.11.0`, and upgrade local Homebrew `agents`.
