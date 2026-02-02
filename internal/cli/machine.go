package cli

import (
	"fmt"
	"os"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/machine"
)

func cmdMachine(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(`Usage:
  devkit machine install [--plan|--apply] [--repo=.] [--profile=team|ci]

What:
  install  install packages from .devkit/toolchain.json (team/ci profiles only).
           Requires DEVKIT_ALLOW_INSTALL=1 when using --apply.

`)
		return 0
	}

	sub := args[0]
	switch sub {
	case "install":
		return cmdMachineInstall(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown machine subcommand: %s\n", sub)
		return 2
	}
}

func cmdMachineInstall(args []string) int {
	f, _, err := parseCommonFlags("machine install", args)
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

	plan, err := machine.PlanInstall(machine.Input{
		RepoDir:  f.RepoDir,
		Profile:  f.Profile,
		Scope:    scopeOrDefault(f.Scope, "machine"),
		Platform: core.DetectPlatform(),
	})
	if err != nil {
		log.Error("plan", err.Error())
		return 1
	}

	printPlanSummary(log, plan)

	if f.Apply {
		log.Info("apply", "Applying install plan (requires DEVKIT_ALLOW_INSTALL=1)")
		if err := engine.ApplyPlan(plan); err != nil {
			log.Error("apply", err.Error())
			return 1
		}
		if err := core.SaveState(st); err != nil {
			log.Error("state", err.Error())
			return 1
		}
		log.Info("done", "Machine install complete")
		return 0
	}

	fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to perform installs. Set DEVKIT_ALLOW_INSTALL=1 to allow.)")
	return 0
}
