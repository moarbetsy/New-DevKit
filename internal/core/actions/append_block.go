package actions

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
)

const blockPrefix = "<!-- devkit:"
const blockSuffix = "-->"
const blockEnd = "<!-- /devkit -->"

// AppendBlockAction appends or replaces a named block in a text file.
// Template data may be wrapped in <!-- devkit:blockName --> ... <!-- /devkit -->.
// If target has the same block, replace it; else append the block.
type AppendBlockAction struct {
	ActionID   string
	Path       string
	BlockName  string
	BlockBytes []byte // content to insert (with or without markers)
	Perm       os.FileMode
	Domain     string
}

func (a AppendBlockAction) ID() string       { return a.ActionID }
func (a AppendBlockAction) Kind() string     { return "file.append_block" }
func (a AppendBlockAction) Target() string   { return a.Path }
func (a AppendBlockAction) Describe() string { return "append-block " + a.BlockName + " " + a.Path }

func (a AppendBlockAction) Check() (bool, string, error) {
	cur, err := os.ReadFile(a.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return true, "file missing; will create", nil
		}
		return false, "", err
	}
	want := a.blockContent()
	if bytes.Contains(cur, want) {
		return false, "block already present", nil
	}
	return true, "block missing or differs", nil
}

func (a AppendBlockAction) blockContent() []byte {
	// If BlockBytes already has markers, use as-is; else wrap.
	if bytes.Contains(a.BlockBytes, []byte(blockPrefix)) {
		return a.BlockBytes
	}
	var b bytes.Buffer
	b.WriteString(blockPrefix)
	b.WriteString(a.BlockName)
	b.WriteString(" " + blockSuffix + "\n")
	b.Write(a.BlockBytes)
	b.WriteString("\n" + blockEnd + "\n")
	return b.Bytes()
}

func (a AppendBlockAction) Apply() (core.ActionRecord, error) {
	beforeHash, _ := core.FileSHA256(a.Path)
	backupPath := ""
	if beforeHash != "" {
		backupPath = backupFor(a.Domain, a.Path)
		if err := core.EnsureDir(filepath.Dir(backupPath)); err != nil {
			return core.ActionRecord{}, err
		}
		if err := core.CopyFile(a.Path, backupPath, 0o644); err != nil {
			if !os.IsNotExist(err) {
				return core.ActionRecord{}, err
			}
			backupPath = ""
		}
	}

	cur, _ := os.ReadFile(a.Path)
	block := a.blockContent()
	marker := []byte(blockPrefix + a.BlockName + " " + blockSuffix)
	idx := bytes.Index(cur, marker)
	var result []byte
	if idx >= 0 {
		end := bytes.Index(cur[idx:], []byte(blockEnd))
		if end >= 0 {
			end += idx + len(blockEnd)
			if end < len(cur) && cur[end] == '\n' {
				end++
			}
			result = append(append(append([]byte{}, cur[:idx]...), block...), cur[end:]...)
		} else {
			result = append(append(cur, '\n'), block...)
		}
	} else {
		if len(cur) > 0 && cur[len(cur)-1] != '\n' {
			result = append(append(cur, '\n'), block...)
		} else {
			result = append(cur, block...)
		}
	}

	if err := core.WriteFileAtomic(a.Path, result, a.Perm); err != nil {
		return core.ActionRecord{}, err
	}
	permStr := "0644"
	if a.Perm != 0 {
		permStr = fmt.Sprintf("%o", a.Perm&0o777)
	}
	return core.ActionRecord{
		ActionID:   a.ActionID,
		Kind:       a.Kind(),
		Target:     a.Path,
		BeforeHash: beforeHash,
		BackupPath: backupPath,
		Meta:       map[string]string{"perm": permStr},
	}, nil
}

func (a AppendBlockAction) Rollback(rec core.ActionRecord) error {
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

// BlockNameFromPath returns a safe block name from a file path (e.g. "README.md" -> "readme_md").
func BlockNameFromPath(relPath string) string {
	s := strings.ReplaceAll(filepath.Base(relPath), ".", "_")
	s = strings.ToLower(s)
	return s
}
