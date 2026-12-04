package sim

import (
	"fmt"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/nordic-fault-sim/internal/clock"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/nordic-fault-sim/internal/fault"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/nordic-fault-sim/internal/report"
)

// Config defines the deterministic parameters for a cluster simulation run.
type Config struct {
	Scenario      string
	Seed          int64
	NodeIDs       []string
	Steps         int
	Tick          time.Duration
	LeaseTTL      time.Duration
	Rules         []fault.Rule
	InitialSkew   map[string]float64
	InitialOffset map[string]time.Duration
}

type nodeState struct {
	id         string
	clk        *clock.DriftingClock
	isLeader   bool
	epoch      uint64
	leaseUntil time.Time
	lastRuleID string
}

// Engine executes step-by-step deterministic fault simulations and verifies safety invariants.
type Engine struct {
	cfg     Config
	inj     *fault.Injector
	auditor *report.Auditor
	nodes   []*nodeState
	maxEpoch uint64
}

// NewEngine constructs a deterministic simulation engine from Config.
func NewEngine(cfg Config) *Engine {
	if cfg.Tick <= 0 {
		cfg.Tick = 100 * time.Millisecond
	}
	if cfg.LeaseTTL <= 0 {
		cfg.LeaseTTL = 500 * time.Millisecond
	}
	if len(cfg.NodeIDs) == 0 {
		cfg.NodeIDs = []string{"node-1", "node-2", "node-3"}
	}

	baseTime := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	nodes := make([]*nodeState, 0, len(cfg.NodeIDs))

	for _, id := range cfg.NodeIDs {
		offset := cfg.InitialOffset[id]
		skew := cfg.InitialSkew[id]
		nodes = append(nodes, &nodeState{
			id:  id,
			clk: clock.NewDriftingClock(baseTime, offset, skew),
		})
	}

	return &Engine{
		cfg:     cfg,
		inj:     fault.NewInjector(cfg.Seed, cfg.Rules),
		auditor: report.NewAuditor(cfg.Scenario, cfg.Seed),
		nodes:   nodes,
	}
}

// Run executes the simulation for cfg.Steps ticks and returns the final audit summary.
func (e *Engine) Run() report.Summary {
	var elapsed time.Duration

	for step := 1; step <= e.cfg.Steps; step++ {
		elapsed = time.Duration(step) * e.cfg.Tick
		e.stepCluster(step, elapsed)
		e.verifyInvariants(step, elapsed)
	}

	return e.auditor.Finalize(e.cfg.Steps, elapsed)
}

func (e *Engine) stepCluster(step int, elapsed time.Duration) {
	// 1. Evaluate active leader lease renewal or step-down under clock drift, disk stall, and network partition.
	for _, n := range e.nodes {
		if !n.isLeader {
			continue
		}

		localNow := n.clk.Now(elapsed)
		if !localNow.Before(n.leaseUntil) {
			n.isLeader = false
			continue
		}

		// Check disk stall on WAL/lease persistence
		diskDec := e.inj.Evaluate(fault.KindDiskStall, n.id, "wal", elapsed)
		if diskDec.Delay > 0 {
			e.auditor.RecordDelay(diskDec.RuleID)
			n.lastRuleID = diskDec.RuleID
			if localNow.Add(diskDec.Delay).After(n.leaseUntil) {
				n.isLeader = false
				continue
			}
		}

		// Verify quorum heartbeat reachability across peers
		acks := 1 // self
		for _, peer := range e.nodes {
			if peer.id == n.id {
				continue
			}
			netDec := e.inj.Evaluate(fault.KindPartition, n.id, peer.id, elapsed)
			if netDec.Dropped {
				e.auditor.RecordDrop(netDec.RuleID)
				n.lastRuleID = netDec.RuleID
				continue
			}
			latDec := e.inj.Evaluate(fault.KindLatency, n.id, peer.id, elapsed)
			if latDec.Delay > 0 {
				e.auditor.RecordDelay(latDec.RuleID)
				n.lastRuleID = latDec.RuleID
				if latDec.Delay >= e.cfg.Tick {
					continue
				}
			}
			acks++
		}

		quorum := (len(e.nodes) / 2) + 1
		if acks < quorum {
			n.isLeader = false
			continue
		}

		// Quorum healthy: renew leader lease
		n.leaseUntil = localNow.Add(e.cfg.LeaseTTL)
	}

	// 2. If no active leader exists, run deterministic candidate election in node order.
	if e.activeLeaderCount() == 0 {
		for _, cand := range e.nodes {
			votes := 1
			for _, peer := range e.nodes {
				if peer.id == cand.id {
					continue
				}
				netDec := e.inj.Evaluate(fault.KindPartition, cand.id, peer.id, elapsed)
				if netDec.Dropped {
					e.auditor.RecordDrop(netDec.RuleID)
					cand.lastRuleID = netDec.RuleID
					continue
				}
				votes++
			}

			quorum := (len(e.nodes) / 2) + 1
			if votes >= quorum {
				e.maxEpoch++
				cand.epoch = e.maxEpoch
				cand.isLeader = true
				cand.leaseUntil = cand.clk.Now(elapsed).Add(e.cfg.LeaseTTL)
				break
			}
		}
	}
}

func (e *Engine) verifyInvariants(step int, elapsed time.Duration) {
	var activeLeaders []*nodeState
	for _, n := range e.nodes {
		if n.isLeader {
			activeLeaders = append(activeLeaders, n)
		}
	}

	// Invariant 1: At most one active leader at any simulated instant.
	if len(activeLeaders) > 1 {
		e.auditor.RecordBreach(report.Breach{
			Step:      step,
			Elapsed:   elapsed,
			Invariant: "single_active_leader",
			Detail:    fmt.Sprintf("detected %d concurrent active leaders", len(activeLeaders)),
		})
	}

	// Invariant 2: Active leader must hold the highest fenced epoch.
	for _, leader := range activeLeaders {
		if leader.epoch < e.maxEpoch {
			e.auditor.RecordBreach(report.Breach{
				Step:      step,
				Elapsed:   elapsed,
				Invariant: "fenced_epoch_monotonic",
				Node:      leader.id,
				Detail:    fmt.Sprintf("stale leader epoch %d < maxEpoch %d", leader.epoch, e.maxEpoch),
				RuleID:    leader.lastRuleID,
			})
		}
	}
}

func (e *Engine) activeLeaderCount() int {
	count := 0
	for _, n := range e.nodes {
		if n.isLeader {
			count++
		}
	}
	return count
}
