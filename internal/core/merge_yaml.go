package core

import (
	"gopkg.in/yaml.v3"
)

// MergeYAMLBytes deep-merges patchB into oldB (YAML). Missing or empty oldB is treated as empty object.
func MergeYAMLBytes(oldB, patchB []byte) ([]byte, error) {
	oldM, err := yamlToMapStringAny(oldB)
	if err != nil {
		return nil, err
	}
	patchM, err := yamlToMapStringAny(patchB)
	if err != nil {
		return nil, err
	}
	merged := DeepMergeJSON(oldM, patchM)
	return yaml.Marshal(merged)
}

func yamlToMapStringAny(b []byte) (map[string]any, error) {
	if len(b) == 0 {
		return map[string]any{}, nil
	}
	var raw any
	if err := yaml.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	return toMapStringAny(raw)
}

func toMapStringAny(v any) (map[string]any, error) {
	if v == nil {
		return map[string]any{}, nil
	}
	m, ok := v.(map[interface{}]interface{})
	if ok {
		out := make(map[string]any, len(m))
		for k, val := range m {
			ks, ok := k.(string)
			if !ok {
				continue
			}
			converted, err := anyToMapStringAnyValue(val)
			if err != nil {
				return nil, err
			}
			out[ks] = converted
		}
		return out, nil
	}
	if ms, ok := v.(map[string]any); ok {
		return ms, nil
	}
	return map[string]any{}, nil
}

func anyToMapStringAnyValue(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	m, ok := v.(map[interface{}]interface{})
	if ok {
		out := make(map[string]any, len(m))
		for k, val := range m {
			ks, ok := k.(string)
			if !ok {
				continue
			}
			c, err := anyToMapStringAnyValue(val)
			if err != nil {
				return nil, err
			}
			out[ks] = c
		}
		return out, nil
	}
	if ms, ok := v.(map[string]any); ok {
		return ms, nil
	}
	if sl, ok := v.([]interface{}); ok {
		out := make([]any, len(sl))
		for i, item := range sl {
			c, err := anyToMapStringAnyValue(item)
			if err != nil {
				return nil, err
			}
			out[i] = c
		}
		return out, nil
	}
	return v, nil
}
