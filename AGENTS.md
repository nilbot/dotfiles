# AGENTS.md

Standing orders and repository entry points for `dotfiles`. [DESIGN.md](DESIGN.md) holds architecture as built, [GLOSSARY.md](GLOSSARY.md) holds domain vocabulary, [docs/AGENTS.md](docs/AGENTS.md) sets the documentation standard, [docs/decisions/](docs/decisions/README.md) keeps lasting rationale, [docs/traces/](docs/traces/AGENTS.md) holds chronological evidence, and [docs/qna/](docs/qna/README.md) holds topic-indexed empirical answers.

## Repository layout

- `.agents/`: repository-specific configuration and workflows (`.agents/doccheck.json` and `.agents/skills/`); prose docs live in `docs/`.
- `agents/`: the `agents` Go module (`init`, `wire`, `doctor`, `doccheck`, `guard`, `githook`, `version`, `help`).
- `bootstrap`, `bootstrap.d/`: the machine provisioner shim, Go module, `links.manifest`, and `Brewfile`.
- `global/`: machine-global `AGENTS.md` and `global/skills/` craft skills, symlinked to `~/.dsh/AGENTS.md`, `~/.gemini/AGENTS.md`, `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, and `~/.agents/skills/` via `bootstrap.d/links.manifest`.
- `git/`, `fish/`, `tmux/`, `macOS/`, `starship.toml`: tracked machine configs and global Git hook installer.
- `script/`, `template/`: release packaging, Homebrew tap sync, and reusable CI verification template.
- `docs/`: shared documentation ([docs/README.md](docs/README.md)); one home per fact ([docs/AGENTS.md](docs/AGENTS.md)).

## Commands and standards

- **Go modules (`agents/`, `bootstrap.d/`)**: Use Go 1.26+ standard tooling (`gofmt -l .`, `go vet ./...`, `go test -count=1 ./...`, `go test -count=1 -race ./...`). Keep strict non-mutation and idempotency invariants across `plan`, `check`, and `doctor`.
- **Provisioner verification**: Run `./bootstrap check` (and `./bootstrap plan workstation` when modifying phases or `links.manifest`).
- **Fish & shell scripts**: Keep `fish/`, `git/install-hooks.sh`, and `script/` idempotent, POSIX-portable where CI runs them, and protective of existing machine state.
- **Branch protection & PR policy**: Direct pushes to `master` are blocked by GitHub ruleset `21769474`. Work on feature branches and merge via PR after passing the `gate` CI job.
- **CLI Documentation Invariant**: Whenever any `agents` command, subcommand, flag, or signature changes, update `agents/README.md`, `README.md`, `agents/commands.go` help text, and affected `docs/` records in the same change set.
- **Planning**: Write specs/decisions to `docs/decisions/` and plans to `docs/traces/plans/` directly; do not use Antigravity's `RequestFeedback: true` plan artifacts.
- **Evidence before assertions**: Run the relevant test suites (`agents`, `bootstrap.d`, `./bootstrap check`, `agents doctor`) before claiming work is complete.

## Machine wiring

`.agents/` holds machine wiring and executable skills. A hook cannot install itself and a missing hook fails silently.
- If the `agents` CLI is installed, run `agents doctor` early and report any warnings before relying on this context.
- If `agents` is not installed on this machine, skip machine wiring checks and adhere directly to the repository instructions above.

## Editing these instructions

`CLAUDE.md` is a relative symlink to `AGENTS.md`, so edit `AGENTS.md`. Any new subtree `AGENTS.md` needs a sibling `CLAUDE.md` symlink (`ln -s AGENTS.md CLAUDE.md`).
