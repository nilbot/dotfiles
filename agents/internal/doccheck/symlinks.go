package doccheck

import (
	"path"
	"slices"
	"strings"
)

// checkSymlinks applies the claude-symlink rule to non-excluded paths outside
// ExcludeSymlinks. Every AGENTS.md requires a sibling CLAUDE.md symlink
// pointing to AGENTS.md, and every CLAUDE.md must be a symlink to AGENTS.md
// with a listed sibling AGENTS.md. When RequireClaudeSkillsSymlink is true and
// .agents/skills/ is populated, .claude/skills must symlink to ../.agents/skills.
func checkSymlinks(c *corpus) []Finding {
	var out []Finding
	fail := func(p, msg string) {
		out = append(out, Finding{p, 0, "claude-symlink", msg})
	}
	for _, p := range c.activeFiles {
		if c.excludeSymlinks[p] {
			continue
		}
		dir := path.Dir(p)
		switch path.Base(p) {
		case "AGENTS.md":
			sibling := path.Join(dir, "CLAUDE.md")
			if c.excludeSymlinks[sibling] || c.isExcluded(sibling) {
				continue
			}
			if !c.listed[sibling] {
				fail(p, "has no CLAUDE.md beside it; add one with ln -s AGENTS.md CLAUDE.md")
			}
		case "CLAUDE.md":
			target, isLink := c.targets[p]
			switch {
			case !isLink:
				fail(p, "must be a symlink to AGENTS.md")
			case target != "AGENTS.md":
				fail(p, "must link to exactly AGENTS.md")
			case !c.listed[path.Join(dir, "AGENTS.md")]:
				fail(p, "has no listed AGENTS.md beside it")
			}
		}
	}
	if c.requireClaudeSkillsSymlink &&
		!c.excludeSymlinks[".claude/skills"] && !c.isExcluded(".claude/skills") &&
		slices.ContainsFunc(c.activeFiles, func(p string) bool { return strings.HasPrefix(p, ".agents/skills/") }) {
		target, isLink := c.targets[".claude/skills"]
		switch {
		case !c.listed[".claude/skills"]:
			fail(".claude/skills", "isn't listed; it must be a symlink to ../.agents/skills")
		case !isLink:
			fail(".claude/skills", "must be a symlink to ../.agents/skills")
		case target != "../.agents/skills":
			fail(".claude/skills", "must link to exactly ../.agents/skills")
		}
	}
	return out
}
