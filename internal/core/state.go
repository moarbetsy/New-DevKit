package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	Version string            `json:"version"`
	Applies []ApplyRecord     `json:"applies"`
	Cache   map[string]string `json:"cache"` // arbitrary key -> sha or value
}

type ApplyRecord struct {
	ID         string            `json:"id"`
	Domain     string            `json:"domain"`
	Timestamp  string            `json:"timestamp"`
	Invocation string            `json:"invocation,omitempty"` // e.g. "doctor --apply --repo=."
	Repo       string            `json:"repo,omitempty"`       // absolute repo path (if applicable)
	Actions    []ActionRecord    `json:"actions"`
	Meta       map[string]string `json:"meta,omitempty"`
}

type ActionRecord struct {
	Domain     string            `json:"domain"`
	ActionID   string            `json:"action_id"`
	Kind       string            `json:"kind"`
	Target     string            `json:"target"`
	BeforeHash string            `json:"before_hash,omitempty"`
	AfterHash  string            `json:"after_hash,omitempty"`
	BackupPath string            `json:"backup_path,omitempty"`
	Meta       map[string]string `json:"meta,omitempty"`
}

func statePath() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".devkit", "state.json"), nil
}

func LoadState() (*State, error) {
	p, err := statePath()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}

	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return &State{
			Version: "0.1",
			Applies: []ApplyRecord{},
			Cache:   map[string]string{},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, err
	}
	if st.Cache == nil {
		st.Cache = map[string]string{}
	}
	return &st, nil
}

func SaveState(st *State) error {
	p, err := statePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

func NewApplyID(domain string) string {
	sum := sha256.Sum256([]byte(domain + "|" + time.Now().UTC().Format(time.RFC3339Nano)))
	return hex.EncodeToString(sum[:8])
}
