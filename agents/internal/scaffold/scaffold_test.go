package scaffold

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newRepo builds a real git repository. An earlier version of these tests just
// mkdir'd .git/info, which git does not recognise as a repository at all -- so
// nothing here ever exercised the path Create actually takes.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-b", "main"},
		{"config", "user.email", "t@example.com"},
		{"config", "user.name", "T"},
		{"config", "commit.gpgsign", "false"},
	} {
		git(t, dir, args...)
	}
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

// excludePath is where git itself would look for dir's exclude file. Asked of
// git rather than computed, so it does not agree with the code under test by
// construction.
func excludePath(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--git-common-dir").Output()
	if err != nil {
		t.Fatalf("git rev-parse --git-common-dir in %s: %v", dir, err)
	}
	common := strings.TrimSpace(string(out))
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	return filepath.Join(common, "info", "exclude")
}

// readExclude reads the exclude file git itself would consult for dir.
func readExclude(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(excludePath(t, dir))
	if err != nil {
		t.Fatalf("exclude: %v", err)
	}
	return string(b)
}

func TestCreateBuildsLayout(t *testing.T) {
	root := newRepo(t)

	if err := Create(root, false); err != nil {
		t.Fatalf("Create: %v", err)
	}
	agentsMD, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(agentsMD), DoctorInstruction) {
		t.Fatalf("new scaffold omits doctor instruction:\n%s", agentsMD)
	}

	for _, rel := range []string{
		".agents/skills",
		"docs/decisions/proposed",
		"docs/decisions/implemented",
		"docs/decisions/rejected",
		"docs/decisions/archived",
		"docs/traces/sessions",
		"docs/traces/plans",
		"docs/traces/experiments",
	} {
		if fi, err := os.Stat(filepath.Join(root, rel)); err != nil || !fi.IsDir() {
			t.Errorf("missing directory %s", rel)
		}
	}

	for _, rel := range []string{
		"DESIGN.md", "GLOSSARY.md", "docs/README.md", "docs/AGENTS.md",
		"docs/decisions/README.md", "docs/decisions/AGENTS.md",
		"docs/decisions/archived/manifest.json", "docs/traces/AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("missing file %s: %v", rel, err)
		}
	}

	// CLAUDE.md is a relative symlink pointing to AGENTS.md at root and beside
	// every subtree AGENTS.md.
	for _, linkRel := range claudeSymlinks {
		fi, err := os.Lstat(filepath.Join(root, linkRel))
		if err != nil {
			t.Fatalf("%s: %v", linkRel, err)
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s must be a symlink to AGENTS.md", linkRel)
		}
		target, _ := os.Readlink(filepath.Join(root, linkRel))
		if target != "AGENTS.md" {
			t.Fatalf("%s -> %q, want AGENTS.md", linkRel, target)
		}
	}

	attrs, err := os.ReadFile(filepath.Join(root, ".gitattributes"))
	if err != nil {
		t.Fatalf(".gitattributes: %v", err)
	}
	if strings.Contains(string(attrs), "merge=union") {
		t.Error("merge=union outlived the tracked index it protected")
	}
	if !strings.Contains(string(attrs), "linguist-generated=true") {
		t.Error(".agents/** should collapse in diffs")
	}
	for _, want := range []string{
		".agents/** linguist-generated=true",
	} {
		if !hasLine(string(attrs), want) {
			t.Errorf(".gitattributes missing the exact line %q:\n%s", want, attrs)
		}
	}
}

func TestCreateDoesNotMigrateExistingInstructionFiles(t *testing.T) {
	root := newRepo(t)
	claudePath := filepath.Join(root, "CLAUDE.md")
	wantClaude := []byte("user-owned claude context\n")
	if err := os.WriteFile(claudePath, wantClaude, 0o644); err != nil {
		t.Fatal(err)
	}
	agentsPath := filepath.Join(root, "AGENTS.md")
	wantAgents := []byte("user-owned agents context\n")
	if err := os.WriteFile(agentsPath, wantAgents, 0o644); err != nil {
		t.Fatal(err)
	}
	dotAgentsPath := filepath.Join(root, ".agents", "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(dotAgentsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	wantDotAgents := []byte("user-owned .agents/AGENTS.md domain rules\n")
	if err := os.WriteFile(dotAgentsPath, wantDotAgents, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Create(root, false); err != nil {
		t.Fatal(err)
	}

	gotClaude, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotClaude) != string(wantClaude) {
		t.Fatalf("Create migrated existing CLAUDE.md: got %q want %q", gotClaude, wantClaude)
	}
	gotAgents, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotAgents) != string(wantAgents) {
		t.Fatalf("Create migrated existing AGENTS.md: got %q want %q", gotAgents, wantAgents)
	}
	gotDotAgents, err := os.ReadFile(dotAgentsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotDotAgents) != string(wantDotAgents) {
		t.Fatalf("Create migrated existing .agents/AGENTS.md: got %q want %q", gotDotAgents, wantDotAgents)
	}
}

// A linked worktree's .git is a regular FILE, so <root>/.git/info/exclude is not
// a path that can be created -- MkdirAll fails with ENOTDIR. Create used to die
// there, after writing .agents/, CLAUDE.md, AGENTS.md and .gitattributes and
// before anything was wired, on every run.
func TestCreateWorksInALinkedWorktree(t *testing.T) {
	main := newRepo(t)
	if err := os.WriteFile(filepath.Join(main, "f.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, main, "add", "f.txt")
	git(t, main, "commit", "-m", "init", "--no-verify")

	linked := filepath.Join(t.TempDir(), "linked")
	git(t, main, "worktree", "add", "-b", "feat", linked)

	// Precondition: without this the test silently degrades to a plain repo.
	if fi, err := os.Lstat(filepath.Join(linked, ".git")); err != nil || fi.IsDir() {
		t.Fatalf("fixture is not a linked worktree: .git must be a regular file (err=%v)", err)
	}

	if err := Create(linked, false); err != nil {
		t.Fatalf("Create in a linked worktree: %v", err)
	}

	// The exclude lines must land where git will actually read them, which for a
	// worktree is the common dir it shares with the main checkout.
	exclude := readExclude(t, linked)
	for _, want := range excludeLines {
		if !hasLine(exclude, want) {
			t.Errorf("exclude missing %q:\n%s", want, exclude)
		}
	}
	// git is the arbiter: ask it, rather than trusting our own path arithmetic.
	assertIgnored(t, linked, ".claude/settings.json")
	assertIgnored(t, linked, ".claude/.agents-wire.lock")
	assertIgnored(t, linked, ".codex/hooks.json")
	assertIgnored(t, linked, ".codex/.agents-wire.lock")

	if _, err := os.Stat(filepath.Join(linked, ".agents", "skills")); err != nil {
		t.Errorf("layout missing in the worktree: %v", err)
	}
}

// --local's only mechanism is an exclude entry, and a linked worktree SHARES
// info/exclude with its main checkout. Measured consequence over there:
// already-tracked .agents/ content stays visible, but every NEW file under
// .agents/ becomes invisible -- git check-ignore matches it, it drops out of
// `git status --untracked-files=all`, and `git add .` skips it. That silently
// discards exactly the handoffs, memory notes and traces this tool exists to
// preserve, so Create refuses. A warning in scrollback would not be a defence.
func TestCreateLocalRefusesInALinkedWorktree(t *testing.T) {
	main := newRepo(t)
	if err := os.WriteFile(filepath.Join(main, "f.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, main, "add", "f.txt")
	git(t, main, "commit", "-m", "init", "--no-verify")

	linked := filepath.Join(t.TempDir(), "linked")
	git(t, main, "worktree", "add", "-b", "feat", linked)

	// Precondition: a hand-made .git/info is not a repository git will accept,
	// and a second clone shares no exclude file. Only a real `git worktree add`
	// exercises this.
	if fi, err := os.Lstat(filepath.Join(linked, ".git")); err != nil || fi.IsDir() {
		t.Fatalf("fixture is not a linked worktree: .git must be a regular file (err=%v)", err)
	}

	// Errorf, not Fatalf: everything below is what refusing is FOR, and a run
	// that stops here would report the missing error without ever showing the
	// damage it prevents.
	if err := Create(linked, true); !errors.Is(err, ErrLocalInLinkedWorktree) {
		t.Errorf("Create(--local) in a linked worktree: err = %v, want ErrLocalInLinkedWorktree", err)
	}

	// Refused before writing anything: a repo left half-scaffolded and unwired is
	// the other way this goes wrong, and `init` reports the same failure either
	// way.
	for _, rel := range []string{".agents", "CLAUDE.md", "AGENTS.md", ".gitattributes"} {
		if _, err := os.Lstat(filepath.Join(linked, rel)); !os.IsNotExist(err) {
			t.Errorf("refusal left %s behind (err=%v)", rel, err)
		}
	}

	// The shared exclude is what the refusal protects. It may not exist at all
	// here, which is equally fine; what must not be true is that /.agents/ is in
	// it.
	if b, err := os.ReadFile(excludePath(t, linked)); err == nil && hasLine(string(b), "/.agents/") {
		t.Errorf("refusal still wrote /.agents/ to the shared exclude:\n%s", b)
	}
	// git is the arbiter, and the main checkout is where the damage would show.
	for _, dir := range []string{main, linked} {
		assertNotIgnored(t, dir, ".agents/reports/handoff/2026-08-07-lane.md")
	}

	// The main checkout of the very same repo is not a linked worktree, so
	// --local still works there. Without this the refusal could be "any repo that
	// has worktrees" and nothing would notice.
	if err := Create(main, true); err != nil {
		t.Fatalf("Create(--local) in the main checkout: %v", err)
	}
	if !hasLine(readExclude(t, main), "/.agents/") {
		t.Errorf("--local in the main checkout must still exclude .agents/:\n%s", readExclude(t, main))
	}
}

func assertNotIgnored(t *testing.T, dir, path string) {
	t.Helper()
	cmd := exec.Command("git", "check-ignore", "-q", path)
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		t.Errorf("git ignores %s in %s: new agent output would be dropped silently", path, dir)
	}
}

func assertIgnored(t *testing.T, dir, path string) {
	t.Helper()
	cmd := exec.Command("git", "check-ignore", "-q", path)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Errorf("git does not ignore %s in %s", path, dir)
	}
}

func TestCreatePreservesExistingFiles(t *testing.T) {
	root := newRepo(t)
	if err := os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitattributes"), []byte("*.png binary\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Create(root, false); err != nil {
		t.Fatalf("Create: %v", err)
	}

	claude, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if string(claude) != "# mine\n" {
		t.Error("an existing CLAUDE.md must not be overwritten")
	}
	attrs, _ := os.ReadFile(filepath.Join(root, ".gitattributes"))
	if !strings.Contains(string(attrs), "*.png binary") {
		t.Error("existing gitattributes lines must survive")
	}
	if !strings.Contains(string(attrs), "linguist-generated=true") {
		t.Error("our lines must still be appended")
	}

	// Idempotent: a second Create must not duplicate the appended lines.
	if err := Create(root, false); err != nil {
		t.Fatalf("second Create: %v", err)
	}
	attrs2, _ := os.ReadFile(filepath.Join(root, ".gitattributes"))
	if strings.Count(string(attrs2), "linguist-generated=true") != 1 {
		t.Errorf("gitattributes duplicated on re-run:\n%s", attrs2)
	}
}

func TestCreateLocalExcludesAgentsDir(t *testing.T) {
	root := newRepo(t)
	if err := Create(root, true); err != nil {
		t.Fatalf("Create: %v", err)
	}
	exclude := readExclude(t, root)
	if !strings.Contains(exclude, "/.agents/") {
		t.Errorf("--local must exclude .agents/:\n%s", exclude)
	}
	// The substring check above is satisfied by the always-written
	// /.agents/.trace-cache/ entry, so on its own it passes even when --local
	// adds nothing at all. The exclude entry has to be the bare directory.
	if !hasLine(string(exclude), "/.agents/") {
		t.Errorf("--local must exclude the whole directory, not just a subpath of it:\n%s", exclude)
	}
}

// TestCreateAppliesEveryExcludeRule is the guard the eight-rule constant did not
// have: only the claude and codex entries were asserted anywhere, so a rule
// could be dropped from excludeLines -- or, worse, left in excludeLines and
// never written -- with every test still green.
//
// The expectations are read from excludeLines rather than copied, because a
// copy passes forever once the constant and the copy part ways, which is the
// drift this test exists to catch. That choice cannot see a rule *removed* from
// the constant (deliberately: the constant is what "every rule" means), so the
// file is also compared against the constant as a set, which catches a rule the
// code still writes after it left the constant.
func TestCreateAppliesEveryExcludeRule(t *testing.T) {
	// The one rule the two modes disagree about. The mode, not the rule, is
	// what this test is about, so it is spelled once here.
	const localOnlyRule = "/.agents/"

	cases := []struct {
		name  string
		local bool
		want  []string
	}{
		{name: "default", local: false, want: append([]string{}, excludeLines...)},
		{name: "local", local: true, want: append(append([]string{}, excludeLines...), localOnlyRule)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			if err := Create(root, tc.local); err != nil {
				t.Fatalf("Create(local=%v): %v", tc.local, err)
			}

			// The file git writes its own comment lines into; only the pattern
			// lines are ours to assert on.
			counts := map[string]int{}
			for _, rule := range excludeRules(readExclude(t, root)) {
				counts[rule]++
			}

			for _, rule := range tc.want {
				t.Run(rule, func(t *testing.T) {
					if counts[rule] != 1 {
						t.Errorf("exclude rule %q appears %d time(s) with local=%v, want exactly once:\n%s",
							rule, counts[rule], tc.local, readExclude(t, root))
					}
				})
			}

			// local=true must not leak /.agents/ into the tracked mode, and the
			// tracked mode must not write anything the constant does not hold.
			wanted := map[string]bool{}
			for _, rule := range tc.want {
				wanted[rule] = true
			}
			for rule, n := range counts {
				if !wanted[rule] {
					t.Errorf("local=%v wrote %d copy(ies) of %q, which it does not declare", tc.local, n, rule)
				}
			}

			// Idempotence: init on an initialized repository changes nothing, and
			// a re-appended rule is how "changes nothing" stops being true.
			if err := Create(root, tc.local); err != nil {
				t.Fatalf("second Create(local=%v): %v", tc.local, err)
			}
			second := excludeRules(readExclude(t, root))
			if len(second) != len(counts) {
				t.Errorf("a second Create(local=%v) changed the rule set from %d rules to %d:\n%s",
					tc.local, len(counts), len(second), readExclude(t, root))
			}
		})
	}
}

// excludeRules returns the pattern lines of an exclude file. `git init` seeds
// info/exclude with comment lines of its own, so counting every non-empty line
// would count git's text as ours.
func excludeRules(content string) []string {
	var rules []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rules = append(rules, line)
	}
	return rules
}

// Without --local, .agents/ is tracked. An exclude entry for it would make the
// scaffolded directory invisible to git in the mode whose entire point is that
// it is committed.
func hasLine(content, want string) bool {
	for _, l := range strings.Split(content, "\n") {
		if strings.TrimSpace(l) == want {
			return true
		}
	}
	return false
}

func TestCreateWithoutLocalTracksAgentsDir(t *testing.T) {
	root := newRepo(t)
	if err := Create(root, false); err != nil {
		t.Fatalf("Create: %v", err)
	}
	exclude := readExclude(t, root)
	if hasLine(exclude, "/.agents/") {
		t.Errorf("without --local, .agents/ must stay tracked:\n%s", exclude)
	}
}

func TestSkillStateAndUpdateSkills(t *testing.T) {
	root := newRepo(t)
	// First skill missing; second matches a prior digest; third is customized.
	if len(bundledSkills) < 3 {
		t.Fatalf("expected at least 3 bundled skills, got %d", len(bundledSkills))
	}
	priorSkill := bundledSkills[1]
	customSkill := bundledSkills[2]

	// Inject a synthetic prior digest for priorSkill in-memory for this test,
	// preserving the original slice afterwards.
	const fakePriorContent = "# old v0.9.0 bundled text\n"
	origPriors := priorSkill.priorDigests
	bundledSkills[1].priorDigests = append([]string{digest([]byte(fakePriorContent))}, origPriors...)
	defer func() { bundledSkills[1].priorDigests = origPriors }()

	priorPath := filepath.Join(root, ".agents", "skills", priorSkill.name, "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(priorPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(priorPath, []byte(fakePriorContent), 0o644); err != nil {
		t.Fatal(err)
	}

	customPath := filepath.Join(root, ".agents", "skills", customSkill.name, "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(customPath), 0o755); err != nil {
		t.Fatal(err)
	}
	const customContent = "# repo custom skill\n"
	if err := os.WriteFile(customPath, []byte(customContent), 0o644); err != nil {
		t.Fatal(err)
	}

	if st, _, err := SkillState(root, bundledSkills[0].name); err != nil || st != StatusMissing {
		t.Fatalf("missing skill status = %v, err=%v; want StatusMissing", st, err)
	}
	if st, _, err := SkillState(root, priorSkill.name); err != nil || st != StatusOutdated {
		t.Fatalf("outdated skill status = %v, err=%v; want StatusOutdated", st, err)
	}
	if st, _, err := SkillState(root, customSkill.name); err != nil || st != StatusCustomized {
		t.Fatalf("customized skill status = %v, err=%v; want StatusCustomized", st, err)
	}

	results, err := UpdateSkills(root)
	if err != nil {
		t.Fatalf("UpdateSkills: %v", err)
	}
	actions := map[string]SkillAction{}
	for _, r := range results {
		actions[r.Name] = r.Action
	}
	if actions[bundledSkills[0].name] != ActionInstalled {
		t.Errorf("missing skill action = %q, want %q", actions[bundledSkills[0].name], ActionInstalled)
	}
	if actions[priorSkill.name] != ActionUpdated {
		t.Errorf("outdated skill action = %q, want %q", actions[priorSkill.name], ActionUpdated)
	}
	if actions[customSkill.name] != ActionPreserved {
		t.Errorf("customized skill action = %q, want %q", actions[customSkill.name], ActionPreserved)
	}

	// Prior skill now matches embedded asset; custom skill stays untouched.
	if st, _, err := SkillState(root, priorSkill.name); err != nil || st != StatusCurrent {
		t.Fatalf("updated skill status = %v, err=%v; want StatusCurrent", st, err)
	}
	gotCustom, _ := os.ReadFile(customPath)
	if string(gotCustom) != customContent {
		t.Errorf("customized skill overwritten: got %q, want %q", gotCustom, customContent)
	}
}
