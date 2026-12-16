# Decision: Move personal craft skills from per-repo bundling to global/skills/

Status: implemented

## Problem

From `v0.8.0` through `v0.11.0`, `agents init` embedded `recording-what-you-learn`, `writing-for-humans`, and `reviewing-with-a-team` into every scaffolded repository's `.agents/skills/` directory. Treating operator-wide craft skills as per-repo assets caused two failures at once:

1. **Unnecessary update and parity complexity.** Updating any craft skill required bumping `priorDigests` in `agents/internal/scaffold/scaffold.go`, cutting an `agents` release, running `agents init --update-skills` across every repository, and maintaining three skill-parity tests in [the doc test suite](../../../../agents/docs_test.go).
2. **Global instructions outpaced per-repo copies.** [The machine-global instruction file](../../../../global/AGENTS.md) instructs Antigravity and DSH to load all three skills in every repository, yet non-initialized repositories (third-party checkouts, scratch folders, or older initialized repositories) lacked them while stale copies in `~/.dsh/skills/` drifted from the repository source.

## Decision

Move `recording-what-you-learn`, `writing-for-humans`, and `reviewing-with-a-team` to [global/skills/](../../../../global/skills/) and manage per-skill symlinks under `~/.agents/skills/<name>` via [links.manifest](../../../../bootstrap.d/links.manifest). Both Antigravity and DSH (`@deepseek-ai/dsh-skill-filesystem` with `agentsHome`) read `~/.agents/skills/` natively across every workspace.

Remove bundled skill delivery (`bundledSkills`, `priorDigests`, `SkillState`, `SkillCurrent`, `UpdateSkills`), `--update-skills`, `agents/internal/scaffold/assets/skills/`, and `scaffold:skill-*` doctor checks from `agents`. `agents init` keeps creating `.agents/skills/.gitkeep` so repositories retain `.agents/skills/` for repository-specific workflow skills owned exclusively by that repo.

To preserve the rule documented in [the `.claude/skills` Q&A](../../../qna/why-is-claude-skills-a-real-directory.md), `bootstrap.d/links.manifest` links each individual skill directory rather than `~/.agents/skills/` as a whole, leaving harness-installed skills in `~/.agents/skills/` untouched.

## Alternatives considered

| Choice | What we give up | What would let us revisit |
|---|---|---|
| Move the 3 craft skills to `global/skills/` and strip per-repo bundling from `agents` (chosen) | External collaborators cloning a repo without these dotfiles do not inherit the operator's personal writing or review skills unless the repo adds its own. | A multi-maintainer repository standardizes on one shared harness and wants repo-enforced authoring skills for every contributor, in which case that repository can commit its own files under `.agents/skills/`. |
| Keep per-repo bundling via `agents init --update-skills` alongside global symlinks | Retains release-coupled `priorDigests` maintenance, dual skill copies, and repo-by-repo `--update-skills` migrations while solving only the missing-global half. | Never simpler for mixed-harness solo maintenance. |
| Symlink the entire `~/.agents/skills/` directory to `global/skills/` | Harnesses writing skills into `~/.agents/skills/` pollute the tracked dotfiles checkout (reproducing the incident recorded in `why-is-claude-skills-a-real-directory.md`). | Excluded by the placement rule (`links.manifest` symlinks a path only when nothing else writes to it). |

## Consequences

- Editing a craft skill under `global/skills/` takes effect immediately across all repositories and scratch directories on the machine with no `agents` release or `--update-skills` sweep.
- [TestGlobalSkillsAreWiredInLinksManifest](../../../../agents/docs_test.go) guarantees every directory under `global/skills/` has a matching `link global/skills/<name> .agents/skills/<name> *` row in `bootstrap.d/links.manifest` and cites no dated document of this checkout.
- This supersedes the bundled-skill delivery sections of [two-tier agent context](../../implemented/architecture/2026-08-29-two-tier-context-and-llm-migration-architecture.md) and retires [the v0.9.0 skill-bundling plan](../../../traces/plans/2026-10-12-bundle-the-authoring-skills-plan.md). Existing repositories that already hold copies of the three craft skills under `.agents/skills/` keep working untouched, and can delete them whenever convenient.
