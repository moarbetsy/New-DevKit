package machine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/core/actions"
)

type Input struct {
	RepoDir  string
	Profile  string
	Scope    string
	Platform core.Platform
}

func PlanBootstrap(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	return planMachine(in, true)
}

func PlanSetup(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	return planMachine(in, false)
}

func planMachine(in Input, isBootstrap bool) (core.Plan, error) {
	// v0: safe and minimal. We will:
	//   - ensure Cursor settings include a few sensible defaults (merged JSON)
	//   - ensure ~/.cursor/rules exists (global rules dir)
	//   - write a devkit marker file with timestamp
	plan := core.Plan{
		Domain:  "machine",
		Actions: []core.Action{},
		Meta: map[string]string{
			"profile": in.Profile,
			"os":      in.Platform.OS,
		},
	}

	home, err := core.HomeDir()
	if err != nil {
		return core.Plan{}, err
	}

	// Ensure global Cursor rules dir exists (Cursor convention used by your repos)
	globalRulesDir := filepath.Join(home, ".cursor", "rules")
	plan.Actions = append(plan.Actions, mkdirAction("machine.mkdir.global_rules", globalRulesDir))

	// Merge Cursor user settings (path is variable; allow override)
	cursorSettingsPath := cursorSettingsFile(in.Platform)
	if env := os.Getenv("DEVKIT_CURSOR_SETTINGS"); env != "" {
		cursorSettingsPath = env
	}

	patch := defaultCursorSettingsPatch(in.Profile)
	patchB, _ := json.MarshalIndent(patch, "", "  ")
	plan.Actions = append(plan.Actions, actions.MergeJSONFileAction{
		ActionID:   "machine.cursor_settings.merge",
		Path:       cursorSettingsPath,
		PatchBytes: patchB,
		Perm:       0o644,
		Domain:     "machine",
	})

	marker := []byte(fmt.Sprintf("devkit machine setup (%s)\n", core.NowUTC()))
	plan.Actions = append(plan.Actions, actions.WriteFileAction{
		ActionID: "machine.marker",
		Path:     filepath.Join(home, ".devkit", "machine.last"),
		Data:     marker,
		Perm:     0o644,
		Domain:   "machine",
	})

	_ = isBootstrap // reserved for future (install toolchains)
	return plan, nil
}

func cursorSettingsFile(p core.Platform) string {
	home, _ := core.HomeDir()
	switch p.OS {
	case "windows":
		// Common path: %APPDATA%\Cursor\User\settings.json
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			return filepath.Join(appdata, "Cursor", "User", "settings.json")
		}
		// fallback
		return filepath.Join(home, "AppData", "Roaming", "Cursor", "User", "settings.json")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Cursor", "User", "settings.json")
	default:
		// linux: ~/.config/Cursor/User/settings.json
		return filepath.Join(home, ".config", "Cursor", "User", "settings.json")
	}
}

func defaultCursorSettingsPatch(profile string) map[string]any {
	// Keep this conservative; don't fight user prefs.
	// These are intentionally mild "quality of life" defaults.
	return map[string]any{
		"editor.formatOnSave":          true,
		"files.trimTrailingWhitespace": true,
		"files.insertFinalNewline":     true,
		"editor.codeActionsOnSave": map[string]any{
			"source.organizeImports": true,
		},
		// Cursor-specific settings vary over time; keep minimal.
		// Add more once verified, gated behind profile/team policies.
	}
}

// mkdir action is a minimal dir-create action implemented via file.write to a sentinel.
func mkdirAction(id, dir string) core.Action {
	// Create a .keep file to force directory creation safely.
	return actions.WriteFileAction{
		ActionID: id,
		Path:     filepath.Join(dir, ".keep"),
		Data:     []byte(""),
		Perm:     0o644,
		Domain:   "machine",
	}
}
