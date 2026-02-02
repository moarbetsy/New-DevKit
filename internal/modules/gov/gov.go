package gov

import (
	"encoding/json"
	"errors"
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

type policyMap map[string]string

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

	overrides := loadMergePolicies(repoDir)

	// Walk the template FS under base and propose safe writes/merges.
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

		pol := policyFor(rel, overrides)

		actionID := "gov.apply." + sanitizeID(rel)
		switch pol {
		case "json-merge":
			plan.Actions = append(plan.Actions, actions.MergeJSONFileAction{
				ActionID:   actionID,
				Path:       dst,
				PatchBytes: b,
				Perm:       0o644,
				Domain:     "governance",
			})
		case "yaml-merge":
			plan.Actions = append(plan.Actions, actions.MergeYAMLFileAction{
				ActionID:   actionID,
				Path:       dst,
				PatchBytes: b,
				Perm:       0o644,
				Domain:     "governance",
			})
		case "append-block":
			plan.Actions = append(plan.Actions, actions.AppendBlockAction{
				ActionID:    actionID,
				Path:        dst,
				BlockName:   blockName(templateName, rel),
				BlockBytes:  b,
				MarkerStyle: markerStyleFor(dst),
				Perm:        0o644,
				Domain:      "governance",
			})
		default:
			plan.Actions = append(plan.Actions, safeWriteIfMissing(actionID, dst, b))
		}

		return nil
	})
	if err != nil {
		return core.Plan{}, err
	}

	return plan, nil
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

func blockName(templateName, rel string) string {
	// Stable, readable, filesystem-friendly.
	rel = strings.ReplaceAll(rel, "\\", "/")
	return sanitizeID(templateName + ":" + rel)
}

func markerStyleFor(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".md", ".markdown", ".html", ".htm":
		return "html"
	default:
		return "hash"
	}
}

func policyFor(rel string, overrides policyMap) string {
	rel = filepath.ToSlash(rel)
	if overrides != nil {
		if v := strings.TrimSpace(overrides[rel]); v != "" {
			return normalizePolicy(v)
		}
		ext := strings.ToLower(filepath.Ext(rel))
		if ext != "" {
			if v := strings.TrimSpace(overrides["*"+ext]); v != "" {
				return normalizePolicy(v)
			}
		}
		if v := strings.TrimSpace(overrides["default"]); v != "" {
			return normalizePolicy(v)
		}
	}
	return normalizePolicy(defaultPolicy(rel))
}

func defaultPolicy(rel string) string {
	ext := strings.ToLower(filepath.Ext(rel))
	switch ext {
	case ".json":
		return "json-merge"
	case ".yml", ".yaml":
		return "yaml-merge"
	case ".md", ".markdown":
		return "append-block"
	default:
		return "write-if-missing"
	}
}

func normalizePolicy(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "write", "write_if_missing", "write-if-missing":
		return "write-if-missing"
	case "json", "json-merge", "merge-json", "merge_json":
		return "json-merge"
	case "yaml", "yaml-merge", "merge-yaml", "merge_yaml":
		return "yaml-merge"
	case "append", "append-block", "append_block", "block":
		return "append-block"
	default:
		return v
	}
}

func loadMergePolicies(repoDir string) policyMap {
	manifest := filepath.Join(repoDir, ".devkit", "devkit.json")
	b, err := os.ReadFile(manifest)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return nil
	}

	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil
	}

	govRaw, _ := raw["governance"].(map[string]any)
	if govRaw == nil {
		return nil
	}

	// accept mergePolicies or merge_policies
	mp := policyMap{}
	if mm, ok := govRaw["mergePolicies"].(map[string]any); ok {
		for k, v := range mm {
			if s, ok := v.(string); ok {
				mp[k] = s
			}
		}
	}
	if mm, ok := govRaw["merge_policies"].(map[string]any); ok {
		for k, v := range mm {
			if s, ok := v.(string); ok {
				mp[k] = s
			}
		}
	}

	if len(mp) == 0 {
		return nil
	}
	return mp
}
