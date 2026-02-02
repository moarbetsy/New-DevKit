package cli

import (
	"fmt"
	"os"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/repo"
)

func cmdDoctor(args []string) int {
	f, _, err := parseCommonFlags("doctor", args)
	if err != nil {
		return 2
	}
	log := core.NewLogger(f.JSON)

	st, err := core.LoadState()
	if err != nil {
		log.Error("state", err.Error())
		return 1
	}
	engine := core.NewEngine(log, st)

	plan, err := repo.PlanDoctor(repo.Input{
		RepoDir:  f.RepoDir,
		Profile:  f.Profile,
		Scope:    scopeOrDefault(f.Scope, "repo"),
		Platform: core.DetectPlatform(),
	})
	if err != nil {
		log.Error("plan", err.Error())
		return 1
	}

	// annotate invocation for rollback UX
	if plan.Meta == nil {
		plan.Meta = map[string]string{}
	}
	plan.Meta["invocation"] = "doctor"

	printPlanSummary(log, plan)

	if f.Rollback {
		log.Info("rollback", "Rolling back last repo apply (best-effort)")
		if err := engine.RollbackLast("repo"); err != nil {
			log.Error("rollback", err.Error())
			return 1
		}
		if err := core.SaveState(st); err != nil {
			log.Error("state", err.Error())
			return 1
		}
		return 0
	}

	if f.Apply {
		log.Info("apply", "Applying plan")
		if err := engine.ApplyPlan(plan); err != nil {
			log.Error("apply", err.Error())
			return 1
		}
		if err := core.SaveState(st); err != nil {
			log.Error("state", err.Error())
			return 1
		}
		log.Info("done", "Doctor complete")
		return 0
	}

	fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to perform actions)")
	return 0
}
