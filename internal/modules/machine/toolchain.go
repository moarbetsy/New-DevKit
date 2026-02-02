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

type ToolchainPackage struct {
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

type WingetOptions struct {
	UninstallPrevious bool   `json:"uninstall_previous,omitempty"`
	Source            string `json:"source,omitempty"` // optional winget source name
	Scope             string `json:"scope,omitempty"`  // optional: user|machine
}

type ToolchainConfig struct {
	Provider string             `json:"provider"`       // winget|brew|apt
	Mode     string             `json:"mode,omitempty"` // ensure|latest (default: ensure)
	Winget   WingetOptions      `json:"winget,omitempty"`
	Packages []ToolchainPackage `json:"packages"`
}

func PlanToolchainInstall(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	repoDir, err := filepath.Abs(in.RepoDir)
	if err != nil {
		return core.Plan{}, err
	}

	cfg, cfgPath, err := loadToolchainConfig(repoDir)
	if err != nil {
		return core.Plan{}, err
	}
	if strings.TrimSpace(cfg.Provider) == "" {
		return core.Plan{}, fmt.Errorf("toolchain provider missing (set provider in %s)", cfgPath)
	}
	if len(cfg.Packages) == 0 {
		return core.Plan{}, fmt.Errorf("no packages defined in %s", cfgPath)
	}

	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider != "winget" && provider != "brew" && provider != "apt" {
		return core.Plan{}, fmt.Errorf("unsupported provider: %q (use winget|brew|apt)", cfg.Provider)
	}

	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = "ensure"
	}
	if mode != "ensure" && mode != "latest" {
		return core.Plan{}, fmt.Errorf("unsupported toolchain mode: %q (use ensure|latest)", cfg.Mode)
	}

	wingetExtra := []string{}
	if provider == "winget" {
		if cfg.Winget.UninstallPrevious {
			wingetExtra = append(wingetExtra, "--uninstall-previous")
		}
		if strings.TrimSpace(cfg.Winget.Source) != "" {
			wingetExtra = append(wingetExtra, "--source", strings.TrimSpace(cfg.Winget.Source))
		}
		if strings.TrimSpace(cfg.Winget.Scope) != "" {
			s := strings.ToLower(strings.TrimSpace(cfg.Winget.Scope))
			if s != "user" && s != "machine" {
				return core.Plan{}, fmt.Errorf("unsupported winget scope: %q (use user|machine)", cfg.Winget.Scope)
			}
			wingetExtra = append(wingetExtra, "--scope", s)
		}
	}

	// Profile rules
	if in.Profile == "team" || in.Profile == "ci" {
		for _, p := range cfg.Packages {
			if strings.TrimSpace(p.ID) == "" {
				continue
			}
			if strings.TrimSpace(p.Version) == "" {
				return core.Plan{}, fmt.Errorf("profile %q requires version pinning for package %q", in.Profile, p.ID)
			}
		}
	}

	plan := core.Plan{
		Domain:  "machine",
		Actions: []core.Action{},
		Meta: map[string]string{
			"repo":       repoDir,
			"profile":    in.Profile,
			"toolchain":  "install",
			"provider":   provider,
			"mode":       mode,
			"configPath": cfgPath,
		},
	}
	if provider == "winget" {
		plan.Meta["winget_uninstall_previous"] = fmt.Sprintf("%v", cfg.Winget.UninstallPrevious)
		if strings.TrimSpace(cfg.Winget.Source) != "" {
			plan.Meta["winget_source"] = strings.TrimSpace(cfg.Winget.Source)
		}
		if strings.TrimSpace(cfg.Winget.Scope) != "" {
			plan.Meta["winget_scope"] = strings.ToLower(strings.TrimSpace(cfg.Winget.Scope))
		}
	}

	for _, p := range cfg.Packages {
		pid := strings.TrimSpace(p.ID)
		if pid == "" {
			continue
		}
		ver := strings.TrimSpace(p.Version)

		plan.Actions = append(plan.Actions, actions.InstallPackageAction{
			ActionID:  "machine.toolchain." + provider + "." + sanitizeID(pid),
			Domain:    "machine",
			Provider:  provider,
			PackageID: pid,
			Version:   ver,
			Mode:      mode,
			ExtraArgs: nil,
		})
	}

	return plan, nil
}

func loadToolchainConfig(repoDir string) (ToolchainConfig, string, error) {
	p1 := filepath.Join(repoDir, ".devkit", "toolchain.json")
	if b, err := os.ReadFile(p1); err == nil {
		var cfg ToolchainConfig
		if err := json.Unmarshal(b, &cfg); err != nil {
			return ToolchainConfig{}, p1, err
		}
		return cfg, p1, nil
	}

	p2 := filepath.Join(repoDir, ".devkit", "devkit.json")
	if b, err := os.ReadFile(p2); err == nil {
		var raw map[string]any
		if err := json.Unmarshal(b, &raw); err != nil {
			return ToolchainConfig{}, p2, err
		}
		if tc, ok := raw["toolchain"]; ok {
			tcB, _ := json.Marshal(tc)
			var cfg ToolchainConfig
			if err := json.Unmarshal(tcB, &cfg); err != nil {
				return ToolchainConfig{}, p2, err
			}
			return cfg, p2, nil
		}
		return ToolchainConfig{}, p2, fmt.Errorf("no toolchain section in %s (create .devkit/toolchain.json)", p2)
	}

	return ToolchainConfig{}, p1, fmt.Errorf("missing toolchain config. Create %s", p1)
}

func sanitizeID(s string) string {
	s = strings.ToLower(s)
	repl := strings.NewReplacer(" ", "_", ".", "_", "-", "_", "/", "_", "\\", "_", ":", "_")
	return repl.Replace(s)
}
