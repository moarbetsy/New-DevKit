package actions

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
)

// MergeYAMLFileAction merges PatchBytes into an existing YAML file.
// Preferred implementation uses `yq eval-all --inplace` (mikefarah/yq v4).
//
// If yq is not present, it falls back to AppendBlockAction with hash markers.
// This fallback does NOT produce a semantic YAML merge; it's a safe, idempotent "include" block.
// Install yq to enable true merging.
type MergeYAMLFileAction struct {
	ActionID   string
	Path       string
	PatchBytes []byte
	Perm       os.FileMode
	Domain     string

	// MergeExpr defaults to: select(fileIndex == 0) * select(fileIndex == 1)
	MergeExpr string
}

func (a MergeYAMLFileAction) ID() string       { return a.ActionID }
func (a MergeYAMLFileAction) Kind() string     { return "file.merge_yaml" }
func (a MergeYAMLFileAction) Target() string   { return a.Path }
func (a MergeYAMLFileAction) Describe() string { return "merge YAML " + a.Path }

func (a MergeYAMLFileAction) Check() (bool, string, error) {
	curB, err := os.ReadFile(a.Path)
	if errors.Is(err, os.ErrNotExist) {
		return true, "file does not exist; will create", nil
	}
	if err != nil {
		return false, "", err
	}

	if !hasYQ() {
		// fallback: append-block markers
		blk := AppendBlockAction{
			ActionID:    a.ActionID + ".fallback",
			Path:        a.Path,
			BlockName:   "yaml-merge-fallback",
			BlockBytes:  a.PatchBytes,
			MarkerStyle: "hash",
			Perm:        a.Perm,
			Domain:      a.Domain,
		}
		need, _, err := blk.Check()
		if err != nil {
			return false, "", err
		}
		if need {
			return true, "yq not found; will append safe block", nil
		}
		return false, "yq not found; block already present", nil
	}

	merged, err := mergeWithYQ(a.Path, a.PatchBytes, a.MergeExpr, false)
	if err != nil {
		return false, "", err
	}
	if sha256hex(curB) == sha256hex(merged) {
		return false, "already includes patch", nil
	}
	return true, "will merge patch", nil
}

func (a MergeYAMLFileAction) Apply() (core.ActionRecord, error) {
	beforeHash, _ := core.FileSHA256(a.Path)

	backupPath := ""
	if beforeHash != "" {
		backupPath = backupFor(a.Domain, a.Path)
		if err := core.EnsureDir(filepath.Dir(backupPath)); err != nil {
			return core.ActionRecord{}, err
		}
		if err := core.CopyFile(a.Path, backupPath, 0o644); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return core.ActionRecord{}, err
			}
			backupPath = ""
		}
	}

	// If missing, write patch directly (no merge required).
	if beforeHash == "" {
		if err := core.WriteFileAtomic(a.Path, a.PatchBytes, a.Perm); err != nil {
			return core.ActionRecord{}, err
		}
		afterHash, _ := core.FileSHA256(a.Path)
		return core.ActionRecord{
			Domain:     a.Domain,
			ActionID:   a.ActionID,
			Kind:       a.Kind(),
			Target:     a.Path,
			BeforeHash: beforeHash,
			AfterHash:  afterHash,
			BackupPath: backupPath,
			Meta: map[string]string{
				"mode": "create",
			},
		}, nil
	}

	if !hasYQ() {
		// fallback: append block
		blk := AppendBlockAction{
			ActionID:    a.ActionID + ".fallback",
			Path:        a.Path,
			BlockName:   "yaml-merge-fallback",
			BlockBytes:  a.PatchBytes,
			MarkerStyle: "hash",
			Perm:        a.Perm,
			Domain:      a.Domain,
		}
		rec, err := blk.Apply()
		if err != nil {
			return core.ActionRecord{}, err
		}
		rec.Kind = a.Kind()
		if rec.Meta == nil {
			rec.Meta = map[string]string{}
		}
		rec.Meta["fallback"] = "append-block"
		rec.Meta["fallback_reason"] = "yq_not_found"
		return rec, nil
	}

	// True merge with yq (in-place)
	_, err := mergeWithYQ(a.Path, a.PatchBytes, a.MergeExpr, true)
	if err != nil {
		return core.ActionRecord{}, err
	}
	afterHash, _ := core.FileSHA256(a.Path)
	rec := core.ActionRecord{
		Domain:     a.Domain,
		ActionID:   a.ActionID,
		Kind:       a.Kind(),
		Target:     a.Path,
		BeforeHash: beforeHash,
		AfterHash:  afterHash,
		BackupPath: backupPath,
		Meta: map[string]string{
			"engine": "yq",
		},
	}
	return rec, nil
}

func (a MergeYAMLFileAction) Rollback(rec core.ActionRecord) error {
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return core.CopyFile(rec.BackupPath, rec.Target, a.Perm)
}

func hasYQ() bool {
	_, err := exec.LookPath("yq")
	return err == nil
}

func mergeWithYQ(targetPath string, patch []byte, expr string, inplace bool) ([]byte, error) {
	if strings.TrimSpace(expr) == "" {
		expr = "select(fileIndex == 0) * select(fileIndex == 1)"
	}

	tmpDir := os.TempDir()
	fname := "devkit_patch_" + sanitizeForFilename(core.NowUTC()) + ".yml"
	tmp := filepath.Join(tmpDir, fname)

	if err := os.WriteFile(tmp, patch, 0o644); err != nil {
		return nil, err
	}
	defer os.Remove(tmp)

	args := []string{"eval-all"}
	if inplace {
		args = append(args, "--inplace")
	}
	args = append(args, expr, targetPath, tmp)

	cmd := exec.Command("yq", args...)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("yq merge failed: %v: %s", err, strings.TrimSpace(errOut.String()))
	}

	if inplace {
		mergedB, err := os.ReadFile(targetPath)
		if err != nil {
			return nil, err
		}
		return mergedB, nil
	}

	return out.Bytes(), nil
}


func sanitizeForFilename(s string) string {
	// avoid characters that are unfriendly on Windows / cross-platform.
	repl := strings.NewReplacer(
		":", "_",
		"/", "_",
		"\\", "_",
		" ", "_",
		"+", "_",
	)
	return repl.Replace(s)
}
