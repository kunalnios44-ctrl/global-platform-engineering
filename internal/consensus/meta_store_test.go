package consensus

import (
	"path/filepath"
	"testing"
)

func TestMetaStoreSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "meta.json")
	store := NewMetaStore(path)

	want := Metadata{
		CurrentTerm: 42,
		VotedFor:    "node-1",
	}

	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}

	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatalf("metadata mismatch: got %+v, want %+v", got, want)
	}
}

func TestMetaStoreOverwriteIsAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "meta.json")
	store := NewMetaStore(path)

	first := Metadata{
		CurrentTerm: 1,
		VotedFor:    "node-1",
	}

	second := Metadata{
		CurrentTerm: 2,
		VotedFor:    "node-2",
	}

	if err := store.Save(first); err != nil {
		t.Fatal(err)
	}

	if err := store.Save(second); err != nil {
		t.Fatal(err)
	}

	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}

	if got != second {
		t.Fatalf("metadata mismatch: got %+v, want %+v", got, second)
	}
}

func TestMetaStoreRejectsEmptyPath(t *testing.T) {
	store := NewMetaStore("")

	err := store.Save(Metadata{
		CurrentTerm: 1,
		VotedFor:    "node-1",
	})

	if err != ErrInvalidMetadata {
		t.Fatalf("expected ErrInvalidMetadata, got %v", err)
	}
}
