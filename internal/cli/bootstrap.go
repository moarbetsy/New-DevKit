package cli

import (
	"fmt"
	"os"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/machine"
)

func cmdBootstrap(args []string) int {
	f, _, err := parseCommonFlags("bootstrap", args)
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

	plan, err := machine.PlanBootstrap(machine.Input{
		RepoDir:  f.RepoDir,
		Profile:  f.Profile,
		Scope:    scopeOrDefault(f.Scope, "machine"),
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
	plan.Meta["invocation"] = "bootstrap"

	printPlanSummary(log, plan)

	if f.Rollback {
		log.Info("rollback", "Rolling back last machine apply (best-effort)")
		if err := engine.RollbackLast("machine"); err != nil {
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
		log.Info("done", "Bootstrap complete")
		return 0
	}

	fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to perform actions)")
	return 0
}
