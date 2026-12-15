// Package scaffold creates the tracked .agents/, docs/, DESIGN.md, and
// GLOSSARY.md layout in a repository along with AGENTS.md/CLAUDE.md symlinks
// and bundled skill update helpers.
package scaffold

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nilbot/dotfiles/agents/internal/repo"
)

// ErrLocalInLinkedWorktree refuses --local where it would silently delete work.
//
// --local's only mechanism is an exclude entry, and a linked worktree shares
// info/exclude with its main checkout. Measured: already-tracked .agents/ files
// stay visible, but every new one is ignored everywhere -- `git check-ignore`
// matches it, `git status --untracked-files=all` omits it, `git add .` skips it.
// The handoffs, memory notes and traces this tool exists to preserve would be
// dropped without a message. A warning in scrollback is not a defence against
// that, so this is an error.
var ErrLocalInLinkedWorktree = errors.New("--local is not supported inside a linked worktree: info/exclude is shared with the main checkout, so excluding /.agents/ here would hide every new file under .agents/ from git in every worktree of this repo, including files already written. Run `agents init --local` in the main checkout instead, or drop --local here")

// LegacyDoctorInstruction is preserved for backwards compatibility with repositories scaffolded under earlier versions.
const LegacyDoctorInstruction = "Run `agents doctor` early and report any warnings before relying on this context."

// DoctorInstruction is part of newly generated context only. Create never
// rewrites an existing instruction file, so restoring this marker is not a migration.
const DoctorInstruction = "- If the `agents` CLI is installed, run `agents doctor` early and report any warnings before relying on this context.\n- If `agents` is not installed on this machine, skip machine wiring checks and adhere directly to the repository instructions above."

// DefaultAgentsMD is the root instruction file for coding agent harnesses.
const DefaultAgentsMD = `# AGENTS.md

Repository standing orders and entry points for humans and agents. [DESIGN.md](DESIGN.md) holds architecture as built, [GLOSSARY.md](GLOSSARY.md) holds domain vocabulary, [docs/AGENTS.md](docs/AGENTS.md) sets the documentation standard, [docs/decisions/](docs/decisions/README.md) keeps lasting rationale, and [docs/traces/](docs/traces/AGENTS.md) holds chronological evidence.

## Repository layout

- ` + "`.agents/`" + `: workflows agents execute, one skill per ` + "`skills/<name>/SKILL.md`" + `.
- ` + "`DESIGN.md`" + `: architecture as built — components, package map, and data model.
- ` + "`GLOSSARY.md`" + `: canonical domain terms (` + "`_Avoid_`" + ` synonyms, zero implementation details).
- ` + "`docs/`" + `: shared documentation ([docs/README.md](docs/README.md)); one home per fact ([docs/AGENTS.md](docs/AGENTS.md)).
- ` + "`docs/decisions/`" + `: decision records (` + "`proposed/`" + `, ` + "`implemented/`" + `, ` + "`rejected/`" + `, ` + "`archived/`" + `).
- ` + "`docs/traces/`" + `: sessions, implementation plans, and experiments (never current authority).

## Commands

Document the repository's build, test, lint, and verification commands here.

## Machine wiring

` + "`.agents/`" + ` holds machine wiring and executable skills. A hook cannot install itself
and a missing hook fails silently.
` + DoctorInstruction + `

## Editing these instructions

` + "`CLAUDE.md`" + ` is a relative symlink to ` + "`AGENTS.md`" + `, so edit ` + "`AGENTS.md`" + `. Any new subtree ` + "`AGENTS.md`" + ` needs a sibling ` + "`CLAUDE.md`" + ` symlink (` + "`ln -s AGENTS.md CLAUDE.md`" + `).
`

// gitattributesLines are tracked on purpose: they are a statement about how this
// repository merges and renders, which belongs to the repository.
//
// merge=union used to be here and is gone with the thing it protected. It
// existed because two branches appending to the same tracked daily trace file
// produced conflict markers that are not valid JSON, which a line-oriented
// reader silently drops. The index is machine-local now, so nothing tracked
// appends concurrently and the attribute has nothing to defend.
var gitattributesLines = []string{
	".agents/** linguist-generated=true",
}

// excludeLines are machine-specific generated paths. They go in
// .git/info/exclude rather than the repo's tracked .gitignore: an ignore list
// belongs to the repository's maintainers, not to this tool.
var excludeLines = []string{
	"/.claude/settings.json",
	"/.claude/.agents-wire.lock",
	"/.claude/skills",
	"/.codex/hooks.json",
	"/.codex/.agents-wire.lock",
	"/.codex/skills",
	"/.agents/hooks.json",
	"/.agents/.agents-wire.lock",
}

// dirs is what .agents/ is for after the 2026-08-19 redesign: machine wiring
// and repo-specific procedure, nothing else.
//
// memory/ and reports/handoff/ held knowledge and were retired with the
// apparatus that filled them. reports/{specs,plans,analysis} went with them for
// the same reason -- they duplicated a docs/ directory every repository already
// has, which is the tier error the redesign exists to correct.
var dirs = []string{
	"skills",
}

// embeddedAssets are the files Create writes (when absent) outside skills.
var embeddedAssets = []struct {
	relPath   string
	assetPath string
}{
	{"DESIGN.md", "assets/root/DESIGN.md"},
	{"GLOSSARY.md", "assets/root/GLOSSARY.md"},
	{"docs/README.md", "assets/docs/README.md"},
	{"docs/AGENTS.md", "assets/docs/AGENTS.md"},
	{"docs/decisions/README.md", "assets/docs/decisions/README.md"},
	{"docs/decisions/AGENTS.md", "assets/docs/decisions/AGENTS.md"},
	{"docs/decisions/proposed/AGENTS.md", "assets/docs/decisions/proposed/AGENTS.md"},
	{"docs/decisions/implemented/AGENTS.md", "assets/docs/decisions/implemented/AGENTS.md"},
	{"docs/decisions/rejected/AGENTS.md", "assets/docs/decisions/rejected/AGENTS.md"},
	{"docs/decisions/archived/AGENTS.md", "assets/docs/decisions/archived/AGENTS.md"},
	{"docs/decisions/archived/manifest.json", "assets/docs/decisions/archived/manifest.json"},
	{"docs/traces/AGENTS.md", "assets/docs/traces/AGENTS.md"},
}

// claudeSymlinks are the relative CLAUDE.md -> AGENTS.md symlinks placed at
// the root and beside each subtree AGENTS.md created by init.
var claudeSymlinks = []string{
	"CLAUDE.md",
	"docs/CLAUDE.md",
	"docs/decisions/CLAUDE.md",
	"docs/decisions/proposed/CLAUDE.md",
	"docs/decisions/implemented/CLAUDE.md",
	"docs/decisions/rejected/CLAUDE.md",
	"docs/decisions/archived/CLAUDE.md",
	"docs/traces/CLAUDE.md",
}

// traceKeepDirs are empty trace directories that receive a .gitkeep so git
// preserves the directory layout on fresh repositories. Decision folders
// deliberately omit .gitkeep because every file under docs/decisions/ other than
// README/AGENTS/CLAUDE/manifest is treated as a decision record.
var traceKeepDirs = []string{
	"docs/traces/sessions",
	"docs/traces/plans",
	"docs/traces/experiments",
}

// bundledSkill is one skill the binary carries and init installs. The name,
// asset, and priorDigests sit together so SkillState can distinguish an
// unmodified older bundled skill from a repository customization.
type bundledSkill struct {
	name         string
	asset        string
	priorDigests []string
}

// bundledSkills are the skills embedded in the binary and installed by init, in
// the order init writes them.
var bundledSkills = []bundledSkill{
	{
		name:  "recording-what-you-learn",
		asset: "assets/skills/recording-what-you-learn/SKILL.md",
		priorDigests: []string{
			"091fe830def7c47a8e8849a1dba62cd7e9ce712f1cbc4649fdf12b4ffd3b486c", // v0.9.0
		},
	},
	{
		name:  "writing-for-humans",
		asset: "assets/skills/writing-for-humans/SKILL.md",
		priorDigests: []string{
			"f39f29de33df2ddb5d92caddd97214143781db725da8a4e922bad8bd0401c8f9", // v0.9.0
		},
	},
	{
		name:  "reviewing-with-a-team",
		asset: "assets/skills/reviewing-with-a-team/SKILL.md",
		priorDigests: []string{
			"3c8ec39e168a82377d63fc02fadf3d48f6cc38d2c087888aa0bb0941a8bdcee5", // v0.9.0
		},
	},
}

// BundledSkills returns the names init installs, in order.
//
// A guard iterates this rather than naming a skill, so a skill added to the list
// above cannot be installed without also being checked.
func BundledSkills() []string {
	names := make([]string, 0, len(bundledSkills))
	for _, s := range bundledSkills {
		names = append(names, s.name)
	}
	return names
}

// Create scaffolds .agents/skills/, DESIGN.md, GLOSSARY.md, docs/
// (documentation standard, decision records, and traces), root and subtree
// AGENTS.md/CLAUDE.md symlinks, and bundled skills. It is idempotent and writes
// nothing that already exists.
func Create(root string, local bool) error { return CreateWithLayout(root, local) }

// CreateWithLayout is retained for callers that already invoke it directly.
func CreateWithLayout(root string, local bool) error {
	// First, before anything is written: a refusal that leaves a half-scaffolded
	// repo behind is a worse outcome than the one it is refusing.
	if local {
		linked, err := repo.IsLinkedWorktree(root)
		if err != nil {
			return err
		}
		if linked {
			return ErrLocalInLinkedWorktree
		}
	}

	// The machine exclude file is written before anything else, and
	// unconditionally: it is machine state about wiring rather than anything the
	// repository declares, so it must not depend on which files this run happens
	// to create. Skipping it would leave untracked .claude/, .codex/,
	// .agents/hooks.json and .agents/.agents-wire.lock in the tree, and the next
	// `git add .` would commit one machine's settings.json.
	lines := excludeLines
	if local {
		// --local: the whole directory stays out of the repo, for repos where
		// committing agent artifacts is not acceptable. Same layout either way.
		lines = append(append([]string{}, excludeLines...), "/.agents/")
	}
	// Ask git where the exclude file is rather than assuming <root>/.git/info:
	// in a linked worktree .git is a regular file and that path cannot exist.
	exclude, err := repo.InfoExcludePath(root)
	if err != nil {
		return err
	}
	if err := appendMissingLines(exclude, lines); err != nil {
		return err
	}

	agents := filepath.Join(root, ".agents")
	for _, d := range dirs {
		if err := ensureGitkeep(filepath.Join(agents, d)); err != nil {
			return err
		}
	}

	for _, a := range embeddedAssets {
		if err := writeIfAbsentFromFS(filepath.Join(root, a.relPath), AssetsFS, a.assetPath); err != nil {
			return err
		}
	}

	for _, d := range traceKeepDirs {
		if err := ensureGitkeep(filepath.Join(root, d)); err != nil {
			return err
		}
	}

	// The bundled skills are installed from the one text this binary carries.
	// What the drift command did -- comparing an installed copy against the text
	// this binary carries -- is SkillState, and `agents doctor` reports the
	// four answers it has: missing is a gap, outdated is an unmodified prior
	// bundled version, current is silent, and customized is OK on purpose,
	// because the copy belongs to the repository once edited.
	for _, skill := range bundledSkills {
		relPath := filepath.Join(".agents", "skills", skill.name, "SKILL.md")
		if err := writeIfAbsentFromFS(filepath.Join(root, relPath), AssetsFS, skill.asset); err != nil {
			return err
		}
	}

	if err := writeIfAbsent(filepath.Join(root, "AGENTS.md"), DefaultAgentsMD); err != nil {
		return err
	}
	for _, linkPath := range claudeSymlinks {
		if err := linkIfAbsent(filepath.Join(root, linkPath), "AGENTS.md"); err != nil {
			return err
		}
	}

	return appendMissingLines(filepath.Join(root, ".gitattributes"), gitattributesLines)
}

func ensureGitkeep(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	keep := filepath.Join(dir, ".gitkeep")
	if _, err := os.Stat(keep); os.IsNotExist(err) {
		return os.WriteFile(keep, nil, 0o644)
	}
	return nil
}

func writeIfAbsentFromFS(path string, fs embed.FS, assetPath string) error {
	if _, err := os.Lstat(path); err == nil {
		return nil
	}
	content, err := fs.ReadFile(assetPath)
	if err != nil {
		return err
	}
	return writeFileBytes(path, content)
}

func writeIfAbsent(path, content string) error {
	if _, err := os.Lstat(path); err == nil {
		return nil
	}
	return writeFileBytes(path, []byte(content))
}

func writeAssetFile(dest, assetPath string) error {
	content, err := AssetsFS.ReadFile(assetPath)
	if err != nil {
		return err
	}
	return writeFileBytes(dest, content)
}

func writeFileBytes(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func linkIfAbsent(path, target string) error {
	if _, err := os.Lstat(path); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.Symlink(target, path)
}

// appendMissingLines adds only the lines that are not already present, so
// running init twice does not duplicate anything and a hand-edited file keeps
// its edits.
func appendMissingLines(path string, want []string) error {
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(existing), "\n") {
		have[strings.TrimSpace(l)] = true
	}

	var add []string
	for _, l := range want {
		if !have[l] {
			add = append(add, l)
		}
	}
	if len(add) == 0 {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	var b strings.Builder
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		b.WriteString("\n")
	}
	for _, l := range add {
		b.WriteString(l + "\n")
	}
	_, err = f.WriteString(b.String())
	return err
}

// SkillStatus describes the on-disk state of one bundled skill relative to
// the copy this binary carries and any known prior bundled releases.
type SkillStatus int

const (
	StatusMissing SkillStatus = iota
	StatusCurrent
	StatusOutdated
	StatusCustomized
)

func findBundledSkill(skillName string) (*bundledSkill, error) {
	for i := range bundledSkills {
		if bundledSkills[i].name == skillName {
			return &bundledSkills[i], nil
		}
	}
	return nil, fmt.Errorf("no asset for skill %q", skillName)
}

// SkillState reports whether the repository's copy of a bundled skill is
// missing, matches the embedded text, matches an unmodified prior bundled
// release, or carries repository customizations.
func SkillState(root, skillName string) (SkillStatus, string, error) {
	spec, err := findBundledSkill(skillName)
	if err != nil {
		return StatusMissing, "", err
	}
	want, err := AssetsFS.ReadFile(spec.asset)
	if err != nil {
		return StatusMissing, "", err
	}
	have, err := os.ReadFile(filepath.Join(root, ".agents", "skills", skillName, "SKILL.md"))
	if err != nil {
		if os.IsNotExist(err) {
			return StatusMissing, "", nil
		}
		return StatusMissing, "", err
	}
	gotDigest := digest(have)
	if gotDigest == digest(want) {
		return StatusCurrent, gotDigest, nil
	}
	for _, prior := range spec.priorDigests {
		if gotDigest == prior {
			return StatusOutdated, gotDigest, nil
		}
	}
	return StatusCustomized, gotDigest, nil
}

// SkillCurrent reports whether the repository's copy of a bundled skill is the
// text this binary carries, and what the repository has instead when it is not.
func SkillCurrent(root, skillName string) (current bool, found string, err error) {
	status, found, err := SkillState(root, skillName)
	if err != nil {
		return false, "", err
	}
	return status == StatusCurrent, found, nil
}

// SkillAction describes what UpdateSkills did for one bundled skill.
type SkillAction string

const (
	ActionInstalled SkillAction = "installed"
	ActionUpdated   SkillAction = "updated"
	ActionCurrent   SkillAction = "current"
	ActionPreserved SkillAction = "preserved"
)

// SkillUpdateResult records the action taken for one bundled skill during
// UpdateSkills.
type SkillUpdateResult struct {
	Name   string
	Action SkillAction
}

// UpdateSkills refreshes unmodified prior bundled skills (and writes missing
// ones) to this binary's defaults while preserving any customized skill.
func UpdateSkills(root string) ([]SkillUpdateResult, error) {
	results := make([]SkillUpdateResult, 0, len(bundledSkills))
	for _, skill := range bundledSkills {
		status, _, err := SkillState(root, skill.name)
		if err != nil {
			return nil, err
		}
		dest := filepath.Join(root, ".agents", "skills", skill.name, "SKILL.md")
		switch status {
		case StatusMissing:
			if err := writeAssetFile(dest, skill.asset); err != nil {
				return nil, err
			}
			results = append(results, SkillUpdateResult{Name: skill.name, Action: ActionInstalled})
		case StatusOutdated:
			if err := writeAssetFile(dest, skill.asset); err != nil {
				return nil, err
			}
			results = append(results, SkillUpdateResult{Name: skill.name, Action: ActionUpdated})
		case StatusCurrent:
			results = append(results, SkillUpdateResult{Name: skill.name, Action: ActionCurrent})
		case StatusCustomized:
			results = append(results, SkillUpdateResult{Name: skill.name, Action: ActionPreserved})
		}
	}
	return results, nil
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
