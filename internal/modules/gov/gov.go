package gov

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/moarbetsy/devkit/internal/assets"
	"github.com/moarbetsy/devkit/internal/core"
	"github.com/moarbetsy/devkit/internal/core/actions"
)

type Input struct {
	RepoDir  string
	Template string
	Profile  string
	Platform core.Platform
}

// Templates are embedded in the binary under internal/assets/templates/<name>/...
// You can override with DEVKIT_TEMPLATES to point at a local templates root directory.
func templateFS(name string) (fs.FS, string, error) {
	if env := os.Getenv("DEVKIT_TEMPLATES"); env != "" {
		return os.DirFS(env), name, nil
	}
	// embedded
	return assets.FS, filepath.ToSlash(filepath.Join("templates", name)), nil
}

func PlanNewRepo(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	repoDir, err := filepath.Abs(in.RepoDir)
	if err != nil {
		return core.Plan{}, err
	}
	fsys, base, err := templateFS(in.Template)
	if err != nil {
		return core.Plan{}, err
	}
	return planApply(in.Template, fsys, base, repoDir, true)
}

func PlanApplyTemplate(in Input) (core.Plan, error) {
	if err := core.ValidProfile(in.Profile); err != nil {
		return core.Plan{}, err
	}
	repoDir, err := filepath.Abs(in.RepoDir)
	if err != nil {
		return core.Plan{}, err
	}
	fsys, base, err := templateFS(in.Template)
	if err != nil {
		return core.Plan{}, err
	}
	return planApply(in.Template, fsys, base, repoDir, false)
}

func planApply(templateName string, fsys fs.FS, base string, repoDir string, isNew bool) (core.Plan, error) {
	plan := core.Plan{
		Domain:  "governance",
		Actions: []core.Action{},
		Meta:    map[string]string{"repo": repoDir, "template": templateName},
	}

	// Ensure repo dir exists if new
	if isNew {
		plan.Actions = append(plan.Actions, actions.WriteFileAction{
			ActionID: "gov.newrepo.mkdir",
			Path:     filepath.Join(repoDir, ".keep"),
			Data:     []byte(""),
			Perm:     0o644,
			Domain:   "governance",
		})
	}

	// Walk the template FS under base and propose safe writes.
	rootDir, err := fs.Stat(fsys, base)
	if err != nil {
		return core.Plan{}, fmt.Errorf("template %q not found (base=%s): %w", templateName, base, err)
	}
	if !rootDir.IsDir() {
		return core.Plan{}, fmt.Errorf("template %q base is not a directory: %s", templateName, base)
	}

	err = fs.WalkDir(fsys, base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(base, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(repoDir, rel)

		b, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		action := governanceAction("gov.copy."+sanitizeID(rel), dst, b, rel)
		plan.Actions = append(plan.Actions, action)
		return nil
	})
	if err != nil {
		return core.Plan{}, err
	}

	return plan, nil
}

// governanceAction chooses merge or write-if-missing by file extension and target existence.
func governanceAction(id, dst string, data []byte, relPath string) core.Action {
	ext := strings.ToLower(filepath.Ext(dst))
	targetExists := false
	if _, err := os.Stat(dst); err == nil {
		targetExists = true
	}

	if targetExists {
		switch ext {
		case ".json":
			return actions.MergeJSONFileAction{
				ActionID:   id,
				Path:       dst,
				PatchBytes: data,
				Perm:       0o644,
				Domain:     "governance",
			}
		case ".yaml", ".yml":
			return actions.MergeYAMLFileAction{
				ActionID:   id,
				Path:       dst,
				PatchBytes: data,
				Perm:       0o644,
				Domain:     "governance",
			}
		case ".md", ".txt", ".markdown":
			return actions.AppendBlockAction{
				ActionID:   id,
				Path:       dst,
				BlockName:  actions.BlockNameFromPath(relPath),
				BlockBytes: data,
				Perm:       0o644,
				Domain:     "governance",
			}
		}
	}
	return writeIfMissingAction{
		id:   id,
		dst:  dst,
		data: data,
	}
}

func safeWriteIfMissing(id, dst string, data []byte) core.Action {
	return writeIfMissingAction{
		id:   id,
		dst:  dst,
		data: data,
	}
}

type writeIfMissingAction struct {
	id   string
	dst  string
	data []byte
}

func (a writeIfMissingAction) ID() string       { return a.id }
func (a writeIfMissingAction) Kind() string     { return "file.write_if_missing" }
func (a writeIfMissingAction) Target() string   { return a.dst }
func (a writeIfMissingAction) Describe() string { return "write-if-missing " + a.dst }

func (a writeIfMissingAction) Check() (bool, string, error) {
	if _, err := os.Stat(a.dst); err != nil {
		if os.IsNotExist(err) {
			return true, "file missing", nil
		}
		return false, "", err
	}
	return false, "file exists; leaving untouched", nil
}

func (a writeIfMissingAction) Apply() (core.ActionRecord, error) {
	w := actions.WriteFileAction{
		ActionID: a.id,
		Path:     a.dst,
		Data:     a.data,
		Perm:     0o644,
		Domain:   "governance",
	}
	return w.Apply()
}

func (a writeIfMissingAction) Rollback(rec core.ActionRecord) error {
	w := actions.WriteFileAction{
		ActionID: a.id,
		Path:     a.dst,
		Data:     a.data,
		Perm:     0o644,
		Domain:   "governance",
	}
	return w.Rollback(rec)
}

func sanitizeID(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch r {
		case '/', '\\', '.', '-', ' ':
			out = append(out, '_')
		default:
			out = append(out, r)
		}
	}
	return string(out)
}
