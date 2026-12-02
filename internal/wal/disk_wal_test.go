package wal

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestWALAppendAndReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.wal")

	w, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := w.Append([]byte("alpha")); err != nil {
		t.Fatal(err)
	}

	if err := w.Append([]byte("beta")); err != nil {
		t.Fatal(err)
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	w, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	records, err := w.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

	if string(records[0]) != "alpha" || string(records[1]) != "beta" {
		t.Fatalf("unexpected records: %q %q", records[0], records[1])
	}
}

func TestWALTornTailRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.wal")

	w, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := w.Append([]byte("valid")); err != nil {
		t.Fatal(err)
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.Write([]byte{0x01, 0x02, 0x03})
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	w, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	records, err := w.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != 1 || string(records[0]) != "valid" {
		t.Fatalf("torn-tail recovery failed: %q", records)
	}
}

func TestWALConcurrentAppend(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.wal")

	w, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	const writers = 20

	var wg sync.WaitGroup
	wg.Add(writers)

	for i := 0; i < writers; i++ {
		go func(i int) {
			defer wg.Done()

			data := []byte("concurrent")
			if err := w.Append(data); err != nil {
				t.Errorf("append %d: %v", i, err)
			}
		}(i)
	}

	wg.Wait()

	records, err := w.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	if len(records) != writers {
		t.Fatalf("expected %d records, got %d", writers, len(records))
	}
}
