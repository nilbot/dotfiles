package doccheck

import (
	"fmt"
	"path"
	"strings"
)

const (
	defaultRootBudget    = 1500
	defaultDocsBudget    = 1400
	defaultSubtreeBudget = 600
)

func defaultBudgetFor(p string) int {
	switch p {
	case "AGENTS.md":
		return defaultRootBudget
	case "docs/AGENTS.md":
		return defaultDocsBudget
	default:
		return defaultSubtreeBudget
	}
}

// checkBudgets counts words outside fenced code blocks for every non-excluded
// listed AGENTS.md. When budgets is non-nil (including an explicit empty map
// from config), every non-excluded AGENTS.md must have an entry and every key
// must name a non-excluded listed AGENTS.md. When budgets is nil (zero-config),
// built-in defaults apply without requiring a config map.
func checkBudgets(c *corpus, budgets map[string]int) []Finding {
	explicit := budgets != nil
	var out []Finding
	for _, p := range c.activeFiles {
		if path.Base(p) != "AGENTS.md" {
			continue
		}
		var budget int
		if explicit {
			var ok bool
			budget, ok = budgets[p]
			if !ok {
				out = append(out, Finding{p, 0, "budget-missing", "has no entry in " + c.configDisplayPath()})
				continue
			}
		} else {
			budget = defaultBudgetFor(p)
		}
		data, ok := c.content[p]
		if !ok {
			if _, isLink := c.targets[p]; isLink {
				out = append(out, Finding{p, 0, "budget", "must be a regular file, not a symlink"})
			}
			continue
		}
		words := 0
		for _, line := range prose(data) {
			words += len(strings.Fields(line))
		}
		if words > budget {
			out = append(out, Finding{p, 0, "budget", fmt.Sprintf("%d words, over its budget of %d", words, budget)})
		}
	}
	for p := range budgets {
		if path.Base(p) == "AGENTS.md" && c.listed[p] && !c.isExcluded(p) {
			continue
		}
		if flagged(p) {
			out = append(out, Finding{c.configDisplayPath(), 0, "budget-missing",
				"an entry isn't a listed AGENTS.md; its key is withheld because it matches a secret or proxy pattern"})
			continue
		}
		if c.listed[p] && c.isExcluded(p) {
			out = append(out, Finding{p, 0, "budget-missing", "has an entry in " + c.configDisplayPath() + " but is excluded"})
			continue
		}
		out = append(out, Finding{p, 0, "budget-missing", "has an entry in " + c.configDisplayPath() + " but isn't a listed AGENTS.md"})
	}
	return out
}
