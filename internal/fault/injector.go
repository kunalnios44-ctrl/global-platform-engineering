package fault

import (
	"math/rand"
	"sync"
	"time"
)

// Kind identifies the type of fault injected between endpoints or on a node.
type Kind string

const (
	KindPartition Kind = "partition"
	KindLatency   Kind = "latency"
	KindDiskStall Kind = "disk_stall"
)

// Rule defines an active or scheduled fault rule.
type Rule struct {
	ID         string
	Kind       Kind
	Source     string
	Target     string
	DropRate   float64       // 0.0 to 1.0 for packet drops during partition/loss
	BaseDelay  time.Duration // Added latency or disk stall duration
	Jitter     time.Duration // Max random jitter added to BaseDelay
	ActiveFrom time.Duration // Simulated elapsed start time
	ActiveTo   time.Duration // Simulated elapsed end time (0 means no end cap)
}

// Decision describes what the fault injector decided for a given operation.
type Decision struct {
	Dropped bool
	Delay   time.Duration
	RuleID  string
}

// Injector evaluates deterministic fault rules using a seeded PRNG.
type Injector struct {
	mu    sync.Mutex
	rng   *rand.Rand
	rules []Rule
}

// NewInjector creates a deterministic Injector from a seed and rule set.
func NewInjector(seed int64, rules []Rule) *Injector {
	return &Injector{
		rng:   rand.New(rand.NewSource(seed)),
		rules: rules,
	}
}

// IsActive reports whether a rule is active at simulated elapsed time t.
func (r Rule) IsActive(t time.Duration) bool {
	if t < r.ActiveFrom {
		return false
	}
	if r.ActiveTo > 0 && t > r.ActiveTo {
		return false
	}
	return true
}

// Evaluate checks active rules matching (kind, source, target) at elapsed time t.
func (inj *Injector) Evaluate(kind Kind, source, target string, elapsed time.Duration) Decision {
	inj.mu.Lock()
	defer inj.mu.Unlock()

	var dec Decision

	for _, rule := range inj.rules {
		if rule.Kind != kind || !rule.IsActive(elapsed) {
			continue
		}
		if rule.Source != "" && rule.Source != "*" && rule.Source != source {
			continue
		}
		if rule.Target != "" && rule.Target != "*" && rule.Target != target {
			continue
		}

		switch rule.Kind {
		case KindPartition:
			if rule.DropRate >= 1.0 || (rule.DropRate > 0 && inj.rng.Float64() < rule.DropRate) {
				dec.Dropped = true
				dec.RuleID = rule.ID
				return dec
			}
		case KindLatency, KindDiskStall:
			delay := rule.BaseDelay
			if rule.Jitter > 0 {
				delay += time.Duration(inj.rng.Int63n(int64(rule.Jitter) + 1))
			}
			if delay > dec.Delay {
				dec.Delay = delay
				dec.RuleID = rule.ID
			}
		}
	}

	return dec
}
