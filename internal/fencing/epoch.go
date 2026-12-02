package fencing

import (
	"errors"
	"sync"
)

var ErrStaleEpoch = errors.New("fencing: stale epoch")

type Guard struct {
	mu    sync.RWMutex
	epoch uint64
}

func New(initial uint64) *Guard {
	return &Guard{epoch: initial}
}

func (g *Guard) Current() uint64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.epoch
}

func (g *Guard) Advance(next uint64) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if next <= g.epoch {
		return ErrStaleEpoch
	}

	g.epoch = next
	return nil
}

func (g *Guard) Check(epoch uint64) error {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if epoch != g.epoch {
		return ErrStaleEpoch
	}

	return nil
}
