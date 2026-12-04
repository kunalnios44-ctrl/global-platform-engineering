package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/fault"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/report"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/sim"
)

type scenarioFile struct {
	Name          string             `json:"name"`
	Seed          int64              `json:"seed"`
	NodeIDs       []string           `json:"node_ids"`
	Steps         int                `json:"steps"`
	TickMS        int                `json:"tick_ms"`
	LeaseTTLMS    int                `json:"lease_ttl_ms"`
	Rules         []fault.Rule       `json:"rules"`
	InitialSkew   map[string]float64 `json:"initial_skew"`
	InitialOffset map[string]int     `json:"initial_offset_ms"`
}

func main() {
	scenarioPath := flag.String("scenario", "scenarios/split_brain_fence.json", "path to scenario JSON file")
	seedOverride := flag.Int64("seed", 0, "optional seed override (non-zero overrides scenario seed)")
	asJSON := flag.Bool("json", false, "output full audit summary as JSON")
	flag.Parse()

	data, err := os.ReadFile(*scenarioPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read scenario %s: %v\n", *scenarioPath, err)
		os.Exit(1)
	}

	var sc scenarioFile
	if err := json.Unmarshal(data, &sc); err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse scenario JSON: %v\n", err)
		os.Exit(1)
	}

	seed := sc.Seed
	if *seedOverride != 0 {
		seed = *seedOverride
	}

	name := sc.Name
	if name == "" {
		name = *scenarioPath
	}

	initialOffset := make(map[string]time.Duration, len(sc.InitialOffset))
	for node, ms := range sc.InitialOffset {
		initialOffset[node] = time.Duration(ms) * time.Millisecond
	}

	cfg := sim.Config{
		Scenario:      name,
		Seed:          seed,
		NodeIDs:       sc.NodeIDs,
		Steps:         sc.Steps,
		Tick:          time.Duration(sc.TickMS) * time.Millisecond,
		LeaseTTL:      time.Duration(sc.LeaseTTLMS) * time.Millisecond,
		Rules:         sc.Rules,
		InitialSkew:   sc.InitialSkew,
		InitialOffset: initialOffset,
	}

	engine := sim.NewEngine(cfg)
	summary := engine.Run()

	if *asJSON {
		enc, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to encode summary JSON: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(enc))
	} else {
		fmt.Print(report.FormatHuman(summary))
		for _, b := range summary.Breaches {
			fmt.Printf("  [BREACH step=%d elapsed=%s inv=%s node=%s rule=%s] %s\n",
				b.Step, b.Elapsed, b.Invariant, b.Node, b.RuleID, b.Detail)
		}
	}

	if !summary.Passed {
		os.Exit(1)
	}
}
