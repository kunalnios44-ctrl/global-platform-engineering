package policy

import (
	"testing"
	"time"
)

func TestPolicyEvaluateAllowAndFailClosed(t *testing.T) {
	now := time.Date(2026, 12, 2, 16, 15, 0, 0, time.UTC)
	validDigest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	eng := &Engine{
		MaxTTL:          15 * time.Minute,
		AllowedWorkload: map[string]bool{"ci-runner-eu": true},
		AllowedEgress:   map[string]bool{"registry.eu.internal:443": true},
	}

	// 1. Valid request -> ALLOW
	eval, err := eng.Evaluate(Request{
		LeaseID:        "lease-101",
		WorkloadID:     "ci-runner-eu",
		ArtifactDigest: validDigest,
		TTL:            5 * time.Minute,
		EgressTargets:  []string{"registry.eu.internal:443"},
	}, now)
	if err != nil {
		t.Fatalf("expected allow, got error: %v", err)
	}
	if eval.Decision != DecisionAllow || eval.CapabilityTok == "" {
		t.Fatalf("unexpected allow evaluation: %+v", eval)
	}

	// 2. Bad SHA-256 -> DENY
	badEval, err := eng.Evaluate(Request{
		LeaseID:        "lease-102",
		WorkloadID:     "ci-runner-eu",
		ArtifactDigest: "not-a-valid-sha256",
		TTL:            5 * time.Minute,
	}, now)
	if err == nil || badEval.Decision != DecisionDeny || badEval.Reason != "INVALID_SHA256_DIGEST" {
		t.Fatalf("expected INVALID_SHA256_DIGEST deny, got eval=%+v err=%v", badEval, err)
	}

	// 3. Forbidden egress -> DENY
	egressEval, err := eng.Evaluate(Request{
		LeaseID:        "lease-103",
		WorkloadID:     "ci-runner-eu",
		ArtifactDigest: validDigest,
		TTL:            5 * time.Minute,
		EgressTargets:  []string{"evil.example.com:443"},
	}, now)
	if err == nil || egressEval.Decision != DecisionDeny || egressEval.Reason != "EGRESS_TARGET_FORBIDDEN" {
		t.Fatalf("expected EGRESS_TARGET_FORBIDDEN deny, got eval=%+v err=%v", egressEval, err)
	}
}
