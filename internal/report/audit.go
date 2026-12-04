package report

import (
	"fmt"
	"time"
)

// Breach represents a single safety or liveness invariant violation observed during simulation.
type Breach struct {
	Step      int           `json:"step"`
	Elapsed   time.Duration `json:"elapsed"`
	Invariant string        `json:"invariant"`
	Node      string        `json:"node,omitempty"`
	Detail    string        `json:"detail"`
	RuleID    string        `json:"rule_id,omitempty"`
}

// Summary captures the complete deterministic audit outcome of a simulation run.
type Summary struct {
	Scenario       string        `json:"scenario"`
	Seed           int64         `json:"seed"`
	TotalSteps     int           `json:"total_steps"`
	Elapsed        time.Duration `json:"elapsed"`
	FaultsInjected int           `json:"faults_injected"`
	DroppedOps     int           `json:"dropped_ops"`
	DelayedOps     int           `json:"delayed_ops"`
	Breaches       []Breach      `json:"breaches"`
	Passed         bool          `json:"passed"`
}

// Auditor collects fault metrics and invariant breaches across a simulation run.
type Auditor struct {
	summary Summary
}

// NewAuditor initializes a new report auditor for a given scenario and seed.
func NewAuditor(scenario string, seed int64) *Auditor {
	return &Auditor{
		summary: Summary{
			Scenario: scenario,
			Seed:     seed,
			Breaches: make([]Breach, 0),
			Passed:   true,
		},
	}
}

// RecordDrop logs a dropped operation and active fault rule.
func (a *Auditor) RecordDrop(ruleID string) {
	a.summary.FaultsInjected++
	a.summary.DroppedOps++
	_ = ruleID
}

// RecordDelay logs a delayed operation and active fault rule.
func (a *Auditor) RecordDelay(ruleID string) {
	a.summary.FaultsInjected++
	a.summary.DelayedOps++
	_ = ruleID
}

// RecordBreach logs an invariant violation and marks the simulation run as failed.
func (a *Auditor) RecordBreach(b Breach) {
	a.summary.Breaches = append(a.summary.Breaches, b)
	a.summary.Passed = false
}

// Finalize stamps final step and elapsed totals and returns a snapshot of Summary.
func (a *Auditor) Finalize(totalSteps int, elapsed time.Duration) Summary {
	a.summary.TotalSteps = totalSteps
	a.summary.Elapsed = elapsed
	a.summary.Passed = len(a.summary.Breaches) == 0
	return a.summary
}

// FormatHuman renders a concise terminal summary suitable for local runs and CI logs.
func FormatHuman(s Summary) string {
	status := "PASS"
	if !s.Passed {
		status = "FAIL"
	}

	return fmt.Sprintf(
		"[%s] scenario=%s seed=%d steps=%d elapsed=%s faults=%d (dropped=%d, delayed=%d) breaches=%d\n",
		status,
		s.Scenario,
		s.Seed,
		s.TotalSteps,
		s.Elapsed,
		s.FaultsInjected,
		s.DroppedOps,
		s.DelayedOps,
		len(s.Breaches),
	)
}
