package audit

import (
	"testing"
	"time"
)

func TestAuditChainValidAndTamperDetection(t *testing.T) {
	now := time.Date(2026, 12, 2, 16, 30, 0, 0, time.UTC)
	log := &Log{}

	log.Append("lease-201", "ADMIT", "ALLOW", now)
	log.Append("lease-201", "ACTIVATE", "OK", now.Add(5*time.Second))
	log.Append("lease-201", "REVOKE", "OK", now.Add(15*time.Second))

	if log.Len() != 3 {
		t.Fatalf("expected 3 records, got %d", log.Len())
	}

	if err := log.VerifyChain(); err != nil {
		t.Fatalf("expected valid chain, got error: %v", err)
	}

	if err := log.TamperForTest(1, "TAMPERED"); err != nil {
		t.Fatalf("failed to tamper record: %v", err)
	}

	if err := log.VerifyChain(); err == nil {
		t.Fatalf("expected error after tampering with audit record, got nil")
	}
}
