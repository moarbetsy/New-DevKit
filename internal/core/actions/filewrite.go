package actions

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/moarbetsy/devkit/internal/core"
)

type WriteFileAction struct {
	ActionID string
	Path     string
	Data     []byte
	Perm     os.FileMode
	Domain   string
}

func (a WriteFileAction) ID() string       { return a.ActionID }
func (a WriteFileAction) Kind() string     { return "file.write" }
func (a WriteFileAction) Target() string   { return a.Path }
func (a WriteFileAction) Describe() string { return "write " + a.Path }

func (a WriteFileAction) Check() (bool, string, error) {
	curHash, err := core.FileSHA256(a.Path)
	if err != nil {
		return false, "", err
	}
	if curHash == "" {
		return true, "file does not exist", nil
	}
	desiredHash := sha256hex(a.Data)
	if curHash == desiredHash {
		return false, "already up-to-date", nil
	}
	return true, "content differs", nil
}

func (a WriteFileAction) Apply() (core.ActionRecord, error) {
	beforeHash, _ := core.FileSHA256(a.Path)

	backupPath := ""
	if beforeHash != "" {
		backupPath = backupFor(a.Domain, a.Path)
		if err := core.EnsureDir(filepath.Dir(backupPath)); err != nil {
			return core.ActionRecord{}, err
		}
		if err := core.CopyFile(a.Path, backupPath, 0o644); err != nil {
			// If file disappeared, ignore
			if !errors.Is(err, os.ErrNotExist) {
				return core.ActionRecord{}, err
			}
			backupPath = ""
		}
	}

	if err := core.WriteFileAtomic(a.Path, a.Data, a.Perm); err != nil {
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

func (a WriteFileAction) Rollback(rec core.ActionRecord) error {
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

func backupFor(domain, target string) string {
	home, _ := core.HomeDir()
	// store backup under ~/.devkit/backups/<domain>/<sanitized>
	safe := sanitizePath(target)
	return filepath.Join(home, ".devkit", "backups", domain, safe)
}

func sanitizePath(p string) string {
	// make filesystem-friendly
	out := []rune{}
	for _, r := range p {
		switch r {
		case '/', '\\', ':':
			out = append(out, '_')
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

func sha256hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
