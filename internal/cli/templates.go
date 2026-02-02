package cli

import (
	"fmt"
	"os"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/gov"
)

func cmdNew(args []string) int {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: devkit new <template> <dir> [--apply]")
		return 2
	}
	template := args[0]
	targetDir := args[1]
	f, _, err := parseCommonFlags("new", args[2:])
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

	plan, err := gov.PlanNewRepo(gov.Input{
		RepoDir:  targetDir,
		Template: template,
		Profile:  f.Profile,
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
	plan.Meta["invocation"] = "templates"

	printPlanSummary(log, plan)

	if f.Apply {
		if err := engine.ApplyPlan(plan); err != nil {
			log.Error("apply", err.Error())
			return 1
		}
		if err := core.SaveState(st); err != nil {
			log.Error("state", err.Error())
			return 1
		}
		log.Info("done", "Repo created")
		return 0
	}

	fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to create files)")
	return 0
}

func cmdApply(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: devkit apply <template> [--repo=. --apply]")
		return 2
	}
	template := args[0]
	f, _, err := parseCommonFlags("apply", args[1:])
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

	plan, err := gov.PlanApplyTemplate(gov.Input{
		RepoDir:  f.RepoDir,
		Template: template,
		Profile:  f.Profile,
		Platform: core.DetectPlatform(),
	})
	if err != nil {
		log.Error("plan", err.Error())
		return 1
	}
	printPlanSummary(log, plan)

	if f.Apply {
		if err := engine.ApplyPlan(plan); err != nil {
			log.Error("apply", err.Error())
			return 1
		}
		if err := core.SaveState(st); err != nil {
			log.Error("state", err.Error())
			return 1
		}
		log.Info("done", "Template applied")
		return 0
	}

	fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to perform actions)")
	return 0
}
