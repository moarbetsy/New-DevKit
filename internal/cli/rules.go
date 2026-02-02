package cli

import (
	"fmt"
	"os"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/rules"
)

func cmdRules(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(`Usage:
  devkit rules build [--plan|--apply] [--repo=.]
  devkit rules sync  [--plan|--apply] [--repo=.]

What:
  build  generates rules from rules-src/ into .cursor/rules/*.mdc
  sync   syncs global rules (~/.cursor/rules) and project rules (.cursor/rules)

`)
		return 0
	}

	sub := args[0]
	f, _, err := parseCommonFlags("rules "+sub, args[1:])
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

	switch sub {
	case "build":
		plan, err := rules.PlanBuild(rules.Input{
			RepoDir:  f.RepoDir,
			Profile:  f.Profile,
			Scope:    scopeOrDefault(f.Scope, "rules"),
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
		plan.Meta["invocation"] = "rules"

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
			log.Info("done", "Rules build complete")
		}
		return 0

	case "sync":
		plan, err := rules.PlanSync(rules.Input{
			RepoDir:  f.RepoDir,
			Profile:  f.Profile,
			Scope:    scopeOrDefault(f.Scope, "rules"),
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
			log.Info("done", "Rules sync complete")
		}
		return 0

	default:
		fmt.Fprintf(os.Stderr, "Unknown rules subcommand: %s\n", sub)
		return 2
	}
}
