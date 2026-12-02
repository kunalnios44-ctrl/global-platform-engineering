package fencing

import (
	"sync"
	"testing"
)

func TestEpochAdvanceAndStaleRejection(t *testing.T) {
	g := New(1)

	if g.Current() != 1 {
		t.Fatalf("expected initial epoch 1, got %d", g.Current())
	}

	if err := g.Advance(2); err != nil {
		t.Fatal(err)
	}

	if g.Current() != 2 {
		t.Fatalf("expected epoch 2, got %d", g.Current())
	}

	if err := g.Advance(2); err != ErrStaleEpoch {
		t.Fatalf("expected ErrStaleEpoch, got %v", err)
	}

	if err := g.Advance(1); err != ErrStaleEpoch {
		t.Fatalf("expected ErrStaleEpoch, got %v", err)
	}

	if err := g.Check(2); err != nil {
		t.Fatal(err)
	}

	if err := g.Check(1); err != ErrStaleEpoch {
		t.Fatalf("expected stale epoch rejection, got %v", err)
	}
}

func TestEpochConcurrentAdvance(t *testing.T) {
	g := New(0)

	const workers = 32

	var wg sync.WaitGroup
	wg.Add(workers)

	for i := uint64(1); i <= workers; i++ {
		go func(epoch uint64) {
			defer wg.Done()
			_ = g.Advance(epoch)
		}(i)
	}

	wg.Wait()

	if g.Current() != workers {
		t.Fatalf("expected final epoch %d, got %d", workers, g.Current())
	}
}
