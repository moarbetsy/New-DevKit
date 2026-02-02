package cli

import (
	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/repo"
)

func cmdScan(args []string) int {
	f, _, err := parseCommonFlags("scan", args)
	if err != nil {
		return 2
	}
	log := core.NewLogger(f.JSON)

	plan, err := repo.PlanScan(repo.Input{
		RepoDir:  f.RepoDir,
		Profile:  f.Profile,
		Scope:    scopeOrDefault(f.Scope, "repo"),
		Platform: core.DetectPlatform(),
	})
	if err != nil {
		log.Error("plan", err.Error())
		return 1
	}

	printPlanSummary(log, plan)
	return 0
}
