package machine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/core/actions"
)

// ToolchainConfig is the structure of .devkit/toolchain.json.
type ToolchainConfig struct {
	Team map[string][]string `json:"team"` // provider -> ["pkg@ver", "pkg"]
	CI   map[string][]string `json:"ci"`
}

// LoadToolchainConfig loads .devkit/toolchain.json from repoDir.
// Returns nil if file is missing or invalid (no error).
func LoadToolchainConfig(repoDir string) (*ToolchainConfig, error) {
	p := filepath.Join(repoDir, ".devkit", "toolchain.json")
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var cfg ToolchainConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse toolchain.json: %w", err)
	}
	return &cfg, nil
}

// PlanInstall builds a plan of install actions from toolchain config for the given profile.
func PlanInstall(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	repoDir, err := filepath.Abs(in.RepoDir)
	if err != nil {
		return core.Plan{}, err
	}

	cfg, err := LoadToolchainConfig(repoDir)
	if err != nil {
		return core.Plan{}, err
	}
	if cfg == nil {
		return core.Plan{
			Domain:  "machine",
			Actions: []core.Action{},
			Meta:    map[string]string{"profile": in.Profile, "reason": "no toolchain.json"},
		}, nil
	}

	var pkgs map[string][]string
	switch in.Profile {
	case "team":
		pkgs = cfg.Team
	case "ci":
		pkgs = cfg.CI
	default:
		// workstation: no installs from toolchain
		return core.Plan{
			Domain:  "machine",
			Actions: []core.Action{},
			Meta:    map[string]string{"profile": in.Profile, "reason": "install only for profile team|ci"},
		}, nil
	}
	if pkgs == nil {
		return core.Plan{
			Domain:  "machine",
			Actions: []core.Action{},
			Meta:    map[string]string{"profile": in.Profile},
		}, nil
	}

	plan := core.Plan{
		Domain:  "machine",
		Actions: []core.Action{},
		Meta:    map[string]string{"profile": in.Profile, "repo": repoDir},
	}

	validProviders := map[string]bool{"winget": true, "brew": true, "apt": true}
	actionID := 0
	for provider, list := range pkgs {
		if !validProviders[provider] {
			continue
		}
		for _, spec := range list {
			spec = strings.TrimSpace(spec)
			if spec == "" {
				continue
			}
			pkg, version := parsePackageSpec(spec)
			actionID++
			plan.Actions = append(plan.Actions, actions.InstallPackageAction{
				ActionID:  fmt.Sprintf("machine.install.%d", actionID),
				Provider:  actions.Provider(provider),
				PackageID: pkg,
				Version:   version,
				Profile:   in.Profile,
				Domain:    "machine",
			})
		}
	}

	return plan, nil
}

func parsePackageSpec(spec string) (pkg, version string) {
	if i := strings.LastIndex(spec, "@"); i >= 0 {
		return spec[:i], spec[i+1:]
	}
	return spec, ""
}
