package clock

import "time"

// DriftingClock models a node clock subject to deterministic offset and skew rate.
type DriftingClock struct {
	base     time.Time
	offset   time.Duration
	skewRate float64 // e.g., 1.0 = normal, 1.05 = 5% faster, 0.95 = 5% slower
}

// NewDriftingClock initializes a clock anchored at base with an initial offset and skewRate.
func NewDriftingClock(base time.Time, initialOffset time.Duration, skewRate float64) *DriftingClock {
	if skewRate == 0 {
		skewRate = 1.0
	}
	return &DriftingClock{
		base:     base,
		offset:   initialOffset,
		skewRate: skewRate,
	}
}

// Now returns the observed time for a given simulated monotonic elapsed duration.
func (c *DriftingClock) Now(elapsed time.Duration) time.Time {
	skewedElapsed := time.Duration(float64(elapsed) * c.skewRate)
	return c.base.Add(skewedElapsed).Add(c.offset)
}

// SetOffset updates the clock offset (e.g., sudden clock jump).
func (c *DriftingClock) SetOffset(d time.Duration) {
	c.offset = d
}

// SetSkew updates the clock drift rate.
func (c *DriftingClock) SetSkew(rate float64) {
	c.skewRate = rate
}

// Offset returns the current active clock offset.
func (c *DriftingClock) Offset() time.Duration {
	return c.offset
}
