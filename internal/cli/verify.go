package cli

import (
	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/modules/repo"
)

func cmdVerify(args []string) int {
	f, _, err := parseCommonFlags("verify", args)
	if err != nil {
		return 2
	}
	log := core.NewLogger(f.JSON)

	ok, report, err := repo.Verify(repo.Input{
		RepoDir:  f.RepoDir,
		Profile:  f.Profile,
		Scope:    scopeOrDefault(f.Scope, "repo"),
		Platform: core.DetectPlatform(),
	})
	if err != nil {
		log.Error("verify", err.Error())
		return 1
	}

	log.Info("verify", report)
	if !ok {
		return 3
	}
	return 0
}
