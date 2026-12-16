# Implementation plan: Move personal craft skills to `global/skills/` and simplify `agents`

**Status:** executed 2026-12-16

## Checklist

- [x] Move `recording-what-you-learn`, `writing-for-humans`, and `reviewing-with-a-team` from `.agents/skills/` to `global/skills/`, remove `agents/internal/scaffold/assets/skills/`, and add three per-skill symlinks to `bootstrap.d/links.manifest`.
- [x] Strip bundled-skill delivery, `--update-skills`, `priorDigests`, and `scaffold:skill-*` checks from `agents`, and replace embedded-asset skill tests with `TestGlobalSkillsAreWiredInLinksManifest`.
- [x] Record the decision in `docs/decisions/implemented/simplification/2026-12-16-global-craft-skills.md`, amend `2026-08-29-two-tier-context-and-llm-migration-architecture.md`, update living docs (`README.md`, `agents/README.md`, `AGENTS.md`, `DESIGN.md`), and add `.github/release-notes/v0.12.0.md`.
- [x] Run full verification (`go test`, `agents doccheck`, `agents doctor`, `./bootstrap plan dotfiles`, `doctests.txt`, release scripts) and fresh-context Spec/Standards reviews.
- [x] Commit cleanly on `refactor/global-craft-skills`, merge PR, apply `bootstrap apply dotfiles`, release `v0.12.0`, and upgrade local Homebrew `agents`.
