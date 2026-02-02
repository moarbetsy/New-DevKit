package actions

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
)

// Provider is the package provider: winget, brew, or apt.
type Provider string

const (
	ProviderWinget Provider = "winget"
	ProviderBrew  Provider = "brew"
	ProviderApt   Provider = "apt"
)

// InstallPackageAction installs a package via winget, brew, or apt.
// Apply only runs when DEVKIT_ALLOW_INSTALL=1 (safety gate).
type InstallPackageAction struct {
	ActionID   string
	Provider   Provider
	PackageID  string // e.g. GoLang.Go or go@1.21
	Version    string // optional; empty means latest
	Profile string // team | ci
	Domain  string
}

func (a InstallPackageAction) ID() string   { return a.ActionID }
func (a InstallPackageAction) Kind() string { return "install.package" }
func (a InstallPackageAction) Target() string {
	if a.Version != "" {
		return string(a.Provider) + ":" + a.PackageID + "@" + a.Version
	}
	return string(a.Provider) + ":" + a.PackageID
}

func (a InstallPackageAction) Describe() string {
	return "install " + a.Target()
}

func (a InstallPackageAction) Check() (bool, string, error) {
	// Optional: run provider list and return false if already installed.
	// For simplicity we always return "would install" and let Apply be idempotent.
	return true, "would install", nil
}

func (a InstallPackageAction) Apply() (core.ActionRecord, error) {
	rec := core.ActionRecord{
		ActionID: a.ActionID,
		Kind:     a.Kind(),
		Target:   a.Target(),
		Meta:     map[string]string{"provider": string(a.Provider), "package": a.PackageID, "version": a.Version},
	}
	if os.Getenv("DEVKIT_ALLOW_INSTALL") != "1" {
		return rec, fmt.Errorf("install skipped: set DEVKIT_ALLOW_INSTALL=1 to allow package installs")
	}

	cmd, err := a.buildCommand()
	if err != nil {
		return rec, err
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return rec, fmt.Errorf("run %s: %w", strings.Join(cmd.Args, " "), err)
	}
	return rec, nil
}

func (a InstallPackageAction) buildCommand() (*exec.Cmd, error) {
	switch a.Provider {
	case ProviderWinget:
		args := []string{"install", "--id", a.PackageID, "--accept-package-agreements", "--accept-source-agreements"}
		if a.Version != "" {
			args = append(args, "--version", a.Version)
		}
		return exec.Command("winget", args...), nil
	case ProviderBrew:
		pkg := a.PackageID
		if a.Version != "" {
			pkg = pkg + "@" + a.Version
		}
		return exec.Command("brew", "install", pkg), nil
	case ProviderApt:
		// apt: package id is the apt package name; version pinned via apt-get install pkg=version
		pkg := a.PackageID
		if a.Version != "" {
			pkg = pkg + "=" + a.Version
		}
		return exec.Command("apt-get", "install", "-y", pkg), nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", a.Provider)
	}
}

// Rollback is a no-op; uninstall is manual or can be added later.
func (a InstallPackageAction) Rollback(rec core.ActionRecord) error {
	return nil
}
