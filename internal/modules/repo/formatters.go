package repo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type formatterFinding struct {
	Source   string
	Language string // "GLOBAL" or "python" etc
	Value    string
}

func checkFormatterConflicts(repoDir string) (bool, string, error) {
	paths := []struct {
		source string
		path   string
	}{
		{"vscode", filepath.Join(repoDir, ".vscode", "settings.json")},
		{"cursor", filepath.Join(repoDir, ".cursor", "settings.json")},
	}

	findings := []formatterFinding{}
	for _, p := range paths {
		m, ok, err := readSettingsJSON(p.path)
		if err != nil {
			return false, "", err
		}
		if !ok {
			continue
		}
		findings = append(findings, extractDefaultFormatters(p.source, m)...)
	}

	if len(findings) == 0 {
		return true, "ok", nil
	}

	// language -> formatter -> sources
	type agg struct {
		values map[string][]string
	}
	byLang := map[string]*agg{}
	for _, f := range findings {
		key := f.Language
		if _, ok := byLang[key]; !ok {
			byLang[key] = &agg{values: map[string][]string{}}
		}
		byLang[key].values[f.Value] = append(byLang[key].values[f.Value], f.Source)
	}

	conflicts := []string{}
	for lang, a := range byLang {
		if len(a.values) <= 1 {
			continue
		}
		// multiple different formatter values
		vals := []string{}
		for v := range a.values {
			vals = append(vals, v)
		}
		sort.Strings(vals)

		parts := []string{}
		for _, v := range vals {
			srcs := a.values[v]
			sort.Strings(srcs)
			parts = append(parts, fmt.Sprintf("%s from [%s]", v, strings.Join(srcs, ",")))
		}

		if lang == "GLOBAL" {
			conflicts = append(conflicts, fmt.Sprintf("global editor.defaultFormatter differs: %s", strings.Join(parts, " vs ")))
		} else {
			conflicts = append(conflicts, fmt.Sprintf("[%s] editor.defaultFormatter differs: %s", lang, strings.Join(parts, " vs ")))
		}
	}

	if len(conflicts) == 0 {
		return true, "ok", nil
	}
	sort.Strings(conflicts)
	return false, "formatter conflicts: " + strings.Join(conflicts, "; "), nil
}

func readSettingsJSON(path string) (map[string]any, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, false, fmt.Errorf("invalid JSON in %s: %w", path, err)
	}
	return m, true, nil
}

func extractDefaultFormatters(source string, m map[string]any) []formatterFinding {
	out := []formatterFinding{}

	// global
	if v, ok := m["editor.defaultFormatter"].(string); ok && strings.TrimSpace(v) != "" {
		out = append(out, formatterFinding{Source: source, Language: "GLOBAL", Value: strings.TrimSpace(v)})
	}

	// language-specific blocks: keys like "[python]" -> object
	for k, v := range m {
		if !strings.HasPrefix(k, "[") || !strings.HasSuffix(k, "]") {
			continue
		}
		lang := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(k, "["), "]"))
		obj, ok := v.(map[string]any)
		if !ok {
			continue
		}
		if df, ok := obj["editor.defaultFormatter"].(string); ok && strings.TrimSpace(df) != "" {
			out = append(out, formatterFinding{Source: source, Language: lang, Value: strings.TrimSpace(df)})
		}
	}

	return out
}
