package cli

import (
	"fmt"
	"os"
)

func Run(args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		PrintHelp()
		return 0
	}

	switch args[0] {
	case "bootstrap":
		return cmdBootstrap(args[1:])
	case "setup":
		return cmdSetup(args[1:])
	case "doctor":
		return cmdDoctor(args[1:])
	case "machine":
		return cmdMachine(args[1:])
	case "scan":
		return cmdScan(args[1:])
	case "verify":
		return cmdVerify(args[1:])
	case "rules":
		return cmdRules(args[1:])
	case "new":
		return cmdNew(args[1:])
	case "apply":
		return cmdApply(args[1:])
	case "rollback":
		return cmdRollback(args[1:])
	case "update":
		return cmdUpdate(args[1:])
	case "version":
		fmt.Println(VersionString())
		return 0
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", args[0])
		PrintHelp()
		return 2
	}
}

func PrintHelp() {
	fmt.Print(`devkit — one tool to bootstrap machines and govern repos (Cursor-era edition)

Usage:
  devkit <command> [options]

Core commands:
  bootstrap         Brand-new machine: install prerequisites + Cursor defaults
  setup             Bring machine to desired state (idempotent)
  doctor            Inspect repo + fix drift (idempotent)
  scan              Report-only repo scan (no writes)
  verify            Run repo contract checks (CI parity-ish)

  rules build       rules-src -> generated rules (*.mdc)
  rules sync        Sync global + project rules
  machine install   Install packages from .devkit/toolchain.json (team|ci)

  new <template> <dir>     Create new repo from a template
  apply <template>         Apply a template to an existing repo safely
  rollback [--run=id] [--apply]   Revert last apply (or specific run)

  update            Self-update placeholder (wire later)
  version           Print version

Global safety flags (for commands that change things):
  --plan            Show what would change (default behavior)
  --apply           Actually perform changes
  --rollback        Revert last apply (where supported)
  --scope=...       machine|repo|rules|governance (default varies)
  --profile=...     workstation|team|ci (default workstation)
  --json            Emit JSON logs (useful in CI)

Examples:
  devkit doctor --plan
  devkit doctor --apply
  devkit rules build --apply
  devkit rules sync --apply
  devkit new governance-lite my-new-repo

Notes:
  This project is designed around a plan/apply engine.
  "Plan" means: discover → compute desired state → actions list.
`)
}
