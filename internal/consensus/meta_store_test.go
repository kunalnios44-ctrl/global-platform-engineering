package consensus

import (
	"path/filepath"
	"testing"
)

func TestMetaStore_SaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "raft_meta.json")
	store := NewMetaStore(path)

	// Initial load before file exists should return zero values without error
	initial, err := store.Load()
	if err != nil {
		t.Fatalf("expected empty initial load without error, got: %v", err)
	}
	if initial.CurrentTerm != 0 || initial.VotedFor != "" {
		t.Fatalf("expected zero state, got: %+v", initial)
	}

	// Save state
	want := PersistentMeta{
		CurrentTerm: 7,
		VotedFor:    "node-alpha",
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Reload and verify
	got, err := store.Load()
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if got != want {
		t.Fatalf("metadata mismatch: got %+v, want %+v", got, want)
	}
}
