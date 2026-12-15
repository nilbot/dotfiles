package doccheck

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/nilbot/dotfiles/agents/internal/repo"
)

const (
	readme      = "# Readme\n"
	manifest    = "docs/decisions/archived/manifest.json"
	archivedRec = "docs/decisions/archived/process/2026-01-01-x.md"
)

var (
	proposedHeadings    = []string{"Problem", "Proposal", "Alternatives considered", "Acceptance criteria", "Risks"}
	implementedHeadings = []string{"Problem", "Decision", "Alternatives considered", "Consequences"}
	rejectedHeadings    = []string{"Problem", "Proposal", "Alternatives considered"}
)

func record(status string, headings ...string) string {
	return "# Decision: Example\n\n" + status + "\n" + sections(headings...)
}

func sections(headings ...string) string {
	var b strings.Builder
	for _, h := range headings {
		b.WriteString("\n## " + h + "\n\nText.\n")
	}
	return b.String()
}

func archived(headings ...string) string {
	return record("Status: implemented\nArchived: 2026-02-01", headings...)
}

func tree(t *testing.T, files, links map[string]string) (root string, list []string) {
	t.Helper()
	root = t.TempDir()
	for p, content := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		list = append(list, p)
	}
	for p, target := range links {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, full); err != nil {
			t.Fatal(err)
		}
		list = append(list, p)
	}
	slices.Sort(list)
	return root, list
}

func without(list []string, p string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(q string) bool { return q == p })
}

func rules(findings []Finding) []string {
	out := []string{}
	for _, f := range findings {
		out = append(out, f.Rule)
	}
	slices.Sort(out)
	return out
}

func expect(t *testing.T, root string, list []string, cfg Config, want ...string) []Finding {
	t.Helper()
	got, err := Run(root, list, cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for i := 1; i < len(got); i++ {
		a, b := got[i-1], got[i]
		if a.Path > b.Path || a.Path == b.Path && a.Line > b.Line {
			t.Errorf("findings not sorted by path, then line: %v before %v", a, b)
		}
	}
	want = append([]string{}, want...)
	slices.Sort(want)
	if !slices.Equal(rules(got), want) {
		var lines []string
		for _, f := range got {
			lines = append(lines, f.String())
		}
		t.Errorf("rules %v, want %v; findings:\n%s", rules(got), want, strings.Join(lines, "\n"))
	}
	return got
}

func expectError(t *testing.T, root string, list []string, cfg Config) {
	t.Helper()
	if findings, err := Run(root, list, cfg); err == nil {
		t.Fatalf("Run returned no error; findings %v", findings)
	}
}

func readFile(t *testing.T, root, p string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, p))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func appendLine(t *testing.T, root, p string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(root, p), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("An appended line.\n"); err != nil {
		t.Fatal(err)
	}
}

func mustSeal(t *testing.T, root, p string) {
	t.Helper()
	if err := Seal(root, p); err != nil {
		t.Fatalf("Seal(%s): %v", p, err)
	}
}

func standardTree() (files, links map[string]string, cfg Config) {
	files = map[string]string{
		"README.md":                "# Repo\n",
		"DESIGN.md":                "# Design\n",
		"GLOSSARY.md":              "# Glossary\n",
		"docs/README.md":           "# Docs\n",
		"docs/decisions/README.md": "# Decision records\n",
		manifest:                   "{}\n",
		"docs/decisions/proposed/feature/2026-10-28-sample.md": record("Status: proposed", proposedHeadings...),
		".agents/skills/sample/SKILL.md":                       "# Sample\n",
	}
	links = map[string]string{}
	budgets := map[string]int{}
	for _, dir := range []string{
		"", "docs/", "docs/decisions/",
		"docs/decisions/proposed/", "docs/decisions/implemented/",
		"docs/decisions/rejected/", "docs/decisions/archived/",
		"docs/traces/", "scripts/",
	} {
		files[dir+"AGENTS.md"] = "# Agents\n\nStanding orders for this folder.\n"
		links[dir+"CLAUDE.md"] = "AGENTS.md"
		budgets[dir+"AGENTS.md"] = 100
	}
	return files, links, Config{Budgets: budgets}
}

func budgetsFor(list []string) Config {
	budgets := map[string]int{}
	for _, p := range list {
		if filepath.Base(p) == "AGENTS.md" {
			budgets[p] = 100
		}
	}
	return Config{Budgets: budgets}
}

func TestDecisionRecords(t *testing.T) {
	const (
		proposed    = "docs/decisions/proposed/feature/2026-01-01-x.md"
		implemented = "docs/decisions/implemented/architecture/2026-01-01-x.md"
		rejected    = "docs/decisions/rejected/process/2026-01-01-x.md"
	)
	validProposed := record("Status: proposed", proposedHeadings...)
	sfiles, slinks, scfg := standardTree()

	cases := []struct {
		name  string
		files map[string]string
		links map[string]string
		cfg   Config
		want  []string
	}{
		{name: "standard tree", files: sfiles, links: slinks, cfg: scfg},
		{name: "standard tree zero config", files: sfiles, links: slinks},
		{name: "valid proposed record", files: map[string]string{proposed: validProposed}},
		{name: "valid implemented record", files: map[string]string{
			implemented: record("Status: implemented", implementedHeadings...),
		}},
		{name: "valid rejected record", files: map[string]string{
			rejected: record("Status: rejected — superseded by a simpler design", rejectedHeadings...),
		}},
		{name: "implemented record containing ## Proposal", files: map[string]string{
			implemented: record("Status: implemented", append(slices.Clone(implementedHeadings), "Proposal")...),
		}, want: []string{"decision-sections"}},
		{name: "unknown class folder", files: map[string]string{
			"docs/decisions/proposed/misc/2026-01-01-x.md": validProposed,
		}, want: []string{"decision-path"}},
		{name: "file name without a date", files: map[string]string{
			"docs/decisions/proposed/feature/x.md": validProposed,
		}, want: []string{"decision-path"}},
		{name: "stray file in docs/decisions", files: map[string]string{
			"docs/decisions/notes.md": validProposed,
		}, want: []string{"decision-path"}},
		{name: "record that isn't Markdown", files: map[string]string{
			"docs/decisions/proposed/feature/2026-01-01-x.txt": validProposed,
		}, want: []string{"decision-path"}},
		{name: "implemented record with Status: proposed", files: map[string]string{
			implemented: record("Status: proposed", implementedHeadings...),
		}, want: []string{"decision-header"}},
		{name: "Status: rejected with no reason", files: map[string]string{
			rejected: record("Status: rejected", rejectedHeadings...),
		}, want: []string{"decision-header"}},
		{name: "line 1 isn't a Decision title", files: map[string]string{
			proposed: "# Example\n\nStatus: proposed\n" + sections(proposedHeadings...),
		}, want: []string{"decision-header"}},
		{name: "line 2 isn't blank", files: map[string]string{
			proposed: "# Decision: Example\nNot blank.\nStatus: proposed\n" + sections(proposedHeadings...),
		}, want: []string{"decision-header"}},
		{name: "first section ## Context", files: map[string]string{
			proposed: record("Status: proposed", append([]string{"Context"}, proposedHeadings...)...),
		}, want: []string{"decision-sections"}},
		{name: "## Context inside a fenced block", files: map[string]string{
			proposed: "# Decision: Example\n\nStatus: proposed\n\n```text\n## Context\n```\n" + sections(proposedHeadings...),
		}},
		{name: "Alternatives considered missing", files: map[string]string{
			proposed: record("Status: proposed", "Problem", "Proposal", "Acceptance criteria", "Risks"),
		}, want: []string{"decision-sections"}},
		{name: "legacy implemented record exempted", files: map[string]string{
			implemented: "# Legacy Spec\n\n**Status:** in force\n",
		}, cfg: Config{LegacyDecisions: []string{implemented}}},
		{name: "stale legacy_decisions entry flagged", files: map[string]string{
			implemented: record("Status: implemented", implementedHeadings...),
		}, cfg: Config{LegacyDecisions: []string{"docs/decisions/implemented/process/2026-01-01-missing.md"}}, want: []string{"decision-legacy"}},
		{name: "symlinked decision record flagged", links: map[string]string{
			implemented: "2026-01-01-target.md",
		}, want: []string{"decision-path"}},
		{name: "proposed missing ## Problem emits one decision-sections finding", files: map[string]string{
			proposed: record("Status: proposed", "Proposal", "Alternatives considered", "Acceptance criteria", "Risks"),
		}, want: []string{"decision-sections"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"README.md": readme}
			maps.Copy(files, tc.files)
			root, list := tree(t, files, tc.links)
			expect(t, root, list, tc.cfg, tc.want...)
		})
	}
}

func TestArchivedFrozen(t *testing.T) {
	setup := func(t *testing.T, content string) (string, []string) {
		return tree(t, map[string]string{"README.md": readme, manifest: "{}\n", archivedRec: content}, nil)
	}

	t.Run("Seal, then Run", func(t *testing.T) {
		root, list := setup(t, archived(implementedHeadings...))
		mustSeal(t, root, archivedRec)
		expect(t, root, list, Config{})
	})
	t.Run("Seal, then append a line to the record", func(t *testing.T) {
		root, list := setup(t, archived(implementedHeadings...))
		mustSeal(t, root, archivedRec)
		appendLine(t, root, archivedRec)
		expect(t, root, list, Config{}, "decision-archived")
	})
	t.Run("record with no manifest entry", func(t *testing.T) {
		root, list := setup(t, archived(implementedHeadings...))
		expect(t, root, list, Config{}, "decision-archived")
	})
	t.Run("Seal, append a line, Seal again", func(t *testing.T) {
		root, _ := setup(t, archived(implementedHeadings...))
		mustSeal(t, root, archivedRec)
		appendLine(t, root, archivedRec)
		before := readFile(t, root, manifest)
		err := Seal(root, archivedRec)
		if err == nil || !strings.Contains(err.Error(), "already sealed") {
			t.Fatalf("second Seal returned %v, want an error containing %q", err, "already sealed")
		}
		if after := readFile(t, root, manifest); after != before {
			t.Errorf("manifest changed by refused Seal:\nbefore %s\nafter  %s", before, after)
		}
	})
	t.Run("Seal, then delete the record and remove from list", func(t *testing.T) {
		root, list := setup(t, archived(implementedHeadings...))
		mustSeal(t, root, archivedRec)
		if err := os.Remove(filepath.Join(root, archivedRec)); err != nil {
			t.Fatal(err)
		}
		expect(t, root, without(list, archivedRec), Config{}, "decision-archived")
	})
	t.Run("Seal, then manifest isn't listed", func(t *testing.T) {
		root, list := setup(t, archived(implementedHeadings...))
		mustSeal(t, root, archivedRec)
		expect(t, root, without(list, manifest), Config{}, "decision-archived")
	})
	t.Run("sealed record with no ## Consequences heading", func(t *testing.T) {
		root, list := setup(t, archived("Problem", "Decision", "Alternatives considered"))
		mustSeal(t, root, archivedRec)
		expect(t, root, list, Config{})
	})
	t.Run("record without Archived: line, unsealed", func(t *testing.T) {
		root, list := setup(t, record("Status: implemented", implementedHeadings...))
		expect(t, root, list, Config{}, "decision-archived", "decision-header")
		before := readFile(t, root, manifest)
		if err := Seal(root, archivedRec); err == nil {
			t.Fatal("Seal accepted a record without its Archived: line")
		}
		if after := readFile(t, root, manifest); after != before {
			t.Errorf("manifest changed by refused Seal:\nbefore %s\nafter  %s", before, after)
		}
	})
	t.Run("Seal refuses record outside archived/", func(t *testing.T) {
		const implemented = "docs/decisions/implemented/process/2026-01-01-x.md"
		root, _ := tree(t, map[string]string{
			"README.md": readme, manifest: "{}\n",
			implemented: archived(implementedHeadings...),
		}, nil)
		err := Seal(root, implemented)
		if err == nil || !strings.Contains(err.Error(), "not an archived record") {
			t.Fatalf("Seal returned %v, want an error containing %q", err, "not an archived record")
		}
		if got := readFile(t, root, manifest); got != "{}\n" {
			t.Errorf("manifest changed by refused Seal: %s", got)
		}
	})
	t.Run("secret-shaped manifest key not listed", func(t *testing.T) {
		const gone = "docs/decisions/archived/process/2026-01-01-gone.md"
		key := "docs/decisions/archived/process/" + awsKey + ".md"
		root, list := tree(t, map[string]string{
			"README.md": readme,
			manifest:    `{"` + gone + `": "0", "` + key + `": "0"}` + "\n",
		}, nil)
		got := expect(t, root, list, Config{}, "decision-archived", "decision-archived", "secret")
		noLeak(t, got, awsKey)
		if !slices.ContainsFunc(got, func(f Finding) bool { return strings.Contains(f.Message, gone) }) {
			t.Error("finding for unflagged manifest key doesn't name the key")
		}
	})
	t.Run("Seal creates missing manifest", func(t *testing.T) {
		content := archived(implementedHeadings...)
		root, list := tree(t, map[string]string{"README.md": readme, archivedRec: content}, nil)
		mustSeal(t, root, archivedRec)
		var entries map[string]string
		if err := json.Unmarshal([]byte(readFile(t, root, manifest)), &entries); err != nil {
			t.Fatalf("manifest: %v", err)
		}
		sum := sha256.Sum256([]byte(content))
		if want := map[string]string{archivedRec: hex.EncodeToString(sum[:])}; !maps.Equal(entries, want) {
			t.Errorf("manifest %v, want %v", entries, want)
		}
		list = append(list, manifest)
		slices.Sort(list)
		expect(t, root, list, Config{})
	})
}

func TestCorpusErrors(t *testing.T) {
	const proposed = "docs/decisions/proposed/feature/2026-01-01-x.md"
	validProposed := record("Status: proposed", proposedHeadings...)

	t.Run("unreadable record", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can read a file with mode 0o000")
		}
		root, list := tree(t, map[string]string{"README.md": readme, proposed: validProposed}, nil)
		if err := os.Chmod(filepath.Join(root, proposed), 0o000); err != nil {
			t.Fatal(err)
		}
		expectError(t, root, list, Config{})
	})
	t.Run("files empty", func(t *testing.T) {
		expectError(t, t.TempDir(), nil, Config{})
	})
	t.Run("files holding only go.mod", func(t *testing.T) {
		root, list := tree(t, map[string]string{"go.mod": "module example\n"}, nil)
		expectError(t, root, list, Config{})
	})
	t.Run("listed path missing from disk", func(t *testing.T) {
		root, list := tree(t, map[string]string{"README.md": readme}, nil)
		expectError(t, root, append(list, "docs/gone.md"), Config{})
	})
	t.Run("listed manifest that doesn't parse", func(t *testing.T) {
		root, list := tree(t, map[string]string{"README.md": readme, manifest: "{not json\n"}, nil)
		expectError(t, root, list, Config{})
	})
}

func TestLinks(t *testing.T) {
	cases := []struct {
		name     string
		files    map[string]string
		cfg      Config
		unlisted string
		seal     string
		want     []string
		leak     string
	}{
		{name: "link to missing file", files: map[string]string{
			"docs/a.md": "See [missing](missing.md).\n",
		}, want: []string{"link"}},
		{name: "anchor in listed file", files: map[string]string{
			"docs/a.md": "See [file](file.md#anchor).\n", "docs/file.md": "# File\n",
		}},
		{name: "link inside fenced block", files: map[string]string{
			"docs/a.md": "```markdown\n[missing](missing.md)\n```\n",
		}},
		{name: "link inside inline code span", files: map[string]string{
			"docs/a.md": "Write `[missing](missing.md)` as code.\n",
		}},
		{name: "directory holding listed file", files: map[string]string{
			"README.md": "See [plans](docs/traces/plans/).\n", "docs/traces/plans/p.md": "# Plan\n",
		}},
		{name: "file on disk that isn't listed", files: map[string]string{
			"docs/a.md": "See [ignored](ignored.md).\n", "docs/ignored.md": "# Ignored\n",
		}, unlisted: "docs/ignored.md", want: []string{"link"}},
		{name: "link to excluded path still resolves", files: map[string]string{
			"README.md":          "See [asset](assets/doc.md).\n",
			"assets/doc.md":      "# Asset with [broken](nope.md)\n",
			"assets/sub/note.md": "id " + awsKey + "\n",
		}, cfg: Config{Exclude: []string{"assets/"}}},
		{name: "percent-encoded target with query", files: map[string]string{
			"docs/a.md": "See [a b](a%20b.md?plain=1).\n", "docs/a b.md": "# A b\n",
		}},
		{name: "image whose target is missing", files: map[string]string{
			"docs/a.md": "![diagram](missing.png)\n",
		}, want: []string{"link"}},
		{name: "empty link target", files: map[string]string{
			"docs/a.md": "See [empty]().\n",
		}, want: []string{"link"}},
		{name: "query-only link target", files: map[string]string{
			"docs/a.md": "See [query](?x=1).\n",
		}, want: []string{"link"}},
		{name: "scheme, root-absolute and anchor targets", files: map[string]string{
			"docs/a.md": "[t](tel:+4930123) [w](https://example.invalid/x) [m](mailto:a@example.invalid) [r](/docs/a.md) [h](#anchor)\n",
		}},
		{name: "record under archived/ linking to missing file", files: map[string]string{
			manifest: "{}\n", archivedRec: archived(implementedHeadings...) + "\nSee [missing](missing.md).\n",
		}, seal: archivedRec},
		{name: "page under docs/human-wishes/ linking to missing file", files: map[string]string{
			"docs/human-wishes/wish.md": "See [missing](missing.md).\n",
		}},
		{name: "secret-shaped target", files: map[string]string{
			"docs/a.md": "See [k](keys/" + awsKey + ".txt).\n",
		}, want: []string{"link", "secret"}, leak: awsKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"README.md": readme}
			maps.Copy(files, tc.files)
			root, list := tree(t, files, nil)
			if tc.seal != "" {
				mustSeal(t, root, tc.seal)
			}
			if tc.unlisted != "" {
				list = without(list, tc.unlisted)
			}
			got := expect(t, root, list, tc.cfg, tc.want...)
			if tc.leak != "" {
				noLeak(t, got, tc.leak)
			}
		})
	}
	t.Run("finding names link ordinal on its line", func(t *testing.T) {
		root, list := tree(t, map[string]string{
			"README.md": readme, "a.md": "See [ok](README.md) and [missing](missing.md).\n",
		}, nil)
		got := expect(t, root, list, Config{}, "link")
		if len(got) == 1 && !strings.Contains(got[0].Message, "link 2 ") {
			t.Errorf("message %q doesn't name link 2", got[0].Message)
		}
	})
}

func TestBudgets(t *testing.T) {
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) + "\n" }
	cases := []struct {
		name  string
		files map[string]string
		links map[string]string
		cfg   Config
		want  []string
	}{
		{name: "11 words against budget of 10",
			files: map[string]string{"AGENTS.md": words(11)},
			links: map[string]string{"CLAUDE.md": "AGENTS.md"},
			cfg:   Config{Budgets: map[string]int{"AGENTS.md": 10}},
			want:  []string{"budget"}},
		{name: "10 words plus fenced block of 5 more",
			files: map[string]string{"AGENTS.md": words(10) + "```text\n" + words(5) + "```\n"},
			links: map[string]string{"CLAUDE.md": "AGENTS.md"},
			cfg:   Config{Budgets: map[string]int{"AGENTS.md": 10}}},
		{name: "AGENTS.md with no explicit budget entry",
			files: map[string]string{"AGENTS.md": words(1)},
			links: map[string]string{"CLAUDE.md": "AGENTS.md"},
			cfg:   Config{Budgets: map[string]int{}},
			want:  []string{"budget-missing"}},
		{name: "budgets key that isn't listed",
			files: map[string]string{"AGENTS.md": words(1)},
			links: map[string]string{"CLAUDE.md": "AGENTS.md"},
			cfg:   Config{Budgets: map[string]int{"AGENTS.md": 10, "old/AGENTS.md": 10}},
			want:  []string{"budget-missing"}},
		{name: "zero-config default enforces 600 on subtree AGENTS.md",
			files: map[string]string{"sub/AGENTS.md": words(601)},
			links: map[string]string{"sub/CLAUDE.md": "AGENTS.md"},
			want:  []string{"budget"}},
		{name: "zero-config default allows 1500 root and 1400 docs",
			files: map[string]string{"AGENTS.md": words(1500), "docs/AGENTS.md": words(1400)},
			links: map[string]string{"CLAUDE.md": "AGENTS.md", "docs/CLAUDE.md": "AGENTS.md"}},
		{name: "symlinked AGENTS.md flagged",
			links: map[string]string{"AGENTS.md": "README.md", "CLAUDE.md": "AGENTS.md"},
			want:  []string{"budget"}},
		{name: "excluded AGENTS.md in budgets flagged",
			files: map[string]string{"assets/AGENTS.md": words(1)},
			cfg:   Config{Exclude: []string{"assets/"}, Budgets: map[string]int{"assets/AGENTS.md": 100}},
			want:  []string{"budget-missing"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"README.md": readme}
			maps.Copy(files, tc.files)
			root, list := tree(t, files, tc.links)
			expect(t, root, list, tc.cfg, tc.want...)
		})
	}
	t.Run("secret-shaped budgets key that isn't listed", func(t *testing.T) {
		key := "keys/" + awsKey + "/AGENTS.md"
		root, list := tree(t, map[string]string{
			"README.md": readme, "AGENTS.md": words(1),
			DefaultConfigPath: `{"budgets":{"AGENTS.md": 10, "old/AGENTS.md": 10, "` + key + `": 10}}` + "\n",
		}, map[string]string{"CLAUDE.md": "AGENTS.md"})
		got := expect(t, root, list, Config{
			Budgets: map[string]int{"AGENTS.md": 10, "old/AGENTS.md": 10, key: 10},
		}, "budget-missing", "budget-missing", "secret")
		noLeak(t, got, awsKey)
		if !slices.ContainsFunc(got, func(f Finding) bool { return f.Path == "old/AGENTS.md" }) {
			t.Error("finding for unflagged budgets key isn't reported at the key's path")
		}
	})
}

func TestClaudeSymlinks(t *testing.T) {
	const skill = ".agents/skills/x/SKILL.md"
	cases := []struct {
		name         string
		files, links map[string]string
		cfg          Config
		want         []string
	}{
		{name: "AGENTS.md with no CLAUDE.md",
			files: map[string]string{"AGENTS.md": "# Agents\n"}, want: []string{"claude-symlink"}},
		{name: "excluded symlink exempt from CLAUDE.md check",
			files: map[string]string{"global/AGENTS.md": "# Global\n"},
			cfg:   Config{ExcludeSymlinks: []string{"global/AGENTS.md"}}},
		{name: "CLAUDE.md is regular file beside AGENTS.md",
			files: map[string]string{"AGENTS.md": "# Agents\n", "CLAUDE.md": "# Agents\n"}, want: []string{"claude-symlink"}},
		{name: "CLAUDE.md links README.md",
			files: map[string]string{"AGENTS.md": "# Agents\n"},
			links: map[string]string{"CLAUDE.md": "README.md"}, want: []string{"claude-symlink"}},
		{name: "CLAUDE.md links AGENTS.md",
			files: map[string]string{"AGENTS.md": "# Agents\n"},
			links: map[string]string{"CLAUDE.md": "AGENTS.md"}},
		{name: "regular web/CLAUDE.md and no web/AGENTS.md",
			files: map[string]string{"web/CLAUDE.md": "# Agents\n"}, want: []string{"claude-symlink"}},
		{name: "web/CLAUDE.md links AGENTS.md and no web/AGENTS.md",
			links: map[string]string{"web/CLAUDE.md": "AGENTS.md"}, want: []string{"claude-symlink"}},
		{name: "skills listed and no .claude/skills ignored by default",
			files: map[string]string{skill: "# Skill\n"}},
		{name: "skills listed and no .claude/skills when required",
			files: map[string]string{skill: "# Skill\n"},
			cfg:   Config{RequireClaudeSkillsSymlink: true},
			want:  []string{"claude-symlink"}},
		{name: "skills listed and .claude/skills real dir when required",
			files: map[string]string{skill: "# Skill\n", ".claude/skills/x/SKILL.md": "# Skill\n"},
			cfg:   Config{RequireClaudeSkillsSymlink: true},
			want:  []string{"claude-symlink"}},
		{name: "skills listed and .claude/skills links ../skills when required",
			files: map[string]string{skill: "# Skill\n"},
			links: map[string]string{".claude/skills": "../skills"},
			cfg:   Config{RequireClaudeSkillsSymlink: true},
			want:  []string{"claude-symlink"}},
		{name: "skills listed and .claude/skills links ../.agents/skills when required",
			files: map[string]string{skill: "# Skill\n"},
			links: map[string]string{".claude/skills": "../.agents/skills"},
			cfg:   Config{RequireClaudeSkillsSymlink: true}},
		{name: "skills listed and .claude/skills excluded via Exclude when required",
			files: map[string]string{skill: "# Skill\n"},
			links: map[string]string{".claude/skills": "../.agents/skills"},
			cfg:   Config{Exclude: []string{".claude/skills"}, RequireClaudeSkillsSymlink: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"README.md": readme}
			maps.Copy(files, tc.files)
			root, list := tree(t, files, tc.links)
			cfg := budgetsFor(list)
			cfg.ExcludeSymlinks = tc.cfg.ExcludeSymlinks
			cfg.RequireClaudeSkillsSymlink = tc.cfg.RequireClaudeSkillsSymlink
			expect(t, root, list, cfg, tc.want...)
		})
	}
}

func TestPairs(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		cfg   Config
		want  []string
	}{
		{name: "English-only docs/user skipped when BilingualUserDocs is false", files: map[string]string{
			"docs/user/a.md": "# A\n",
		}},
		{name: "a.md without a.zh.md when BilingualUserDocs is true", files: map[string]string{
			"docs/user/a.md": "# A\n",
		}, cfg: Config{BilingualUserDocs: true}, want: []string{"pair"}},
		{name: "a.zh.md without a.md triggers auto-detection", files: map[string]string{
			"docs/user/a.zh.md": "# A\n",
		}, want: []string{"pair"}},
		{name: "a.md without twin alongside another zh page", files: map[string]string{
			"docs/user/intro.md":    "# Intro\n",
			"docs/user/intro.zh.md": "# Intro\n",
			"docs/user/extra.md":    "# Extra\n",
		}, want: []string{"pair"}},
		{name: "heading levels [1,2,2] against [1,2]", files: map[string]string{
			"docs/user/a.md":    "# A\n\n## B\n\n## C\n",
			"docs/user/a.zh.md": "# A\n\n## B\n",
		}, want: []string{"pair"}},
		{name: "equal levels and ## line in fenced block in a.md only", files: map[string]string{
			"docs/user/a.md":    "# A\n\n```markdown\n## Not a heading\n```\n\n## B\n",
			"docs/user/a.zh.md": "# A\n\n## B\n",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"README.md": readme}
			maps.Copy(files, tc.files)
			root, list := tree(t, files, nil)
			expect(t, root, list, tc.cfg, tc.want...)
		})
	}
}

const mirror = "https://mirror.example.invalid/go"

var (
	userinfo   = "alice:" + "s3cr3t-value"
	ghToken    = "ghp_" + strings.Repeat("B", 36)
	awsKey     = "AKIA" + strings.Repeat("Z", 16)
	pemHeader  = "-----BEGIN " + "RSA PRIVATE KEY-----"
	jfrogToken = "cmVmdGtu" + "OjAx" + strings.Repeat("M", 20)
)

func noLeak(t *testing.T, findings []Finding, leak string) {
	t.Helper()
	for _, f := range findings {
		if strings.Contains(f.String(), leak) {
			t.Errorf("finding %q repeats the fixture's secret or proxy value", f.String())
		}
	}
}

func TestSecrets(t *testing.T) {
	npmToken := "npm-" + "t0ken-value"
	cases := []struct {
		name, path, content string
		want                []string
		leak                string
	}{
		{name: "credentialed URL",
			content: "clone https://" + userinfo + "@git.example.invalid/x\n", want: []string{"secret"}, leak: userinfo},
		{name: "sk- API key",
			content: "key " + "sk-" + strings.Repeat("A", 32) + "\n", want: []string{"secret"}, leak: strings.Repeat("A", 32)},
		{name: "GitHub token",
			content: "token " + ghToken + "\n", want: []string{"secret"}, leak: ghToken},
		{name: "GitHub fine-grained token",
			content: "token " + "github_pat_" + strings.Repeat("C", 22) + "\n", want: []string{"secret"}, leak: strings.Repeat("C", 22)},
		{name: "npm auth-token line",
			content: "//registry.example.invalid/:_auth" + "Token=" + npmToken + "\n", want: []string{"secret"}, leak: npmToken},
		{name: "JWT",
			content: "eyJ" + strings.Repeat("a", 8) + ".eyJ" + strings.Repeat("b", 8) + "." + strings.Repeat("c", 8) + "\n",
			want:    []string{"secret"}, leak: strings.Repeat("b", 8)},
		{name: "age identity",
			content: "AGE-SECRET-KEY-1" + strings.Repeat("Q", 58) + "\n", want: []string{"secret"}, leak: strings.Repeat("Q", 58)},
		{name: "AWS access key",
			content: "id " + awsKey + "\n", want: []string{"secret"}, leak: awsKey},
		{name: "PEM private key",
			content: pemHeader + "\n", want: []string{"secret"}, leak: pemHeader},
		{name: "JSON-escaped credentialed URL",
			content: `{"url": "https:` + `\/\/` + userinfo + `@git.example.invalid"}` + "\n", want: []string{"secret"}, leak: userinfo},
		{name: "secret under docs/human-wishes/", path: "docs/human-wishes/wish.md",
			content: "token " + ghToken + "\n", want: []string{"secret"}, leak: ghToken},
		{name: "GOPROXY set to mirror",
			content: "GOPROXY" + "=" + mirror + "\n", want: []string{"proxy"}, leak: "mirror.example.invalid"},
		{name: "lowercase https_proxy",
			content: "https_proxy" + "=http://10.0.0.1:3128\n", want: []string{"proxy"}, leak: "10.0.0.1"},
		{name: "GOPROXY as JSON key",
			content: "\"GOPROXY\": \"" + mirror + "\"\n", want: []string{"proxy"}, leak: "mirror.example.invalid"},
		{name: "GOPROXY with Make ?=",
			content: "GOPROXY ?" + "= " + mirror + "\n", want: []string{"proxy"}, leak: "mirror.example.invalid"},
		{name: "private value after public GOPROXY",
			content: "GOPROXY=https://proxy.golang.org,direct GOPRIVATE" + "=corp.example.invalid\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "GOSUMDB set to off",
			content: "GOSUMDB" + "=off\n", want: []string{"proxy"}},
		{name: "public proxy line",
			content: "GOPROXY" + "=https://proxy.golang.org,direct " + "GOSUMDB" + "=sum.golang.org\n"},
		{name: "public value in parens before period",
			content: "(GOPROXY" + "=https://proxy.golang.org,direct).\n"},
		{name: "ssh URL with user",
			content: "ssh://git@github.com/org/repo.git\n"},
		{name: "mailto URL",
			content: "mailto:someone@example.invalid\n"},
		{name: "secret and proxy lines marked doccheck:allow-secret",
			content: "id " + awsKey + " doccheck:allow-secret\n" + "GOPROXY" + "=" + mirror + " doccheck:allow-secret\n"},
		{name: "NO_PROXY set to private hosts",
			content: "NO_" + "PROXY=.corp.example.invalid,10.0.0.0/8\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "PIP_TRUSTED_HOST",
			content: "PIP_TRUSTED" + "_HOST=pypi.corp.example.invalid\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "uv index username",
			content: "UV_INDEX_CORP" + "_USERNAME=alice\n", want: []string{"proxy"}, leak: "alice"},
		{name: "uv index password",
			content: "UV_INDEX_CORP" + "_PASSWORD=" + jfrogToken + "\n", want: []string{"proxy", "secret"}, leak: jfrogToken},
		{name: "pip index-url",
			content: "index" + "-url = https://pypi.corp.example.invalid/simple\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "pip extra-index-url flag",
			content: "pip install --extra-index" + "-url https://pypi.corp.example.invalid/simple x\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "pip trusted-host",
			content: "trusted" + "-host = pypi.corp.example.invalid\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "npm registry",
			content: "regis" + "try=https://npm.corp.example.invalid/\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "git http.proxy",
			content: "git config --global http" + ".proxy http://proxy.corp.example.invalid:8080\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "git https.proxy",
			content: "https" + ".proxy=http://proxy.corp.example.invalid:8080\n", want: []string{"proxy"}, leak: "corp.example.invalid"},
		{name: "registry in prose without URL",
			content: "the registry is set in the npm config\n"},
		{name: "JFrog reference token",
			content: "key " + jfrogToken + "\n", want: []string{"secret"}, leak: jfrogToken},
		{name: "Artifactory API key",
			content: "key " + "AKCp" + strings.Repeat("D", 60) + "\n", want: []string{"secret"}, leak: strings.Repeat("D", 60)},
		{name: "Authorization Bearer header",
			content: "curl -H 'Authori" + "zation: Bearer " + strings.Repeat("E", 16) + "'\n", want: []string{"secret"}, leak: strings.Repeat("E", 16)},
		{name: "Authorization Basic header",
			content: "authori" + "zation: basic " + strings.Repeat("F", 16) + "=\n", want: []string{"secret"}, leak: strings.Repeat("F", 16)},
		{name: "Authorization header with placeholder",
			content: "Authori" + "zation: Bearer <Env.OwnerToken>\n"},
		{name: "PASSWORD variable",
			content: "DB_PASS" + "WORD=" + strings.Repeat("G", 8) + "\n", want: []string{"secret"}, leak: strings.Repeat("G", 8)},
		{name: "TOKEN variable",
			content: "export CI_TO" + "KEN = " + strings.Repeat("H", 8) + "\n", want: []string{"secret"}, leak: strings.Repeat("H", 8)},
		{name: "SECRET variable",
			content: "APP_SEC" + "RET=" + strings.Repeat("I", 8) + "\n", want: []string{"secret"}, leak: strings.Repeat("I", 8)},
		{name: "API_KEY variable",
			content: "MAPS_API" + "_KEY=" + strings.Repeat("J", 8) + "\n", want: []string{"secret"}, leak: strings.Repeat("J", 8)},
		{name: "TOKEN variable set from command",
			content: "CI_TO" + "KEN=$(cat token-file)\n"},
		{name: "secret in fenced code", path: "notes.md",
			content: "# Notes\n\n```sh\n" + "id " + awsKey + "\n```\n", want: []string{"secret"}, leak: awsKey},
		{name: "binary file containing pattern", path: "blob.bin",
			content: "\x00" + awsKey + "\n"},
		{name: ".netrc", path: ".netrc", content: "harmless\n", want: []string{"secret-file"}},
		{name: ".npmrc", path: ".npmrc", content: "harmless\n", want: []string{"secret-file"}},
		{name: "go.env", path: "go.env", content: "harmless\n", want: []string{"secret-file"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.path
			if p == "" {
				p = "notes.txt"
			}
			root, list := tree(t, map[string]string{"README.md": readme, p: tc.content}, nil)
			got := expect(t, root, list, Config{}, tc.want...)
			if tc.leak != "" {
				noLeak(t, got, tc.leak)
			}
		})
	}
}

func TestScanText(t *testing.T) {
	t.Run("secret on line 2 and proxy on line 3", func(t *testing.T) {
		stream := "harmless\n" + "https://" + userinfo + "@git.example.invalid/x\n" + "GOPROXY" + "=" + mirror + "\n"
		got, err := ScanText("<stdin>", strings.NewReader(stream))
		if err != nil {
			t.Fatal(err)
		}
		type at struct {
			path string
			line int
			rule string
		}
		var places []at
		for _, f := range got {
			places = append(places, at{f.Path, f.Line, f.Rule})
		}
		if want := []at{{"<stdin>", 2, "secret"}, {"<stdin>", 3, "proxy"}}; !slices.Equal(places, want) {
			t.Errorf("findings at %v, want %v", places, want)
		}
		noLeak(t, got, userinfo)
		noLeak(t, got, "mirror.example.invalid")
	})
	t.Run("NUL byte before secret line", func(t *testing.T) {
		got, err := ScanText("<stdin>", strings.NewReader("\x00\n"+"id "+awsKey+"\n"))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"secret"}; !slices.Equal(rules(got), want) {
			t.Errorf("rules %v, want %v", rules(got), want)
		}
		noLeak(t, got, awsKey)
	})
	t.Run("empty stream", func(t *testing.T) {
		if _, err := ScanText("<stdin>", strings.NewReader("")); err == nil {
			t.Fatal("ScanText accepted an empty stream")
		}
	})
	t.Run("unreadable stream", func(t *testing.T) {
		if _, err := ScanText("<stdin>", iotest.ErrReader(errors.New("read failed"))); err == nil {
			t.Fatal("ScanText accepted an unreadable stream")
		}
	})
}

func TestFindingsSorted(t *testing.T) {
	root, list := tree(t, map[string]string{
		"docs/decisions/notes.md": "# Notes\n",
		"z.md":                    "id " + awsKey + "\n\nSee [missing](missing.md).\n",
	}, nil)
	got, err := Run(root, list, Config{})
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, f := range got {
		order = append(order, fmt.Sprintf("%s:%d:%s", f.Path, f.Line, f.Rule))
	}
	want := []string{"docs/decisions/notes.md:0:decision-path", "z.md:1:secret", "z.md:3:link"}
	if !slices.Equal(order, want) {
		t.Errorf("findings in order %v, want %v", order, want)
	}
}

func TestLoadConfigAndListFiles(t *testing.T) {
	t.Run("missing default config returns zero Config", func(t *testing.T) {
		cfg, err := LoadConfig(t.TempDir(), "")
		if err != nil {
			t.Fatalf("LoadConfig: %v", err)
		}
		if cfg.Budgets != nil || len(cfg.Exclude) != 0 {
			t.Fatalf("unexpected non-zero config: %+v", cfg)
		}
	})
	t.Run("missing explicit config fails", func(t *testing.T) {
		if _, err := LoadConfig(t.TempDir(), "missing.json"); err == nil {
			t.Fatal("expected error for missing explicit config")
		}
	})
	t.Run("unknown field fails", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, ".agents", "doccheck.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(`{"bogus": true}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadConfig(root, ""); err == nil {
			t.Fatal("expected error for unknown JSON field")
		}
	})
	t.Run("ListFiles outside repo fails", func(t *testing.T) {
		if files, err := ListFiles(t.TempDir()); err == nil {
			t.Fatalf("ListFiles outside a git repo returned %v, want error", files)
		}
	})
	t.Run("ListFiles inside repo includes untracked non-ignored files", func(t *testing.T) {
		root := t.TempDir()
		runGit := func(args ...string) {
			cmd := exec.Command("git", args...)
			cmd.Dir = root
			cmd.Env = repo.SanitizeEnv(os.Environ())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		runGit("init", "-q")
		if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(readme), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("ignored.md\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "ignored.md"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files, err := ListFiles(root)
		if err != nil {
			t.Fatalf("ListFiles: %v", err)
		}
		if !slices.Contains(files, "README.md") || slices.Contains(files, "ignored.md") {
			t.Fatalf("unexpected files: %v", files)
		}
	})
}
