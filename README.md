# dotfiles

Configuration for this machine, and the provisioner that applies it.

## Provisioning

```sh
./bootstrap plan  workstation    # what it would do, changing nothing
./bootstrap apply workstation    # do it
./bootstrap check                # is this machine still converged
./bootstrap migrate              # what needs migrating, and how
```

`plan`, `apply` and `check` take a profile. `workstation` is the whole machine.
`dotfiles` is preflight, config and verify only — no sudo, no network, no
package manager, no login-shell change — which is what makes it safe in a
container or on a machine whose packages are managed elsewhere.

Exit codes: `0` ok, `1` advisory, `2` block, `3` malformed input, `4` not
applicable. `./bootstrap --help` prints the full surface.

`./bootstrap` is a small shell shim that builds `bootstrap.d/` and hands over to
it. It installs nothing: on a machine without Go it refuses and names the exact
command to run first.

**Linux is partly proven, and the boundary matters.** Every pull request and
every push to `master` runs two container jobs:

- **the `dotfiles` profile, gated in full** on `debian:stable-slim` — `plan`,
  `apply` and `check` all exit 0, and `check` runs *after* `apply` so the claim
  is convergence rather than "the applier reported success".
- **the `workstation` profile, gated as far as stage zero** — the first step of
  the `packages` phase, which installs Homebrew's own prerequisites before
  Homebrew exists — on
  `debian:stable-slim` and `archlinux:base`, asserting the run reaches stage
  zero and that its prerequisites exist afterwards.

Beyond stage zero, `apply workstation` has been observed running every phase to
completion and exiting 0 on both images (2026-08-17), but that is **not gated,
and its exit code is not a convergence claim** — the verify phase reports and
returns nil by design, so `apply` exits 0 while verify reports failures on Debian. Those failures, plus the two standing gaps — `plan` exits 2 for
`workstation` on a machine lacking Homebrew or fish, and Linux has no managed
nerd font — are recorded with the rest in
[spec 2](docs/design/2026-08-07-spec-2-dotfiles-hygiene.md#known-gaps-2026-08-11),
which is the authority. This paragraph is a summary of it and will go stale
first.

## The personal build and the Makefile that produced it (deleted 2026-10-09)

**Deleted 2026-10-09.** Provisioning stopped building `agents` — the devtools
phase resolves the released binary now and passes `--adopt-owned` to the
installer. Nothing is left of it: the `make agents` target, the Makefile that
carried it, and the test pins that asserted it all went the same day. That build
compiled this checkout into
`~/bin/agents`, a second `agents` beside the released one, and the two owners
disagreed about which binary the hook chain ran — measured here as
`bootstrap apply workstation` exiting 2 in the devtools preflight. The decision is
2026-10-09: the checkout build is gone, and the chain — the directory `core.hooksPath` names and
the entries in it — points at the released binary.
Provisioning belongs to `./bootstrap`. For an inner loop, `cd agents && go build -o /tmp/agents .` writes no global path
and installs nothing.

`make release` ran `script/package-release.sh` and nothing else; the script is
the entry point, and the Makefile that wrapped it is gone.

**Why the target was dangerous — kept, because the reasoning outlives it.** The
binary was stamped with the checkout it was built from, and the target wrote the
single global `~/bin/agents`, so from a linked worktree it published a binary
stamped to a temporary path. Delete that worktree and the stamp named nothing:
`doctor` still passed, because it compared paths that agreed with each other,
while the git hook chain found no extras directory and silently ran none of the
personal hooks, at exit 0. That silent class is what the identity work exists to
remove.

## The `agents` tool

`agents` scaffolds a repository's agent context and maintains the machine
around it: `init` writes the tree, `wire` removes the entries an earlier version
installed, `doctor`
reports state, and the binary doubles as the git hook dispatcher and the
pre-commit guard. It does **not** manage knowledge — that half was retired on
2026-08-20, and what a repository knows now lives in its own `docs/`, written
by instruction rather than by a command.
The design that established this was deleted 2026-10-12.

Repositories initialized by `agents init` follow a **ledgerly-style layout** with a root `GLOSSARY.md` and `DESIGN.md`:
- **Root entry points**: `AGENTS.md` (with `CLAUDE.md -> AGENTS.md` symlink), `DESIGN.md` (architecture as built), and `GLOSSARY.md` (canonical domain terms and `_Avoid_` synonyms, zero implementation details).
- **Shared docs & workflows**: `docs/AGENTS.md` (one home per fact, writing rules, budgets), `docs/decisions/` (proposed, implemented, rejected, archived), `docs/traces/` (sessions, plans, experiments), and executable skills in `.agents/skills/`. Note: this `dotfiles` checkout itself still uses the legacy `docs/{design,plans,journal,qna}` layout until migrated separately.

`agents help <command>` explains any command in full, and `agents help` omits `githook`, which only a chain entry invokes. When to write something
down is in `.agents/skills/recording-what-you-learn/`.

The prose here is hand-written because knowing *when* to reach for a command is
judgment. Only the table between the markers is derived, and it comes from the
same declarations `agents help` reads, so it cannot describe a command set the
binary does not have. If it drifts, regenerate it rather than editing it:

```bash
agents help --render=markdown
```

<!-- BEGIN GENERATED: agents help --render=markdown -->
| Command | What |
|---|---|
| `agents help` | print the listing, or one command's page |
| `agents init` | create .agents/, docs/, GLOSSARY.md, DESIGN.md, and wiring |
| `agents wire` | remove this tool's entries from harness configs |
| `agents doctor` | report wiring, trust, and scaffold state |
| `agents version` | print binary version and build provenance |
| `agents guard` | pre-commit checks (the only command that blocks) |
| `agents githook` | run one Git hook for the chain entry that invoked it |
<!-- END GENERATED -->

A **harness** is an AI coding tool whose config file this repository edits —
Claude Code, Codex, Antigravity. `wire` is the command that reconciles those
files.

## Development & Contributing

- **Branch Protection & Pull Requests**: Direct pushes to `master` are prohibited by GitHub Rulesets. All contributions, features, and documentation fixes must be developed on dedicated branches and merged via Pull Requests.
- **Verification Gate**: Pull Requests must pass the required CI verification workflow (`gate` job) before merging.
- **Documentation Invariant**: Whenever an `agents` CLI command, subcommand, or flag is added, changed, or retired, `agents/README.md`, `README.md`, help texts (`agents help`), and `docs/` must be updated in the same change set.

## Layout

| Path | What |
|---|---|
| `bootstrap`, `bootstrap.d/` | the provisioner: shim, phases, `links.manifest`, `Brewfile` |
| `agents/` | the `agents` binary — repository scaffold, harness wiring, the git hook dispatcher, and the pre-commit guard |
| `AGENTS.md`, `CLAUDE.md` | Tier 1 canonical root router and harness compatibility symlink |
| `.agents/` | Tier 2 repository engineering guidelines (`.agents/AGENTS.md`), bundled skills (`.agents/skills/`), and Antigravity's wiring config (`.agents/hooks.json`) |
| `fish/`, `tmux/`, `macOS/`, `starship.toml` | tracked configuration, reconciled by `bootstrap.d/links.manifest` |
| `git/` | partly the manifest's (`gitignore_global`, the local template) and partly `install-hooks.sh`'s: `~/.gitattributes` and `core.hooksPath` are the installer's, not the manifest's |
| `docs/` | 4-store layout: `design/` living specs, `plans/` implementation plans, `journal/` dated records, `qna/` answers by question |

Start with [the spec index](docs/design/README.md).
