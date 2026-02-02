package actions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
)

// AppendBlockAction appends a named, idempotent block into an existing file.
// If the file does not exist, it writes the content as-is (no markers).
//
// Marker styles:
//   - "html": <!-- devkit:<name> --> ... <!-- /devkit:<name> -->
//   - "hash": # devkit:<name> ... # /devkit:<name>
type AppendBlockAction struct {
	ActionID    string
	Path        string
	BlockName   string
	BlockBytes  []byte
	MarkerStyle string // html|hash (default: html)
	Perm        os.FileMode
	Domain      string
}

func (a AppendBlockAction) ID() string       { return a.ActionID }
func (a AppendBlockAction) Kind() string     { return "file.append_block" }
func (a AppendBlockAction) Target() string   { return a.Path }
func (a AppendBlockAction) Describe() string { return fmt.Sprintf("append block %s (%s)", a.Path, a.BlockName) }

func (a AppendBlockAction) Check() (bool, string, error) {
	b, err := os.ReadFile(a.Path)
	if errors.Is(err, os.ErrNotExist) {
		return true, "file does not exist; will create", nil
	}
	if err != nil {
		return false, "", err
	}
	style := strings.ToLower(strings.TrimSpace(a.MarkerStyle))
	if style == "" {
		style = "html"
	}
	start, end := markers(style, a.BlockName)
	if strings.Contains(string(b), start) && strings.Contains(string(b), end) {
		return false, "block already present", nil
	}
	return true, "block missing; will append", nil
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
			if !errors.Is(err, os.ErrNotExist) {
				return core.ActionRecord{}, err
			}
			backupPath = ""
		}
	}

	cur, err := os.ReadFile(a.Path)
	if errors.Is(err, os.ErrNotExist) {
		// file missing: write content as-is
		if err := core.WriteFileAtomic(a.Path, a.BlockBytes, a.Perm); err != nil {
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
	if err != nil {
		return core.ActionRecord{}, err
	}

	style := strings.ToLower(strings.TrimSpace(a.MarkerStyle))
	if style == "" {
		style = "html"
	}
	start, end := markers(style, a.BlockName)

	// ensure newline before append
	out := string(cur)
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	out += start + "\n"
	out += string(a.BlockBytes)
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	out += end + "\n"

	if err := core.WriteFileAtomic(a.Path, []byte(out), a.Perm); err != nil {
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
			"mode":         "append",
			"marker_style": style,
			"block":        a.BlockName,
		},
	}, nil
}

func (a AppendBlockAction) Rollback(rec core.ActionRecord) error {
	if rec.BackupPath == "" {
		_ = os.Remove(rec.Target)
		return nil
	}
	return core.CopyFile(rec.BackupPath, rec.Target, a.Perm)
}

func markers(style, name string) (string, string) {
	switch style {
	case "hash":
		return fmt.Sprintf("# devkit:%s", name), fmt.Sprintf("# /devkit:%s", name)
	default:
		return fmt.Sprintf("<!-- devkit:%s -->", name), fmt.Sprintf("<!-- /devkit:%s -->", name)
	}
}
