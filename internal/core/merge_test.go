package core

import "testing"

func TestMergeJSONBytes(t *testing.T) {
	oldB := []byte(`{"a":1,"b":{"c":2}}`)
	patchB := []byte(`{"b":{"d":3},"e":4}`)
	out, err := MergeJSONBytes(oldB, patchB)
	if err != nil {
		t.Fatal(err)
	}
	_ = out
}
