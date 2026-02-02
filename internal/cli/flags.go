package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
)

type CommonFlags struct {
	Plan     bool
	Apply    bool
	Rollback bool
	Scope    string
	Profile  string
	JSON     bool
	RepoDir  string
}

func parseCommonFlags(cmd string, args []string) (CommonFlags, []string, error) {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var f CommonFlags
	// default behavior: plan=true, apply=false
	fs.BoolVar(&f.Plan, "plan", true, "show what would change (default)")
	fs.BoolVar(&f.Apply, "apply", false, "apply changes")
	fs.BoolVar(&f.Rollback, "rollback", false, "rollback last apply (where supported)")
	fs.StringVar(&f.Scope, "scope", "", "machine|repo|rules|governance (optional)")
	fs.StringVar(&f.Profile, "profile", "workstation", "workstation|team|ci")
	fs.BoolVar(&f.JSON, "json", false, "emit JSON logs")
	fs.StringVar(&f.RepoDir, "repo", ".", "repository directory (default .)")

	// keep errors readable
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Use: devkit %s --help\n", cmd)
	}

	if err := fs.Parse(args); err != nil {
		return CommonFlags{}, nil, err
	}

	// If user explicitly says --apply, we treat plan as still true (plan+apply),
	// because we always compute a plan before applying.
	if f.Apply && !f.Plan {
		f.Plan = true
	}

	// If neither plan nor apply were explicitly set (rare), keep defaults.

	rest := fs.Args()

	// Sanity
	if f.Rollback && f.Apply {
		return CommonFlags{}, nil, errors.New("--rollback cannot be combined with --apply")
	}
	f.Scope = strings.TrimSpace(f.Scope)

	_ = core.ValidProfile(f.Profile) // validated at runtime by commands

	return f, rest, nil
}
