package fencing

import (
	"errors"
	"fmt"
	"sync/atomic"
)

var ErrStaleEpoch = errors.New("fencing: stale epoch rejected")

// EpochGuard enforces strictly monotonic epoch progression to prevent split-brain writes.
type EpochGuard struct {
	currentEpoch atomic.Uint64
}

// NewEpochGuard initializes a fencing guard starting at the given initial epoch.
func NewEpochGuard(initialEpoch uint64) *EpochGuard {
	g := &EpochGuard{}
	g.currentEpoch.Store(initialEpoch)
	return g
}

// Advance moves the guard forward to newEpoch if and only if newEpoch > currentEpoch.
func (g *EpochGuard) Advance(newEpoch uint64) error {
	for {
		curr := g.currentEpoch.Load()
		if newEpoch <= curr {
			return fmt.Errorf("%w: incoming %d <= current %d", ErrStaleEpoch, newEpoch, curr)
		}
		if g.currentEpoch.CompareAndSwap(curr, newEpoch) {
			return nil
		}
	}
}

// Validate checks if an operation carrying opEpoch is permitted under the active epoch.
func (g *EpochGuard) Validate(opEpoch uint64) error {
	curr := g.currentEpoch.Load()
	if opEpoch < curr {
		return fmt.Errorf("%w: operation epoch %d < active epoch %d", ErrStaleEpoch, opEpoch, curr)
	}
	return nil
}

// Current returns the active fencing epoch.
func (g *EpochGuard) Current() uint64 {
	return g.currentEpoch.Load()
}
