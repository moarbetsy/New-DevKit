package repo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
  "version": "0.1",
  "rules": { "sourceDir": "rules-src", "outputDir": ".cursor/rules" },
  "governance": { "template": "governance-lite" }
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

	// One formatter per extension: check editor settings
	formatterViolations := verifyOneFormatterPerExtension(repoDir)
	if len(formatterViolations) > 0 {
		return false, fmt.Sprintf("formatter: %s", strings.Join(formatterViolations, "; ")), nil
	}

	return true, "ok", nil
}

// verifyOneFormatterPerExtension checks repo .vscode/settings.json (and Cursor user settings if present)
// and reports violations: per-language keys like "[go]" must have at most one editor.defaultFormatter (string).
var langKeyRe = regexp.MustCompile(`^\[.+\]$`)

func verifyOneFormatterPerExtension(repoDir string) []string {
	var violations []string

	paths := []string{
		filepath.Join(repoDir, ".vscode", "settings.json"),
	}
	if p := cursorSettingsPath(); p != "" {
		paths = append(paths, p)
	}

	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			continue
		}
		for k, v := range m {
			if !langKeyRe.MatchString(k) {
				continue
			}
			obj, ok := v.(map[string]any)
			if !ok {
				continue
			}
			df := obj["editor.defaultFormatter"]
			if df == nil {
				continue
			}
			switch t := df.(type) {
			case string:
				if t == "" {
					violations = append(violations, k+" has empty defaultFormatter")
				}
			case []any:
				if len(t) > 1 {
					violations = append(violations, k+" has multiple formatters")
				}
			default:
				violations = append(violations, k+" defaultFormatter is not a single string")
			}
		}
		// Top-level editor.defaultFormatter: must be single string if present
		if ed, ok := m["editor.defaultFormatter"]; ok {
			switch t := ed.(type) {
			case string:
				// ok
			case []any:
				if len(t) > 1 {
					violations = append(violations, "editor.defaultFormatter has multiple formatters")
				}
			default:
				violations = append(violations, "editor.defaultFormatter is not a single string")
			}
		}
	}
	return violations
}

func cursorSettingsPath() string {
	home, err := core.HomeDir()
	if err != nil {
		return ""
	}
	if os.Getenv("DEVKIT_CURSOR_SETTINGS") != "" {
		return os.Getenv("DEVKIT_CURSOR_SETTINGS")
	}
	switch core.DetectPlatform().OS {
	case "windows":
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			return filepath.Join(appdata, "Cursor", "User", "settings.json")
		}
		return filepath.Join(home, "AppData", "Roaming", "Cursor", "User", "settings.json")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Cursor", "User", "settings.json")
	default:
		return filepath.Join(home, ".config", "Cursor", "User", "settings.json")
	}
}
