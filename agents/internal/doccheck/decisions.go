package doccheck

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// manifestPath is the manifest of sealed records: a JSON object from the
// repo-relative path of each archived record to its lowercase hex SHA-256.
const manifestPath = "docs/decisions/archived/manifest.json"

var lifecycles = []string{"proposed", "implemented", "rejected", "archived"}

var (
	// recordPath is the decision-path rule; its group is the lifecycle.
	recordPath = regexp.MustCompile(`^docs/decisions/(proposed|implemented|rejected|archived)/(?:feature|bug-fix|simplification|architecture|process|testing)/[0-9]{4}-[0-9]{2}-[0-9]{2}-[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)

	titleLine    = regexp.MustCompile(`^# Decision: \S`)
	rejectedLine = regexp.MustCompile(`^Status: rejected — \S`)
	archivedLine = regexp.MustCompile(`^Archived: [0-9]{4}-[0-9]{2}-[0-9]{2}$`)
)

// The "## " sections each lifecycle requires and forbids. Problem isn't
// listed: it must be the first "## " heading of every record outside
// archived/, which records under archived/ are exempt from.
var (
	requiredSections = map[string][]string{
		"proposed":    {"Proposal", "Alternatives considered", "Acceptance criteria", "Risks"},
		"implemented": {"Decision", "Alternatives considered", "Consequences"},
		"rejected":    {"Proposal", "Alternatives considered"},
	}
	forbiddenSections = map[string][]string{
		"implemented": {"Proposal", "Plan", "Migration plan", "Acceptance criteria"},
	}
)

// isRecord reports whether the listed path p is a decision record: any file
// under docs/decisions/ except README.md, AGENTS.md and CLAUDE.md there, the
// AGENTS.md and CLAUDE.md of each lifecycle folder, and the manifest.
func isRecord(p string) bool {
	rest, ok := strings.CutPrefix(p, "docs/decisions/")
	if !ok {
		return false
	}
	switch rest {
	case "README.md", "AGENTS.md", "CLAUDE.md", "archived/manifest.json":
		return false
	}
	lifecycle, name, _ := strings.Cut(rest, "/")
	return !slices.Contains(lifecycles, lifecycle) || (name != "AGENTS.md" && name != "CLAUDE.md")
}

// checkDecisions applies the decision-* rules to every non-excluded listed
// record and verifies that manifest and legacy_decisions entries still name
// listed records.
func checkDecisions(c *corpus) ([]Finding, error) {
	var sealed map[string]string
	if data, ok := c.content[manifestPath]; ok {
		if err := json.Unmarshal(data, &sealed); err != nil {
			return nil, fmt.Errorf("%s: %w", manifestPath, err)
		}
	}
	var out []Finding
	for _, p := range c.activeFiles {
		if !isRecord(p) {
			continue
		}
		m := recordPath.FindStringSubmatch(p)
		if m == nil {
			out = append(out, Finding{p, 0, "decision-path",
				"a decision record must be at docs/decisions/{proposed,implemented,rejected,archived}/{feature,bug-fix,simplification,architecture,process,testing}/YYYY-MM-DD-kebab-slug.md"})
			continue
		}
		lifecycle := m[1]
		sum, isSealed := sealed[p]
		if lifecycle == "archived" && !isSealed {
			out = append(out, Finding{p, 0, "decision-archived",
				"has no entry in " + manifestPath + "; seal it with agents doccheck --seal " + p})
		}
		data, ok := c.content[p]
		if !ok {
			if _, isLink := c.targets[p]; isLink {
				if lifecycle == "archived" && isSealed {
					out = append(out, Finding{p, 0, "decision-archived",
						"differs from its sealed SHA-256 in " + manifestPath + "; archived records are frozen"})
				} else {
					out = append(out, Finding{p, 0, "decision-path",
						"a decision record must be a regular file, not a symlink"})
				}
			}
			continue
		}
		if c.legacyDecisions[p] {
			if lifecycle == "archived" && isSealed && sum != digest(data) {
				out = append(out, Finding{p, 0, "decision-archived",
					"differs from its sealed SHA-256 in " + manifestPath + "; archived records are frozen"})
			}
			continue
		}
		out = append(out, headerFindings(p, lifecycle, splitLines(data))...)
		switch {
		case lifecycle != "archived":
			out = append(out, sectionFindings(p, lifecycle, prose(data))...)
		case isSealed && sum != digest(data):
			out = append(out, Finding{p, 0, "decision-archived",
				"differs from its sealed SHA-256 in " + manifestPath + "; archived records are frozen"})
		}
	}
	for p := range sealed {
		if c.listed[p] {
			continue
		}
		if flagged(p) {
			out = append(out, Finding{manifestPath, 0, "decision-archived",
				"an entry names a path that isn't listed; its key is withheld because it matches a secret or proxy pattern"})
			continue
		}
		out = append(out, Finding{manifestPath, 0, "decision-archived",
			"the entry for " + p + " names a path that isn't listed"})
	}
	for _, p := range c.legacyOrder {
		if c.listed[p] && !c.isExcluded(p) && isRecord(p) {
			continue
		}
		if flagged(p) {
			out = append(out, Finding{c.configDisplayPath(), 0, "decision-legacy",
				"a legacy_decisions entry isn't a listed decision record; its key is withheld because it matches a secret or proxy pattern"})
			continue
		}
		if c.listed[p] && c.isExcluded(p) {
			out = append(out, Finding{c.configDisplayPath(), 0, "decision-legacy",
				"legacy_decisions entry " + p + " is excluded"})
			continue
		}
		out = append(out, Finding{c.configDisplayPath(), 0, "decision-legacy",
			"legacy_decisions entry " + p + " isn't a listed decision record"})
	}
	return out, nil
}

// headerFindings applies the decision-header rule for lifecycle: line 1 is
// "# Decision: <title>", line 2 is blank, and line 3 is the lifecycle's
// Status line. An archived record has "Status: implemented" and, on line 4,
// "Archived: YYYY-MM-DD".
func headerFindings(p, lifecycle string, lines []string) []Finding {
	line := func(n int) string {
		if n > len(lines) {
			return ""
		}
		return strings.TrimRight(lines[n-1], " \t\r")
	}
	var out []Finding
	fail := func(n int, form string) {
		out = append(out, Finding{p, n, "decision-header", fmt.Sprintf("line %d must be %s", n, form)})
	}
	if !titleLine.MatchString(line(1)) {
		fail(1, `"# Decision: <title>"`)
	}
	if line(2) != "" {
		fail(2, "blank")
	}
	switch lifecycle {
	case "proposed":
		if line(3) != "Status: proposed" {
			fail(3, `"Status: proposed"`)
		}
	case "implemented", "archived":
		if line(3) != "Status: implemented" {
			fail(3, `"Status: implemented"`)
		}
	case "rejected":
		if !rejectedLine.MatchString(line(3)) {
			fail(3, `"Status: rejected — <reason>"`)
		}
	}
	if lifecycle == "archived" && !archivedLine.MatchString(line(4)) {
		fail(4, `"Archived: YYYY-MM-DD"`)
	}
	return out
}

// sectionFindings applies the decision-sections rule to the prose lines of a
// record outside archived/.
func sectionFindings(p, lifecycle string, lines []string) []Finding {
	var out []Finding
	fail := func(n int, msg string) {
		out = append(out, Finding{p, n, "decision-sections", msg})
	}
	present := map[string]bool{}
	for i, line := range lines {
		level, title := heading(line)
		if level != 2 {
			continue
		}
		if len(present) == 0 && title != "Problem" {
			fail(i+1, "the first ## heading must be Problem")
		}
		present[title] = true
		if slices.Contains(forbiddenSections[lifecycle], title) {
			fail(i+1, fmt.Sprintf("## %s doesn't belong in %s/", title, lifecycle))
		}
	}
	if len(present) == 0 {
		fail(0, "has no ## Problem heading")
	}
	for _, want := range requiredSections[lifecycle] {
		if !present[want] {
			fail(0, fmt.Sprintf("%s/ requires a ## %s section", lifecycle, want))
		}
	}
	return out
}

// digest returns the lowercase hex SHA-256 of data.
func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
