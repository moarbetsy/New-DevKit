package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/moarbetsy/devkit/internal/core"
)

func cmdRollback(args []string) int {
	fs := flagSetRollback()
	if err := fs.Parse(args); err != nil {
		return 2
	}
	apply := rollbackFlags.Apply
	runID := rollbackFlags.RunID
	repoDir := rollbackFlags.RepoDir
	jsonLog := rollbackFlags.JSON

	log := core.NewLogger(jsonLog)

	st, err := core.LoadState()
	if err != nil {
		log.Error("state", err.Error())
		return 1
	}

	if len(st.Applies) == 0 {
		log.Info("rollback", "No apply records found; nothing to roll back.")
		return 0
	}

	// Resolve which run to roll back
	var target *core.ApplyRecord
	if runID != "" {
		for i := range st.Applies {
			if st.Applies[i].ID == runID {
				target = &st.Applies[i]
				break
			}
		}
		if target == nil {
			log.Error("rollback", fmt.Sprintf("Run %q not found.", runID))
			return 1
		}
	} else {
		// Last run (most recent)
		target = &st.Applies[len(st.Applies)-1]
	}

	// Plan mode: show what would be rolled back
	log.Info("rollback.plan", fmt.Sprintf("Run %s (%s) at %s — %d action(s)",
		target.ID, target.Domain, target.Timestamp, len(target.Actions)))
	for i := len(target.Actions) - 1; i >= 0; i-- {
		a := target.Actions[i]
		log.Info("rollback.action", fmt.Sprintf("%s %s", a.Kind, a.Target))
	}

	if !apply {
		fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to perform rollback)")
		return 0
	}

	engine := core.NewEngine(log, st)
	if err := engine.RollbackRun(target.ID); err != nil {
		log.Error("rollback", err.Error())
		return 1
	}
	if err := core.SaveState(st); err != nil {
		log.Error("state", err.Error())
		return 1
	}
	log.Info("done", "Rollback complete")
	_ = repoDir
	return 0
}

var rollbackFlags struct {
	Apply   bool
	RunID   string
	RepoDir string
	JSON    bool
}

func flagSetRollback() *flag.FlagSet {
	fs := flag.NewFlagSet("rollback", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.BoolVar(&rollbackFlags.Apply, "apply", false, "perform rollback")
	fs.StringVar(&rollbackFlags.RunID, "run", "", "run ID to roll back (default: last run)")
	fs.StringVar(&rollbackFlags.RepoDir, "repo", ".", "repository directory (default .)")
	fs.BoolVar(&rollbackFlags.JSON, "json", false, "emit JSON logs")
	return fs
}
