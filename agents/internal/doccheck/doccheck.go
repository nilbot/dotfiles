// Package doccheck enforces repository documentation invariants: decision
// record paths/headers/sections and archived sealing, relative Markdown links,
// AGENTS.md word budgets, sibling CLAUDE.md symlinks, bilingual docs/user/
// pairs, and accidental secret or private proxy leaks.
package doccheck

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nilbot/dotfiles/agents/internal/repo"
)

// DefaultConfigPath is the optional repo-relative configuration file read when
// --config is not supplied.
const DefaultConfigPath = ".agents/doccheck.json"

// Config controls optional exclusions, explicit AGENTS.md word budgets, and
// legacy decision-record exemptions. A zero Config enables zero-config mode.
type Config struct {
	ConfigPath                 string         `json:"-"`
	Exclude                    []string       `json:"exclude,omitempty"`
	ExcludeSymlinks            []string       `json:"exclude_symlinks,omitempty"`
	Budgets                    map[string]int `json:"budgets,omitempty"`
	LegacyDecisions            []string       `json:"legacy_decisions,omitempty"`
	RequireClaudeSkillsSymlink bool           `json:"require_claude_skills_symlink,omitempty"`
	BilingualUserDocs          bool           `json:"bilingual_user_docs,omitempty"`
}

// Finding is one rule violation. Line is 1-based; 0 means the finding is
// about the path as a whole. Message names the pattern or variable that
// matched, never the matched text, and never quotes a link target.
type Finding struct {
	Path    string
	Line    int
	Rule    string
	Message string
}

// String formats f as "path:line: [rule] message".
func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: [%s] %s", f.Path, f.Line, f.Rule, f.Message)
}

// LoadConfig reads the doccheck configuration under root. When configPath is
// empty and DefaultConfigPath does not exist, it returns a zero Config and nil
// error so freshly initialized repositories work without extra configuration.
func LoadConfig(root, configPath string) (Config, error) {
	explicit := configPath != ""
	display := DefaultConfigPath
	full := filepath.Join(root, filepath.FromSlash(DefaultConfigPath))
	if explicit {
		if filepath.IsAbs(configPath) {
			full = configPath
			if rel, err := filepath.Rel(root, configPath); err == nil && !strings.HasPrefix(rel, "..") {
				display = filepath.ToSlash(rel)
			} else {
				display = configPath
			}
		} else {
			display = path.Clean(filepath.ToSlash(configPath))
			full = filepath.Join(root, filepath.FromSlash(display))
		}
	}

	data, err := os.ReadFile(full)
	if err != nil {
		if !explicit && errors.Is(err, fs.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("%s: %w", display, err)
	}
	trimmed := bytes.TrimSpace(data)
	if !bytes.HasPrefix(trimmed, []byte("{")) {
		return Config{}, fmt.Errorf("%s: config must be a JSON object", display)
	}

	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("%s: %w", display, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: trailing data after JSON object", display)
	}
	cfg.ConfigPath = display
	return cfg, nil
}

// ListFiles runs git ls-files in root and returns the repo-relative paths of
// tracked and untracked files, excluding ignored ones.
func ListFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Dir = root
	cmd.Env = repo.SanitizeEnv(os.Environ())
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("git ls-files: %w: %s", err, bytes.TrimSpace(exit.Stderr))
		}
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
}

// corpus is the listed tree as the rules see it.
type corpus struct {
	configPath                 string
	files                      []string          // all listed, repo-relative paths
	activeFiles                []string          // listed paths not matched by Exclude
	listed                     map[string]bool   // all listed files (used for link & target checks)
	dirs                       map[string]bool   // every directory holding any listed path, "." included
	content                    map[string][]byte // contents of every non-excluded regular file
	targets                    map[string]string // target of every non-excluded symlink
	excludes                   []string
	excludeSymlinks            map[string]bool
	legacyDecisions            map[string]bool
	legacyOrder                []string
	requireClaudeSkillsSymlink bool
	bilingualUserDocs          bool
}

func (c *corpus) configDisplayPath() string {
	if c.configPath != "" {
		return c.configPath
	}
	return DefaultConfigPath
}

func (c *corpus) isExcluded(p string) bool {
	for _, prefix := range c.excludes {
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			return true
		}
	}
	return false
}

// Run checks files, the repo-relative paths that git lists under root,
// against every documentation rule according to cfg. Excluded paths stay
// indexed for link target resolution while their contents are skipped. The
// findings are sorted by path, line, rule, and message.
func Run(root string, files []string, cfg Config) ([]Finding, error) {
	if !slices.ContainsFunc(files, func(p string) bool { return strings.HasSuffix(p, ".md") }) {
		return nil, errors.New("no Markdown file is listed; run doccheck from the repository root")
	}
	c, err := load(root, files, cfg)
	if err != nil {
		return nil, err
	}
	findings, err := checkDecisions(c)
	if err != nil {
		return nil, err
	}
	findings = append(findings, checkLinks(c)...)
	findings = append(findings, checkBudgets(c, cfg.Budgets)...)
	findings = append(findings, checkSymlinks(c)...)
	findings = append(findings, checkPairs(c)...)
	findings = append(findings, checkSecrets(c)...)
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(
			strings.Compare(a.Path, b.Path),
			cmp.Compare(a.Line, b.Line),
			strings.Compare(a.Rule, b.Rule),
			strings.Compare(a.Message, b.Message),
		)
	})
	return findings, nil
}

func normalizePattern(raw string) string {
	trimmed := strings.TrimSuffix(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return ""
	}
	clean := strings.TrimPrefix(path.Clean(filepath.ToSlash(trimmed)), "./")
	if clean == "" || clean == "." {
		return ""
	}
	return clean
}

// load populates listed and dirs from all files, then reads contents and
// symlink targets for non-excluded paths.
func load(root string, files []string, cfg Config) (*corpus, error) {
	c := &corpus{
		configPath:                 cfg.ConfigPath,
		files:                      files,
		listed:                     map[string]bool{},
		dirs:                       map[string]bool{},
		content:                    map[string][]byte{},
		targets:                    map[string]string{},
		excludeSymlinks:            map[string]bool{},
		legacyDecisions:            map[string]bool{},
		requireClaudeSkillsSymlink: cfg.RequireClaudeSkillsSymlink,
		bilingualUserDocs:          cfg.BilingualUserDocs,
	}
	for _, raw := range cfg.Exclude {
		if norm := normalizePattern(raw); norm != "" {
			c.excludes = append(c.excludes, norm)
		}
	}
	for _, raw := range cfg.ExcludeSymlinks {
		if norm := normalizePattern(raw); norm != "" {
			c.excludeSymlinks[norm] = true
		}
	}
	for _, raw := range cfg.LegacyDecisions {
		norm := strings.TrimPrefix(path.Clean(filepath.ToSlash(strings.TrimSpace(raw))), "./")
		if norm != "" && norm != "." && !c.legacyDecisions[norm] {
			c.legacyDecisions[norm] = true
			c.legacyOrder = append(c.legacyOrder, norm)
		}
	}

	for _, p := range files {
		c.listed[p] = true
		for d := path.Dir(p); !c.dirs[d]; d = path.Dir(d) {
			c.dirs[d] = true
		}
		if c.isExcluded(p) {
			continue
		}
		c.activeFiles = append(c.activeFiles, p)
		full := filepath.Join(root, filepath.FromSlash(p))
		info, err := os.Lstat(full)
		if err != nil {
			return nil, err
		}
		switch {
		case info.Mode().IsRegular():
			if c.content[p], err = os.ReadFile(full); err != nil {
				return nil, err
			}
		case info.Mode()&fs.ModeSymlink != 0:
			if c.targets[p], err = os.Readlink(full); err != nil {
				return nil, err
			}
		}
	}
	return c, nil
}

// splitLines splits data into lines; line n is element n-1.
func splitLines(data []byte) []string {
	return strings.Split(string(data), "\n")
}

// prose returns the lines of a Markdown file with every line of a fenced code
// block blanked, so line numbers stay intact. A fenced block runs from a line
// whose first non-blank characters are three backticks or three tildes to the
// next such line, both included.
func prose(data []byte) []string {
	lines := splitLines(data)
	inFence := false
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		fence := strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
		if fence || inFence {
			lines[i] = ""
		}
		if fence {
			inFence = !inFence
		}
	}
	return lines
}

// stripCode returns line with every inline code span blanked: the text
// between two equal runs of backticks, the runs included. A run with no equal
// run after it on the line is plain text.
func stripCode(line string) string {
	b := []byte(line)
	for i := 0; i < len(b); {
		n := backticks(b, i)
		if n == 0 {
			i++
			continue
		}
		end := -1
		for j := i + n; j < len(b); {
			m := backticks(b, j)
			if m == n {
				end = j + m
				break
			}
			j += max(m, 1)
		}
		if end < 0 {
			i += n
			continue
		}
		for k := i; k < end; k++ {
			b[k] = ' '
		}
		i = end
	}
	return string(b)
}

func backticks(b []byte, i int) int {
	n := 0
	for i+n < len(b) && b[i+n] == '`' {
		n++
	}
	return n
}

// heading returns the level and title of an ATX heading such as "## Title",
// or level 0 when line isn't a heading.
func heading(line string) (level int, title string) {
	level = len(line) - len(strings.TrimLeft(line, "#"))
	rest := line[level:]
	if level == 0 || level > 6 || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		return 0, ""
	}
	return level, strings.TrimSpace(rest)
}
