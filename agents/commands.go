package main

// rootCommand assembles the declarations. This is the one central artifact in
// the design; everything else about a command is declared beside its
// implementation and rendered from here. Nothing writes prose into this file
// beyond the declarations themselves.
func rootCommand() *Command {
	return &Command{Name: "agents", Usage: "agents <command> [flags]", Sub: []*Command{
		{
			// help is a command like any other rather than a special case in
			// dispatch, so its own usage line lives where every other one does.
			// `agents help --all` was advertised by a hardcoded line in the
			// renderer and by nothing else; that is the shape of text living
			// outside the tree that this design is meant to end.
			Name: "help", Summary: "print the listing, or one command's page",
			Usage:    "agents help [<command> [<subcommand>...]] [--all]\nagents help --render=markdown",
			Detail:   "Prints the command listing, or one command's own page at any depth -- a path such as `agents help init` reaches that command's own page. --all adds the commands only git and harnesses invoke, which the listing a person reads leaves out. --help and -h anywhere in an invocation mean the same as `agents help` for the command path in front of them. --render=markdown emits the whole surface as a markdown table for the generated README block, and takes no command path.",
			Audience: []Audience{Human, Agent},
			Run:      func(a []string, io IO) int { return runHelp(a, io.Out) },
		},
		{
			Name: "init", Summary: "create .agents/, docs/, GLOSSARY.md, DESIGN.md, and wiring",
			Usage:    "agents init [--local] [--update-skills]",
			Detail:   "Creates the .agents/ tree, DESIGN.md, GLOSSARY.md, docs/ (AGENTS.md, decisions/, traces/), the root and subtree AGENTS.md/CLAUDE.md symlinks, the bundled skills, and the harness wiring. Prints the remaining trust steps and exits 1 (advisory), because wiring is written but not yet live. --local keeps .agents/ out of the repository, and is refused inside a linked worktree where info/exclude is shared with the main checkout. --update-skills updates unmodified older bundled skills to this binary's defaults while preserving repository customizations.",
			Audience: []Audience{Human, Agent},
			Run:      func(a []string, io IO) int { return runInit(a, io.Out) },
		},
		{
			Name: "wire", Summary: "remove this tool's entries from harness configs",
			Usage:    "agents wire",
			Detail:   "Removes from each harness config the hook entries this tool wrote in an earlier version, and installs the skills symlink each harness needs. It adds no hook entries of its own: nothing records harness lifecycle events any more. Every other setting in those files is preserved, and a config left holding nothing is removed.",
			Audience: []Audience{Human, Agent},
			Run:      func(a []string, io IO) int { return runWire(a, io.Out) },
		},
		{
			Name: "doctor", Summary: "report wiring, trust, and scaffold state",
			Usage:    "agents doctor",
			Detail:   "Reports whether a harness config still holds an entry this tool wrote and no longer answers, whether the root AGENTS.md, CLAUDE.md symlink, documentation standard, glossary, and bundled skills are intact or outdated, what the harnesses trust, and the state of the git hook chain. Observes; never changes state. Exits 1 when any check is advisory.",
			Audience: []Audience{Human, Agent},
			Run:      func(a []string, io IO) int { return runDoctor(a, io.Out) },
		},
		{
			Name: "doccheck", Summary: "check docs, links, budgets, symlinks, and secrets",
			Usage:    "agents doccheck [--config <path>]\nagents doccheck --seal <path>\nagents doccheck --stdin",
			Detail:   "Enforces documentation invariants across git-listed files: decision record paths, headers, required sections, and archived SHA-256 sealing; relative Markdown links; AGENTS.md word budgets; sibling CLAUDE.md symlinks; bilingual docs/user/ pairs; and secret or private proxy leaks. Reads .agents/doccheck.json when present (or --config), and defaults cleanly with no config file. Exits 0 when clean, 1 when findings are reported, 3 on malformed flags, 4 outside a git repository, and 5 when a check cannot complete.",
			Audience: []Audience{Human, Agent, CI},
			Run:      func(a []string, io IO) int { return runDoccheck(a, io.In, io.Out) },
		},
		{
			Name: "version", Summary: "print binary version and build provenance",
			Usage:    "agents version",
			Detail:   "Prints binary version, git commit, and build timestamp.",
			Audience: []Audience{Human, Agent},
			Run:      func(a []string, io IO) int { return runVersion(a, io.Out) },
		},
		{
			Name: "guard", Summary: "pre-commit checks (the only command that blocks)",
			Usage:    "agents guard --staged",
			Detail:   "Scans staged .agents/ content for secrets, and warns on a commit mixing agent context with code. Invoked automatically on every pre-commit; main.go maps its advisory result to success so a warning does not abort the commit.",
			Audience: []Audience{Git, CI},
			Run:      func(a []string, io IO) int { return runGuard(a, io.Out) },
		},
		{
			// Not the `agents hook` entry point deleted on 2026-09-21: that one
			// recorded harness lifecycle events. This one runs a Git hook for
			// the chain entry that invoked it, and it is the only way in -- the
			// argv[0] multicall it replaces survives one release as a shim.
			Name: "githook", Summary: "run one Git hook for the chain entry that invoked it",
			Usage:    "agents githook <name> --checkout <path>",
			Detail:   "Runs one Git hook in three parts, in order: the repository's own hook of that name, then the executable personal stages named `<anything>.<name>` under `<path>/git/hooks/`, then the built-in stage. `<path>` is `-` when the chain record names no checkout, and then no personal stages run. Invoked only by the four generated entries in the hook chain; `--checkout` is the value the entry read from the record, Git's own arguments follow it, and they are forwarded verbatim.",
			Audience: []Audience{Git, CI},
			Run:      func(a []string, io IO) int { return runGithook(a, io.In, io.Out, io.Err) },
		},
	}}
}
