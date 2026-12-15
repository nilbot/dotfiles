# Design

Architecture as built. This document describes current state only: components, package map, and data model. Rationale belongs in [docs/decisions/](docs/decisions/README.md), chronological evidence in [docs/traces/](docs/traces/AGENTS.md), and empirical answers in [docs/qna/](docs/qna/README.md).

## Built components

- **Machine provisioner (`bootstrap`, `bootstrap.d/`)**: Cross-platform Go CLI built on demand by the `bootstrap` shell shim (`plan`, `apply`, `check`, `migrate`). Reconciles machine-level symlinks and seed files from `bootstrap.d/links.manifest`, Homebrew packages from `bootstrap.d/Brewfile`, Fish login shell, and the global Git hook chain.
- **Repository context CLI (`agents/`)**: Standalone Go module distributed via `nilbot/homebrew-tap` (`brew install nilbot/tap/agents`). Provides `init` (with `--local` and `--update-skills`), `wire` (retired-entry cleanup), `doctor`, `doccheck` (`--config`, `--seal`, `--stdin`), `guard`, `githook`, `version`, and `help`.
- **Machine-global instructions (`global/AGENTS.md`)**: Single tracked instruction file symlinked to `~/.dsh/AGENTS.md`, `~/.gemini/AGENTS.md`, `~/.claude/CLAUDE.md`, and `~/.codex/AGENTS.md` via `bootstrap.d/links.manifest`.
- **Git config and hook chain (`git/`)**: Shared Git settings (`git/gitconfig.shared`), global attributes (`git/gitattributes`), Gitleaks allowlist (`git/gitleaks.toml`), personal hook stages (`git/hooks/`), and the ownership-checking installer (`git/install-hooks.sh`) writing `~/.config/agents/hooks.d/`.
- **Shell and terminal config (`fish/`, `tmux/`, `macOS/`, `starship.toml`)**: Tracked configuration files reconciled by `bootstrap.d/links.manifest`.
- **CI and release automation (`template/ci/`, `script/`, `.github/workflows/`)**: Verification gate (`verify.yml`), reusable repository CI template (`template/ci/verify.yml`), release packager (`script/package-release.sh`), Homebrew tap sync (`script/sync-homebrew-formula.sh`), and `release.yml`.

## Package map

This is the single list of Go packages in the repository; link here instead of repeating it.

- `agents/`: CLI entry point (`main.go`), command declarations (`commands.go`), subcommand handlers (`cmd_*.go`), living-document and README guards (`docs_test.go`).
- `agents/internal/doccheck/`: Documentation invariant checker (`Run`, `LoadConfig`, `Seal`, `ScanText`) enforcing decision records, relative links, `AGENTS.md` word budgets, `CLAUDE.md` symlinks, bilingual user-guide pairs, and secret/proxy scanning.
- `agents/internal/doctor/`: Read-only diagnostics for binary alignment, harness wiring, Antigravity CLI trust, `gitleaks`, Git hook chain, global attributes, scaffold files, and bundled skill digests.
- `agents/internal/exitcode/`: Standard CLI exit codes (`0` ok, `1` advisory, `2` block, `3` malformed, `4` skip/not applicable, `5` no record).
- `agents/internal/githook/`: Ordered hook runner (repo hook → personal `<checkout>/git/hooks/` stages → built-in stage) and legacy symlink shim.
- `agents/internal/guard/`: Pre-commit secret scanning (`gitleaks`), unsafe staged path blocking, mixed-commit warnings, and `commit-msg` AI-attribution stripping.
- `agents/internal/harness/`: Harness adapters (`claude-code`, `codex`, `antigravity`) for `.agents/skills` wiring cleanup, retired hook removal, and trust instructions.
- `agents/internal/repo/`: Git repository root and `info/exclude` discovery, including linked worktree support.
- `agents/internal/safeio/`: Symlink-aware safe regular file inspection.
- `agents/internal/safetext/`: Control-character sanitization for diagnostic output.
- `agents/internal/scaffold/`: Embedded starter templates (`assets/`), idempotent repository creation (`Create` / `CreateWithLayout`), and digest-checked bundled skill updating (`SkillState`, `UpdateSkills`).
- `bootstrap.d/`: Machine provisioner CLI entry point (`main.go`) and end-to-end tests.
- `bootstrap.d/internal/change/`: Typed change planner and applier (`Planner` vs. `Applier`).
- `bootstrap.d/internal/check/`: Read-only convergence checks (`bootstrap check`) with no subprocess execution in `check.Machine`.
- `bootstrap.d/internal/manifest/`: Parser and validator for `bootstrap.d/links.manifest`.
- `bootstrap.d/internal/migrate/`: Legacy machine state migration instructions (`bootstrap migrate`).
- `bootstrap.d/internal/phase/`: Ordered provisioning phases (`preflight`, `packages`, `config`, `devtools`, `verify`).

## Data model

- **Hook chain record (`~/.config/agents/hooks.d/chain.env`)**: Key-value file (`format=1`, `binary=<path>`, `checkout=<path|->`) plus four executable scripts (`pre-commit`, `commit-msg`, `post-merge`, `post-checkout`) read by `agents githook` and verified by `agents doctor`.
- **Managed path manifest (`bootstrap.d/links.manifest`)**: Tabular rules (`link`, `seed`, `dir`) keyed by target path under `$HOME` and platform (`*` or `darwin`).
- **Bundled skill digests (`agents/internal/scaffold/scaffold.go`)**: SHA-256 digests of prior shipped bundled skills (`priorDigests`) allowing `agents init --update-skills` to update unmodified defaults without touching repository customizations.
- **Sealed archived decisions (`docs/decisions/archived/manifest.json`)**: Map of frozen historical decision records to SHA-256 digests.
