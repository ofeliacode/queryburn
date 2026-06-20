package state

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStateRoundTripAndTTL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")

	st := &State{Seen: map[string]time.Time{}}
	st.Mark("fingerprint:123", time.Now())
	if err := st.Save(path); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if !loaded.SeenRecently("fingerprint:123", time.Hour) {
		t.Fatal("expected key to be seen recently")
	}
	if loaded.SeenRecently("fingerprint:123", time.Nanosecond) {
		t.Fatal("expected tiny TTL to expire")
	}
}
