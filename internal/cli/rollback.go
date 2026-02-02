package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/moarbetsy/devkit/internal/core"
)

func cmdRollback(args []string) int {
	fs := flag.NewFlagSet("rollback", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	runID := fs.String("run", "", "run id to rollback (default: latest match)")
	domain := fs.String("domain", "", "domain to filter (machine|repo|rules|governance)")
	repo := fs.String("repo", "", "repo path to filter (must match stored absolute path)")
	apply := fs.Bool("apply", false, "perform rollback (default is plan)")
	jsonMode := fs.Bool("json", false, "emit JSON logs")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	log := core.NewLogger(*jsonMode)

	st, err := core.LoadState()
	if err != nil {
		log.Error("state", err.Error())
		return 1
	}
	engine := core.NewEngine(log, st)

	absRepo := *repo
	if absRepo != "" {
		absRepo, err = filepath.Abs(absRepo)
		if err != nil {
			log.Error("repo", err.Error())
			return 1
		}
	}

	q := core.RollbackQuery{
		RunID:  *runID,
		Domain: *domain,
		Repo:   absRepo,
		Latest: *runID == "",
	}
	rec, idx, err := engine.FindApply(q)
	if err != nil {
		log.Error("rollback.find", err.Error())
		return 1
	}

	log.Info("rollback.plan", fmt.Sprintf("would rollback run %s (%s) %s", rec.ID, rec.Domain, rec.Invocation))
	for i := len(rec.Actions) - 1; i >= 0; i-- {
		a := rec.Actions[i]
		if a.BackupPath != "" {
			log.Info("rollback.action", fmt.Sprintf("restore %s <- %s", a.Target, a.BackupPath))
		} else if a.BeforeHash == "" {
			log.Info("rollback.action", fmt.Sprintf("remove %s (was created)", a.Target))
		} else {
			log.Info("rollback.action", fmt.Sprintf("skip %s (no backup)", a.Target))
		}
	}

	if !*apply {
		fmt.Fprintln(os.Stdout, "\n(no rollback applied; run with --apply to execute)")
		return 0
	}

	if err := engine.RollbackApply(rec); err != nil {
		log.Error("rollback.apply", err.Error())
		return 1
	}
	if err := engine.PruneApply(idx); err != nil {
		log.Error("rollback.prune", err.Error())
		return 1
	}
	if err := core.SaveState(st); err != nil {
		log.Error("state", err.Error())
		return 1
	}

	log.Info("rollback.done", "Rollback complete")
	return 0
}
