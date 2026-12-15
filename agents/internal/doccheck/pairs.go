package doccheck

import (
	"fmt"
	"slices"
	"strings"
)

// checkPairs applies the pair rule to pages under docs/user/ when either
// cfg.BilingualUserDocs is enabled or at least one *.zh.md page is present
// under docs/user/: each x.md has a twin x.zh.md with matching ATX heading
// levels.
func checkPairs(c *corpus) []Finding {
	hasZh := slices.ContainsFunc(c.activeFiles, func(p string) bool {
		return strings.HasPrefix(p, "docs/user/") && strings.HasSuffix(p, ".zh.md")
	})
	if !c.bilingualUserDocs && !hasZh {
		return nil
	}

	var out []Finding
	for _, p := range c.activeFiles {
		data, ok := c.content[p]
		if !ok || !strings.HasPrefix(p, "docs/user/") || !strings.HasSuffix(p, ".md") {
			continue
		}
		base, zh := strings.CutSuffix(p, ".zh.md")
		twin := base + ".md"
		if !zh {
			twin = strings.TrimSuffix(p, ".md") + ".zh.md"
		}
		if !c.listed[twin] {
			out = append(out, Finding{p, 0, "pair", "has no twin " + twin})
			continue
		}
		twinData, ok := c.content[twin]
		if zh || !ok {
			continue
		}
		levels, at := headingLevels(data)
		twinLevels, _ := headingLevels(twinData)
		i := 0
		for i < len(levels) && i < len(twinLevels) && levels[i] == twinLevels[i] {
			i++
		}
		if i < len(levels) || i < len(twinLevels) {
			line := 0
			if i < len(levels) {
				line = at[i]
			}
			out = append(out, Finding{p, line, "pair", fmt.Sprintf("its heading levels differ from %s's from heading %d on", twin, i+1)})
		}
	}
	return out
}

func headingLevels(data []byte) (levels, lines []int) {
	for i, line := range prose(data) {
		if level, _ := heading(line); level > 0 {
			levels = append(levels, level)
			lines = append(lines, i+1)
		}
	}
	return levels, lines
}
