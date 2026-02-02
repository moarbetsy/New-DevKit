package actions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/moarbetsy/devkit/internal/core"
)

type MergeJSONFileAction struct {
	ActionID   string
	Path       string
	PatchBytes []byte
	Perm       os.FileMode
	Domain     string
}

func (a MergeJSONFileAction) ID() string       { return a.ActionID }
func (a MergeJSONFileAction) Kind() string     { return "file.merge_json" }
func (a MergeJSONFileAction) Target() string   { return a.Path }
func (a MergeJSONFileAction) Describe() string { return "merge JSON " + a.Path }

func (a MergeJSONFileAction) Check() (bool, string, error) {
	oldB, err := os.ReadFile(a.Path)
	if errors.Is(err, os.ErrNotExist) {
		return true, "file does not exist; will create", nil
	}
	if err != nil {
		return false, "", err
	}
	merged, err := core.MergeJSONBytes(oldB, a.PatchBytes)
	if err != nil {
		return false, "", err
	}
	if sha256hex(oldB) == sha256hex(merged) {
		return false, "already includes patch", nil
	}
	return true, "will merge patch", nil
}

func (a MergeJSONFileAction) Apply() (core.ActionRecord, error) {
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

	oldB, _ := os.ReadFile(a.Path) // if missing, empty is ok
	merged, err := core.MergeJSONBytes(oldB, a.PatchBytes)
	if err != nil {
		return core.ActionRecord{}, err
	}
	if err := core.WriteFileAtomic(a.Path, merged, a.Perm); err != nil {
		return core.ActionRecord{}, err
	}
	afterHash, _ := core.FileSHA256(a.Path)

	permStr := "0644"
	if a.Perm != 0 {
		permStr = fmt.Sprintf("%o", a.Perm&0o777)
	}
	return core.ActionRecord{
		ActionID:   a.ActionID,
		Kind:       a.Kind(),
		Target:     a.Path,
		BeforeHash: beforeHash,
		AfterHash:  afterHash,
		BackupPath: backupPath,
		Meta:       map[string]string{"perm": permStr},
	}, nil
}

func (a MergeJSONFileAction) Rollback(rec core.ActionRecord) error {
	perm := a.Perm
	if rec.Meta != nil && rec.Meta["perm"] != "" {
		if p, err := strconv.ParseUint(rec.Meta["perm"], 8, 32); err == nil {
			perm = os.FileMode(p)
		}
	}
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return core.CopyFile(rec.BackupPath, rec.Target, perm)
}
