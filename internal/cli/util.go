package cli

import (
	"fmt"

	"github.com/moarbetsy/devkit/internal/core"
)

func scopeOrDefault(scope, def string) string {
	if scope == "" {
		return def
	}
	return scope
}

func printPlanSummary(log *core.Logger, plan core.Plan) {
	log.Info("plan.summary", fmt.Sprintf("%d action(s) (%s)", len(plan.Actions), plan.Domain))
	for i, a := range plan.Actions {
		log.Info("plan.action", fmt.Sprintf("%02d %s", i+1, a.Describe()))
	}
}
