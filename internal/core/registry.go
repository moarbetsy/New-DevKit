package core

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

// RollbackHandler reverts a single action using the stored ActionRecord.
type RollbackHandler func(rec ActionRecord) error

var (
	rollbackMu      sync.RWMutex
	rollbackHandlers = map[string]RollbackHandler{}
)

func init() {
	RegisterRollbackHandler("file.write", rollbackFileWrite)
	RegisterRollbackHandler("file.merge_json", rollbackFileMergeJSON)
	RegisterRollbackHandler("file.merge_yaml", rollbackFileMergeYAML)
	RegisterRollbackHandler("file.append_block", rollbackFileAppendBlock)
	RegisterRollbackHandler("install.package", rollbackInstallPackage)
}

// RegisterRollbackHandler registers a handler for the given action kind.
// Used by modules to make their actions reversible.
func RegisterRollbackHandler(kind string, h RollbackHandler) {
	rollbackMu.Lock()
	defer rollbackMu.Unlock()
	rollbackHandlers[kind] = h
}

// RunRollback executes the rollback for the given action record using the registered handler.
func RunRollback(rec ActionRecord) error {
	rollbackMu.RLock()
	h, ok := rollbackHandlers[rec.Kind]
	rollbackMu.RUnlock()
	if !ok {
		return fmt.Errorf("no rollback handler for kind %q", rec.Kind)
	}
	return h(rec)
}

func parsePerm(rec ActionRecord) os.FileMode {
	perm := os.FileMode(0o644)
	if rec.Meta != nil && rec.Meta["perm"] != "" {
		if p, err := strconv.ParseUint(rec.Meta["perm"], 8, 32); err == nil {
			perm = os.FileMode(p)
		}
	}
	return perm
}

func rollbackFileWrite(rec ActionRecord) error {
	perm := parsePerm(rec)
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return CopyFile(rec.BackupPath, rec.Target, perm)
}

func rollbackFileMergeJSON(rec ActionRecord) error {
	perm := parsePerm(rec)
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return CopyFile(rec.BackupPath, rec.Target, perm)
}

func rollbackFileMergeYAML(rec ActionRecord) error {
	perm := parsePerm(rec)
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return CopyFile(rec.BackupPath, rec.Target, perm)
}

func rollbackFileAppendBlock(rec ActionRecord) error {
	perm := parsePerm(rec)
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return CopyFile(rec.BackupPath, rec.Target, perm)
}

func rollbackInstallPackage(rec ActionRecord) error {
	// No-op; uninstall is manual or can be wired later.
	return nil
}
