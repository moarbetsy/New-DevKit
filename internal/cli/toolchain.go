package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/machine"
)

func cmdToolchain(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(`Usage:
  devkit toolchain install [--repo=. --profile=workstation] [--plan|--apply] [--json]

Safety:
  - Plan is default
  - Apply requires DEVKIT_ALLOW_INSTALL=1 in the environment

Behavior:
  - Plan attempts to detect already-installed packages and will skip them
  - team/ci profiles require version pins

Config:
  - Prefer: .devkit/toolchain.json
  - Fallback: .devkit/devkit.json with a "toolchain" object

Example toolchain.json:
  {
    "provider": "winget",
    "packages": [
      { "id": "Git.Git" },
      { "id": "GoLang.Go", "version": "1.22.6" }
    ]
  }

Examples:
  devkit toolchain install --plan --repo=.
  DEVKIT_ALLOW_INSTALL=1 devkit toolchain install --apply --repo=.

`)
		return 0
	}

	sub := strings.ToLower(args[0])
	switch sub {
	case "install":
		return cmdToolchainInstall(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown toolchain subcommand: %s\n", sub)
		return 2
	}
}

func cmdToolchainInstall(args []string) int {
	f, _, err := parseCommonFlags("toolchain install", args)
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

	plan, err := machine.PlanToolchainInstall(machine.Input{
		RepoDir:  f.RepoDir,
		Profile:  f.Profile,
		Scope:    scopeOrDefault(f.Scope, "machine"),
		Platform: core.DetectPlatform(),
	})
	if err != nil {
		log.Error("plan", err.Error())
		return 1
	}

	// annotate invocation
	if plan.Meta == nil {
		plan.Meta = map[string]string{}
	}
	plan.Meta["invocation"] = "toolchain install"

	printPlanSummary(log, plan)

	if f.Apply {
		if os.Getenv("DEVKIT_ALLOW_INSTALL") != "1" {
			log.Error("safety", "Refusing to install: set DEVKIT_ALLOW_INSTALL=1 to proceed")
			return 4
		}
		log.Info("apply", "Applying toolchain install plan")
		if err := engine.ApplyPlan(plan); err != nil {
			log.Error("apply", err.Error())
			return 1
		}
		if err := core.SaveState(st); err != nil {
			log.Error("state", err.Error())
			return 1
		}
		log.Info("done", "Toolchain install complete")
		return 0
	}

	fmt.Fprintln(os.Stdout, "\n(no changes applied; run with --apply to execute installs)")
	return 0
}
