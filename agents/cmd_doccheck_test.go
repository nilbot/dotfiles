package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nilbot/dotfiles/agents/internal/exitcode"
	"github.com/nilbot/dotfiles/agents/internal/scaffold"
)

func initDoccheckRepo(t *testing.T) string {
	t.Helper()
	root := newRepo(t)
	if err := scaffold.Create(root, false); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestDoccheckCommandExitContract(t *testing.T) {
	t.Run("fresh scaffolded repo exits 0 without config", func(t *testing.T) {
		root := initDoccheckRepo(t)
		t.Chdir(root)
		var out bytes.Buffer
		if got := runDoccheck(nil, strings.NewReader(""), &out); got != exitcode.OK {
			t.Fatalf("exit = %d, want %d\n%s", got, exitcode.OK, out.String())
		}
	})

	t.Run("broken link exits 1 (Advisory) and reports finding", func(t *testing.T) {
		root := initDoccheckRepo(t)
		if err := os.WriteFile(filepath.Join(root, "docs", "broken.md"), []byte("See [missing](missing.md).\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Chdir(root)
		var out bytes.Buffer
		if got := runDoccheck(nil, strings.NewReader(""), &out); got != exitcode.Advisory {
			t.Fatalf("exit = %d, want %d\n%s", got, exitcode.Advisory, out.String())
		}
		if !strings.Contains(out.String(), "[link]") {
			t.Errorf("output missing [link] finding:\n%s", out.String())
		}
	})

	t.Run("conflicting or positional args exit 3 (Malformed)", func(t *testing.T) {
		root := initDoccheckRepo(t)
		t.Chdir(root)
		for _, args := range [][]string{
			{"extra"},
			{"--seal", "x", "--stdin"},
			{"--config", "c.json", "--stdin"},
			{"--config", "c.json", "--seal", "x"},
			{"--seal", ""},
			{"--config", ""},
			{"--config", "", "--stdin"},
			{"--seal", "", "--stdin"},
		} {
			var out bytes.Buffer
			if got := runDoccheck(args, strings.NewReader(""), &out); got != exitcode.Malformed {
				t.Errorf("args %v exit = %d, want %d\n%s", args, got, exitcode.Malformed, out.String())
			}
		}
	})

	t.Run("relative --config resolves from caller working directory", func(t *testing.T) {
		root := initDoccheckRepo(t)
		sub := filepath.Join(root, "docs")
		if err := os.WriteFile(filepath.Join(sub, "custom.json"), []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Chdir(sub)
		var out bytes.Buffer
		if got := runDoccheck([]string{"--config", "custom.json"}, strings.NewReader(""), &out); got != exitcode.OK {
			t.Fatalf("relative --config exit = %d, want %d\n%s", got, exitcode.OK, out.String())
		}
	})

	t.Run("outside git repo exits 4 (Skip)", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("GIT_CEILING_DIRECTORIES", dir)
		nested := filepath.Join(dir, "nested")
		if err := os.MkdirAll(nested, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(nested)
		var out bytes.Buffer
		if got := runDoccheck(nil, strings.NewReader(""), &out); got != exitcode.Skip {
			t.Errorf("exit = %d, want %d\n%s", got, exitcode.Skip, out.String())
		}
	})

	t.Run("missing explicit --config exits 5 (NoRecord)", func(t *testing.T) {
		root := initDoccheckRepo(t)
		t.Chdir(root)
		var out bytes.Buffer
		if got := runDoccheck([]string{"--config", "does-not-exist.json"}, strings.NewReader(""), &out); got != exitcode.NoRecord {
			t.Errorf("exit = %d, want %d\n%s", got, exitcode.NoRecord, out.String())
		}
	})

	t.Run("--stdin detects secret even outside git repo", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("GIT_CEILING_DIRECTORIES", dir)
		t.Chdir(dir)
		aws := "AKIA" + strings.Repeat("Z", 16)
		var out bytes.Buffer
		if got := runDoccheck([]string{"--stdin"}, strings.NewReader("key "+aws+"\n"), &out); got != exitcode.Advisory {
			t.Fatalf("exit = %d, want %d\n%s", got, exitcode.Advisory, out.String())
		}
		if strings.Contains(out.String(), aws) {
			t.Errorf("stdin finding leaked secret value:\n%s", out.String())
		}
		if !strings.Contains(out.String(), "<stdin>:1: [secret]") {
			t.Errorf("unexpected output:\n%s", out.String())
		}

		out.Reset()
		if got := runDoccheck([]string{"--stdin"}, strings.NewReader("clean text\n"), &out); got != exitcode.OK {
			t.Fatalf("clean --stdin exit = %d, want %d\n%s", got, exitcode.OK, out.String())
		}
	})

	t.Run("--seal records archived SHA-256 and doccheck passes", func(t *testing.T) {
		root := initDoccheckRepo(t)
		rel := filepath.Join("docs", "decisions", "archived", "process", "2026-01-01-sample.md")
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		body := "# Decision: Sample\n\nStatus: implemented\nArchived: 2026-01-02\n\n## Problem\n\nText.\n"
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("git", "add", ".")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git add: %v\n%s", err, out)
		}
		t.Chdir(root)

		var out bytes.Buffer
		if got := runDoccheck([]string{"--seal", filepath.ToSlash(rel)}, strings.NewReader(""), &out); got != exitcode.OK {
			t.Fatalf("--seal exit = %d, want %d\n%s", got, exitcode.OK, out.String())
		}
		out.Reset()
		if got := runDoccheck(nil, strings.NewReader(""), &out); got != exitcode.OK {
			t.Fatalf("doccheck after seal exit = %d, want %d\n%s", got, exitcode.OK, out.String())
		}
	})
}
