package fencing

import (
	"errors"
	"sync"
	"testing"
)

func TestEpochGuard_AdvanceAndRejectStale(t *testing.T) {
	guard := NewEpochGuard(10)

	if guard.Current() != 10 {
		t.Fatalf("expected initial epoch 10, got %d", guard.Current())
	}

	// Advancing to higher epoch should succeed
	if err := guard.Advance(11); err != nil {
		t.Fatalf("expected advance to 11 to succeed, got: %v", err)
	}

	// Same or lower epoch must be rejected
	if err := guard.Advance(11); !errors.Is(err, ErrStaleEpoch) {
		t.Fatalf("expected ErrStaleEpoch for equal epoch, got: %v", err)
	}
	if err := guard.Advance(9); !errors.Is(err, ErrStaleEpoch) {
		t.Fatalf("expected ErrStaleEpoch for lower epoch, got: %v", err)
	}

	// Operation validation
	if err := guard.Validate(10); !errors.Is(err, ErrStaleEpoch) {
		t.Fatalf("expected stale operation epoch 10 to fail, got: %v", err)
	}
	if err := guard.Validate(11); err != nil {
		t.Fatalf("expected active operation epoch 11 to pass, got: %v", err)
	}
}

func TestEpochGuard_ConcurrentAdvance(t *testing.T) {
	guard := NewEpochGuard(0)
	var wg sync.WaitGroup

	for i := uint64(1); i <= 50; i++ {
		wg.Add(1)
		go func(target uint64) {
			defer wg.Done()
			_ = guard.Advance(target)
		}(i)
	}

	wg.Wait()

	if guard.Current() != 50 {
		t.Fatalf("expected final epoch 50 after concurrent advances, got %d", guard.Current())
	}
}
