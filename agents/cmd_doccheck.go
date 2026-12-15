package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/nilbot/dotfiles/agents/internal/doccheck"
	"github.com/nilbot/dotfiles/agents/internal/exitcode"
	"github.com/nilbot/dotfiles/agents/internal/repo"
)

func runDoccheck(args []string, stdin io.Reader, stdout io.Writer) int {
	fs := flag.NewFlagSet("doccheck", flag.ContinueOnError)
	fs.SetOutput(stdout)
	configPath := fs.String("config", "", "path to doccheck JSON config (defaults to .agents/doccheck.json if present)")
	seal := fs.String("seal", "", "seal archived decision record at `path` into docs/decisions/archived/manifest.json")
	useStdin := fs.Bool("stdin", false, "check standard input for secret and proxy patterns")
	if err := fs.Parse(args); err != nil {
		return exitcode.Malformed
	}
	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	if fs.NArg() > 0 ||
		(seen["seal"] && *seal == "") ||
		(seen["config"] && *configPath == "") ||
		(seen["seal"] && seen["stdin"]) ||
		(seen["config"] && (seen["seal"] || seen["stdin"])) {
		fmt.Fprintln(stdout, usageFor("doccheck"))
		return exitcode.Malformed
	}

	if *useStdin {
		findings, err := doccheck.ScanText("<stdin>", stdin)
		if err != nil {
			fmt.Fprintf(stdout, "agents doccheck: %v\n", err)
			return exitcode.NoRecord
		}
		for _, f := range findings {
			fmt.Fprintln(stdout, f)
		}
		if len(findings) > 0 {
			return exitcode.Advisory
		}
		return exitcode.OK
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stdout, "agents doccheck: could not resolve the current directory")
		return exitcode.NoRecord
	}
	rc, err := repo.Discover(cwd)
	if err != nil {
		if errors.Is(err, repo.ErrNotARepo) {
			fmt.Fprintln(stdout, "agents doccheck: not inside a git repository")
			return exitcode.Skip
		}
		fmt.Fprintln(stdout, "agents doccheck: could not inspect the git repository")
		return exitcode.NoRecord
	}

	if *seal != "" {
		if err := doccheck.Seal(rc.Root, *seal); err != nil {
			fmt.Fprintf(stdout, "agents doccheck: %v\n", err)
			return exitcode.NoRecord
		}
		fmt.Fprintf(stdout, "sealed %s\n", *seal)
		return exitcode.OK
	}

	cfgArg := *configPath
	if cfgArg != "" && !filepath.IsAbs(cfgArg) {
		cfgArg = filepath.Join(cwd, cfgArg)
	}
	cfg, err := doccheck.LoadConfig(rc.Root, cfgArg)
	if err != nil {
		fmt.Fprintf(stdout, "agents doccheck: %v\n", err)
		return exitcode.NoRecord
	}
	files, err := doccheck.ListFiles(rc.Root)
	if err != nil {
		fmt.Fprintf(stdout, "agents doccheck: %v\n", err)
		return exitcode.NoRecord
	}
	findings, err := doccheck.Run(rc.Root, files, cfg)
	if err != nil {
		fmt.Fprintf(stdout, "agents doccheck: %v\n", err)
		return exitcode.NoRecord
	}
	for _, f := range findings {
		fmt.Fprintln(stdout, f)
	}
	if len(findings) > 0 {
		return exitcode.Advisory
	}
	return exitcode.OK
}
