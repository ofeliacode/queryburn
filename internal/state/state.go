package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	Seen map[string]time.Time `json:"seen"`
}

func Load(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &State{Seen: map[string]time.Time{}}, nil
	}
	if err != nil {
		return nil, err
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if state.Seen == nil {
		state.Seen = map[string]time.Time{}
	}
	return &state, nil
}

func (s *State) SeenRecently(key string, ttl time.Duration) bool {
	seenAt, ok := s.Seen[key]
	return ok && time.Since(seenAt) < ttl
}

func (s *State) Mark(key string, at time.Time) {
	s.Seen[key] = at
}

func (s *State) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
