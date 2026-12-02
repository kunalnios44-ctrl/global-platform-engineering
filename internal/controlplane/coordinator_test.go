package controlplane

import (
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/audit"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/lease"
	"github.com/kunalnios44-ctrl/svarga-mesh-core/internal/policy"
)

func TestCoordinatorLifecycleAndAuditChain(t *testing.T) {
	now := time.Date(2026, 12, 2, 16, 40, 0, 0, time.UTC)
	validDigest := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	pol := &policy.Engine{
		MaxTTL:          10 * time.Minute,
		AllowedWorkload: map[string]bool{"platform-worker-eu": true},
		AllowedEgress:   map[string]bool{"artifacts.eu.internal:443": true},
	}
	aud := &audit.Log{}
	coord := NewCoordinator(pol, aud)

	// 1. Denied request should fail closed and still log DENY in audit chain
	_, deniedEval, err := coord.Admit(policy.Request{
		LeaseID:        "lease-denied-1",
		WorkloadID:     "untrusted-agent",
		ArtifactDigest: validDigest,
		TTL:            2 * time.Minute,
	}, now)
	if err == nil || deniedEval.Decision != policy.DecisionDeny {
		t.Fatalf("expected DENY for untrusted workload, got eval=%+v err=%v", deniedEval, err)
	}

	// 2. Valid admission -> ADMITTED
	l, eval, err := coord.Admit(policy.Request{
		LeaseID:        "lease-ok-1",
		WorkloadID:     "platform-worker-eu",
		ArtifactDigest: validDigest,
		TTL:            5 * time.Minute,
		EgressTargets:  []string{"artifacts.eu.internal:443"},
	}, now.Add(5*time.Second))
	if err != nil || eval.Decision != policy.DecisionAllow {
		t.Fatalf("expected ALLOW for valid request, got eval=%+v err=%v", eval, err)
	}
	if l.State != lease.StateAdmitted {
		t.Fatalf("expected ADMITTED state, got %s", l.State)
	}

	// 3. Activate -> ACTIVE
	if err := coord.Activate("lease-ok-1", now.Add(10*time.Second)); err != nil {
		t.Fatalf("expected Activate to succeed, got %v", err)
	}
	if l.State != lease.StateActive {
		t.Fatalf("expected ACTIVE state, got %s", l.State)
	}

	// 4. Revoke -> REVOKED
	if err := coord.Revoke("lease-ok-1", now.Add(20*time.Second)); err != nil {
		t.Fatalf("expected Revoke to succeed, got %v", err)
	}
	if l.State != lease.StateRevoked {
		t.Fatalf("expected REVOKED state, got %s", l.State)
	}

	// 5. Verify hash-chained audit log integrity
	if err := coord.VerifyAudit(); err != nil {
		t.Fatalf("expected audit chain to be valid, got %v", err)
	}
}
