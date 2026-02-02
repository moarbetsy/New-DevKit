package core

import (
	"encoding/json"
)

func DeepMergeJSON(dst, src map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range dst {
		out[k] = v
	}
	for k, v := range src {
		if existing, ok := out[k]; ok {
			// recurse for maps
			m1, ok1 := existing.(map[string]any)
			m2, ok2 := v.(map[string]any)
			if ok1 && ok2 {
				out[k] = DeepMergeJSON(m1, m2)
				continue
			}
		}
		out[k] = v
	}
	return out
}

func MergeJSONBytes(oldB, patchB []byte) ([]byte, error) {
	var oldM map[string]any
	if len(oldB) == 0 {
		oldM = map[string]any{}
	} else if err := json.Unmarshal(oldB, &oldM); err != nil {
		return nil, err
	}

	var patchM map[string]any
	if len(patchB) == 0 {
		patchM = map[string]any{}
	} else if err := json.Unmarshal(patchB, &patchM); err != nil {
		return nil, err
	}

	merged := DeepMergeJSON(oldM, patchM)
	return json.MarshalIndent(merged, "", "  ")
}
