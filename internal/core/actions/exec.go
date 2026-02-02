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

// ExecAction runs a command (e.g. winget/brew/apt) as part of a plan.
// Rollback is not supported (best-effort no-op with warning), but action is recorded.
type ExecAction struct {
	ActionID string
	Domain   string

	Program string
	Args    []string
	Dir     string            // optional working dir
	Env     map[string]string // optional extra env

	// If true, the action is considered needed if the program exists; it always runs on apply.
	AlwaysRun bool
}

func (a ExecAction) ID() string       { return a.ActionID }
func (a ExecAction) Kind() string     { return "cmd.exec" }
func (a ExecAction) Target() string   { return a.Program + " " + strings.Join(a.Args, " ") }
func (a ExecAction) Describe() string { return "exec " + a.Program }

func (a ExecAction) Check() (bool, string, error) {
	_, err := exec.LookPath(a.Program)
	if err != nil {
		return false, "", fmt.Errorf("command not found on PATH: %s", a.Program)
	}
	// We do not attempt to detect whether the package is already installed in v0.
	// The provider tooling typically handles idempotency (or fails gracefully).
	if a.AlwaysRun {
		return true, "will run command (always-run)", nil
	}
	return true, "will run command", nil
}

func (a ExecAction) Apply() (core.ActionRecord, error) {
	cmd := exec.Command(a.Program, a.Args...)
	if a.Dir != "" {
		cmd.Dir = a.Dir
	}

	// env passthrough
	if len(a.Env) > 0 {
		env := make([]string, 0, len(a.Env))
		for k, v := range a.Env {
			env = append(env, k+"="+v)
		}
		cmd.Env = append(cmd.Env, env...)
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start)

	// store limited output in meta (avoid huge state files)
	meta := map[string]string{
		"program":  a.Program,
		"args":     strings.Join(a.Args, "\u0000"),
		"duration": dur.String(),
		"os":       runtime.GOOS,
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

	if err != nil {
		// Keep record, but return error
		return rec, errors.New("command failed: " + err.Error() + "\n" + stderr)
	}
	return rec, nil
}

func (a ExecAction) Rollback(rec core.ActionRecord) error {
	// Not supported. Providers may have uninstall, but it's risky to automate.
	return nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n...<truncated>"
}
