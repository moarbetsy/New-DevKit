package actions

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/moarbetsy/devkit/internal/core"
)

// InstallPackageAction installs or upgrades a package using a provider (winget|brew|apt).
//
// Modes:
//   - ensure (default): install if missing; if Version is set and differs, attempt to move to that version; otherwise skip
//   - latest: install if missing; otherwise upgrade to latest available
//
// Rollback is intentionally not supported (we do not attempt uninstall automatically).
type InstallPackageAction struct {
	ActionID string
	Domain   string

	Provider  string // winget|brew|apt
	PackageID string // provider package identifier
	Version   string // optional desired version (required for team/ci in devkit policy)
	Mode      string // ensure|latest (default: ensure)

	// Extra args for provider command (rare)
	ExtraArgs []string
}

func (a InstallPackageAction) ID() string     { return a.ActionID }
func (a InstallPackageAction) Kind() string   { return "pkg.install" }
func (a InstallPackageAction) Target() string { return fmt.Sprintf("%s:%s", a.Provider, a.PackageID) }
func (a InstallPackageAction) Describe() string {
	return fmt.Sprintf("toolchain %s %s", a.Provider, a.PackageID)
}

func normalizeMode(mode string) string {
	m := strings.ToLower(strings.TrimSpace(mode))
	if m == "" {
		return "ensure"
	}
	return m
}

func (a InstallPackageAction) Check() (bool, string, error) {
	mode := normalizeMode(a.Mode)

	switch strings.ToLower(a.Provider) {
	case "winget":
		installed, instVer, err := wingetIsInstalled(a.PackageID)
		if err != nil {
			return true, "winget status unknown; will attempt ensure", nil
		}
		if !installed {
			return true, "not installed", nil
		}
		if mode == "latest" && strings.TrimSpace(a.Version) == "" {
			return true, fmt.Sprintf("installed (%s); ensure latest", instVer), nil
		}
		if strings.TrimSpace(a.Version) != "" && instVer != "" && instVer != a.Version {
			return true, fmt.Sprintf("installed version %s differs from desired %s", instVer, a.Version), nil
		}
		return false, fmt.Sprintf("already installed (%s)", instVer), nil

	case "brew":
		installed, instVer, err := brewIsInstalled(a.PackageID)
		if err != nil {
			return true, "brew status unknown; will attempt ensure", nil
		}
		if !installed {
			return true, "not installed", nil
		}
		if mode == "latest" && strings.TrimSpace(a.Version) == "" {
			return true, fmt.Sprintf("installed (%s); ensure latest", instVer), nil
		}
		// brew doesn't support "install version via flag"; version pinning should be via formula name (e.g. go@1.22)
		if strings.TrimSpace(a.Version) != "" && instVer != "" && !strings.Contains(instVer, a.Version) {
			return true, fmt.Sprintf("installed version %s differs from desired %s (will upgrade)", instVer, a.Version), nil
		}
		return false, fmt.Sprintf("already installed (%s)", instVer), nil

	case "apt":
		installed, instVer, err := aptIsInstalled(a.PackageID)
		if err != nil {
			return true, "apt status unknown; will attempt ensure", nil
		}
		if !installed {
			return true, "not installed", nil
		}
		if mode == "latest" && strings.TrimSpace(a.Version) == "" {
			return true, fmt.Sprintf("installed (%s); ensure latest", instVer), nil
		}
		if strings.TrimSpace(a.Version) != "" && instVer != "" && instVer != a.Version {
			return true, fmt.Sprintf("installed version %s differs from desired %s", instVer, a.Version), nil
		}
		return false, fmt.Sprintf("already installed (%s)", instVer), nil

	default:
		return false, "", fmt.Errorf("unsupported provider: %s", a.Provider)
	}
}

func (a InstallPackageAction) Apply() (core.ActionRecord, error) {
	mode := normalizeMode(a.Mode)

	installed := false
	beforeVer := ""

	switch strings.ToLower(a.Provider) {
	case "winget":
		ok, v, _ := wingetIsInstalled(a.PackageID)
		installed = ok
		beforeVer = v
	case "brew":
		ok, v, _ := brewIsInstalled(a.PackageID)
		installed = ok
		beforeVer = v
	case "apt":
		ok, v, _ := aptIsInstalled(a.PackageID)
		installed = ok
		beforeVer = v
	}

	prog, args, op, err := ensureCommand(a.Provider, a.PackageID, a.Version, mode, installed, a.ExtraArgs)
	if err != nil {
		return core.ActionRecord{}, err
	}

	cmd := exec.Command(prog, args...)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	start := time.Now()
	runErr := cmd.Run()
	dur := time.Since(start)

	meta := map[string]string{
		"provider":        strings.ToLower(a.Provider),
		"id":              a.PackageID,
		"mode":            mode,
		"operation":       op, // install|upgrade
		"desired_version": a.Version,
		"before_version":  beforeVer,
		"program":         prog,
		"args":            strings.Join(args, "\u0000"),
		"duration":        dur.String(),
		"os":              runtime.GOOS,
	}

	stdout := truncate(out.String(), 4000)
	stderr := truncate(errOut.String(), 4000)
	if stdout != "" {
		meta["stdout"] = stdout
	}
	if stderr != "" {
		meta["stderr"] = stderr
	}

	rec := core.ActionRecord{
		Domain:   a.Domain,
		ActionID: a.ActionID,
		Kind:     a.Kind(),
		Target:   a.Target(),
		Meta:     meta,
	}

	if runErr != nil {
		return rec, errors.New("install/upgrade failed: " + runErr.Error() + "\n" + stderr)
	}

	afterVer := ""
	switch strings.ToLower(a.Provider) {
	case "winget":
		_, v, _ := wingetIsInstalled(a.PackageID)
		afterVer = v
	case "brew":
		_, v, _ := brewIsInstalled(a.PackageID)
		afterVer = v
	case "apt":
		_, v, _ := aptIsInstalled(a.PackageID)
		afterVer = v
	}
	if afterVer != "" {
		rec.Meta["after_version"] = afterVer
	}

	return rec, nil
}

func (a InstallPackageAction) Rollback(rec core.ActionRecord) error {
	// Intentionally no-op: uninstall is risky and varies by provider.
	return nil
}

func filterWingetInstallExtras(extra []string) []string {
	// winget --uninstall-previous applies to upgrade, not install
	out := []string{}
	for i := 0; i < len(extra); i++ {
		if extra[i] == "--uninstall-previous" {
			continue
		}
		out = append(out, extra[i])
	}
	return out
}

func ensureCommand(provider, id, version, mode string, installed bool, extra []string) (string, []string, string, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	mode = normalizeMode(mode)

	switch provider {
	case "winget":
		// References:
		// - upgrade supports --id and --version and --exact and --silent and --disable-interactivity
		// - install supports --id and --version and --exact and --silent
		base := []string{
			"--id", id,
			"--accept-package-agreements",
			"--accept-source-agreements",
			"--silent",
			"--disable-interactivity",
		}

		if !installed {
			args := append([]string{"install"}, base...)
			if version != "" {
				args = append(args, "--version", version, "--exact")
			}
			args = append(args, filterWingetInstallExtras(extra)...)
			return "winget", args, "install", nil
		}

		// installed
		if mode == "ensure" && version == "" {
			// shouldn't be called in normal flow (Check should skip), but keep safe.
			return "winget", append([]string{"upgrade"}, base...), "upgrade", nil
		}

		args := append([]string{"upgrade"}, base...)
		if version != "" {
			args = append(args, "--version", version, "--exact")
		}
		args = append(args, extra...)
		return "winget", args, "upgrade", nil

	case "brew":
		if !installed {
			args := []string{"install", id}
			args = append(args, extra...)
			return "brew", args, "install", nil
		}
		// If mode=latest or a "version" was specified, we interpret that as "ensure newer" (brew controls versions).
		args := []string{"upgrade", id}
		args = append(args, extra...)
		return "brew", args, "upgrade", nil

	case "apt":
		pkg := id
		if version != "" {
			pkg = fmt.Sprintf("%s=%s", id, version)
		}
		args := []string{"install", "-y", pkg}
		args = append(args, extra...)
		return "apt-get", args, "install", nil

	default:
		return "", nil, "", fmt.Errorf("unsupported provider: %s", provider)
	}
}

// --- Provider status checks ---

func wingetIsInstalled(id string) (bool, string, error) {
	// winget list --id <id>
	cmd := exec.Command("winget", "list", "--id", id)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()

	// winget sometimes returns non-zero for "not found" or errors; parse output either way.
	text := out.String() + "\n" + errOut.String()
	lower := strings.ToLower(text)

	if strings.Contains(lower, "no installed package found") || strings.Contains(lower, "no package found") {
		return false, "", nil
	}
	// Heuristic: if output contains the id, consider installed.
	if strings.Contains(lower, strings.ToLower(id)) {
		// attempt to pick a version from the last column by splitting lines
		lines := strings.Split(text, "\n")
		for _, ln := range lines {
			if strings.Contains(strings.ToLower(ln), strings.ToLower(id)) {
				fields := strings.Fields(ln)
				if len(fields) >= 2 {
					ver := fields[len(fields)-1]
					return true, ver, nil
				}
				return true, "", nil
			}
		}
		return true, "", nil
	}

	// If command succeeded but we didn't match text, treat as not installed.
	if err == nil {
		return false, "", nil
	}

	return false, "", fmt.Errorf("winget status error: %v", err)
}

func brewIsInstalled(formula string) (bool, string, error) {
	// brew list --versions <formula>
	cmd := exec.Command("brew", "list", "--versions", formula)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	if err != nil {
		return false, "", nil
	}
	text := strings.TrimSpace(out.String())
	if text == "" {
		return false, "", nil
	}
	// output: "<name> <version> [<version>...]"
	parts := strings.Fields(text)
	if len(parts) >= 2 {
		return true, strings.Join(parts[1:], " "), nil
	}
	return true, "", nil
}

func aptIsInstalled(pkg string) (bool, string, error) {
	// dpkg-query -W -f='${Status} ${Version}\n' <pkg>
	cmd := exec.Command("dpkg-query", "-W", "-f=${Status} ${Version}\n", pkg)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	if err != nil {
		return false, "", nil
	}
	text := strings.TrimSpace(out.String())
	lower := strings.ToLower(text)
	if strings.Contains(lower, "install ok installed") {
		fields := strings.Fields(text)
		if len(fields) >= 1 {
			ver := fields[len(fields)-1]
			return true, ver, nil
		}
		return true, "", nil
	}
	return false, "", nil
}
