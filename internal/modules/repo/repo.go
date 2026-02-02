package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/core/actions"
)

type Input struct {
	RepoDir  string
	Profile  string
	Scope    string
	Platform core.Platform
}

func PlanDoctor(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	repoDir, err := filepath.Abs(in.RepoDir)
	if err != nil {
		return core.Plan{}, err
	}

	plan := core.Plan{
		Domain:  "repo",
		Actions: []core.Action{},
		Meta:    map[string]string{"repo": repoDir, "profile": in.Profile},
	}

	// Ensure .cursor/rules exists (rules module will populate)
	plan.Actions = append(plan.Actions, actions.WriteFileAction{
		ActionID: "repo.mkdir.cursor_rules",
		Path:     filepath.Join(repoDir, ".cursor", "rules", ".keep"),
		Data:     []byte(""),
		Perm:     0o644,
		Domain:   "repo",
	})

	// Ensure .editorconfig exists (minimal sane defaults)
	editorconfigPath := filepath.Join(repoDir, ".editorconfig")
	plan.Actions = append(plan.Actions, actions.WriteFileAction{
		ActionID: "repo.write.editorconfig",
		Path:     editorconfigPath,
		Data: []byte(`root = true

[*]
charset = utf-8
end_of_line = lf
insert_final_newline = true
trim_trailing_whitespace = true
indent_style = space
indent_size = 2

[*.md]
trim_trailing_whitespace = false
`),
		Perm:   0o644,
		Domain: "repo",
	})

	// Ensure a devkit manifest exists for future policy controls
	manifestPath := filepath.Join(repoDir, ".devkit", "devkit.json")
	plan.Actions = append(plan.Actions, actions.MergeJSONFileAction{
		ActionID: "repo.merge.devkit_manifest",
		Path:     manifestPath,
		PatchBytes: []byte(`{
  "version": "0.2",
  "rules": { "sourceDir": "rules-src", "outputDir": ".cursor/rules" },
  "governance": {
    "template": "governance-lite",
    "mergePolicies": {
      "*.json": "json-merge",
      "*.yml": "yaml-merge",
      "*.yaml": "yaml-merge",
      "README.md": "append-block",
      "default": "write-if-missing"
    }
  }
}`),
		Perm:   0o644,
		Domain: "repo",
	})

	// Optional: create rules-src with starter files if missing
	plan.Actions = append(plan.Actions, actions.WriteFileAction{
		ActionID: "repo.rules_src.starter",
		Path:     filepath.Join(repoDir, "rules-src", "general.md"),
		Data: []byte(`# General rules

- Prefer small, verifiable changes.
- Keep diffs readable.
- When unsure, add tests or a minimal reproduction.
`),
		Perm:   0o644,
		Domain: "repo",
	})

	return plan, nil
}

func PlanScan(in Input) (core.Plan, error) {
	// scan is a plan with only "check" actions (implemented as write actions but no apply performed by CLI)
	return PlanDoctor(in)
}

func Verify(in Input) (bool, string, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return false, "", err
	}
	repoDir, err := filepath.Abs(in.RepoDir)
	if err != nil {
		return false, "", err
	}

	type check struct {
		name string
		path string
	}
	checks := []check{
		{"editorconfig", filepath.Join(repoDir, ".editorconfig")},
		{"devkit manifest", filepath.Join(repoDir, ".devkit", "devkit.json")},
		{"cursor rules dir", filepath.Join(repoDir, ".cursor", "rules")},
	}

	missing := []string{}
	for _, c := range checks {
		if _, err := os.Stat(c.path); err != nil {
			if os.IsNotExist(err) {
				missing = append(missing, c.name)
				continue
			}
			return false, "", err
		}
	}

	if len(missing) > 0 {
		return false, fmt.Sprintf("missing: %s", strings.Join(missing, ", ")), nil
	}

	// Avoid config drift: ensure Cursor and VS Code don't fight over formatters.
	okFmt, reportFmt, err := checkFormatterConflicts(repoDir)
	if err != nil {
		return false, "", err
	}
	if !okFmt {
		return false, reportFmt, nil
	}

	return true, "ok", nil
}
