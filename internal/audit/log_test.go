package audit

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAppendAndVerifyChain(t *testing.T) {
	var log Log
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))
	first := log.Append("lease-1", "CREATE", "SUCCESS", now)
	second := log.Append("lease-2", "RENEW", "SUCCESS", now.Add(time.Minute))
	if first.Index != 0 || first.PrevHash != "GENESIS" {
		t.Fatal("invalid first audit record")
	}
	if second.Index != 1 || second.PrevHash != first.EntryHash {
		t.Fatal("invalid audit hash chain")
	}
	if first.Timestamp.Location() != time.UTC {
		t.Fatal("timestamp was not normalized to UTC")
	}
	if err := log.VerifyChain(); err != nil {
		t.Fatalf("valid chain verification failed: %v", err)
	}
}

func TestVerifyEmptyChain(t *testing.T) {
	var log Log
	if err := log.VerifyChain(); err != nil {
		t.Fatalf("empty chain should be valid: %v", err)
	}
	if log.Len() != 0 {
		t.Fatal("expected empty audit log")
	}
}

func TestDetectTampering(t *testing.T) {
	var log Log
	log.Append("lease-1", "CREATE", "SUCCESS", time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC))
	log.records[0].Outcome = "FAILED"

	if err := log.VerifyChain(); !errors.Is(err, ErrAuditChainBroken) {
		t.Fatalf("expected ErrAuditChainBroken, got %v", err)
	}
}

func TestRecordsReturnsDefensiveCopy(t *testing.T) {
	var log Log
	log.Append("lease-1", "CREATE", "SUCCESS", time.Now())
	records := log.Records()
	records[0].Outcome = "TAMPERED"
	if log.Records()[0].Outcome != "SUCCESS" {
		t.Fatal("external modification changed internal audit records")
	}
}

func TestConcurrentAppendMaintainsValidChain(t *testing.T) {
	var log Log
	const writers = 64
	var wg sync.WaitGroup
	wg.Add(writers)

	for i := 0; i < writers; i++ {
		go func(i int) {
			defer wg.Done()
			log.Append(fmt.Sprintf("lease-%d", i), "CREATE", "SUCCESS", time.Unix(int64(i), 0))
		}(i)
	}
	wg.Wait()

	if got := log.Len(); got != writers {
		t.Fatalf("expected %d records, got %d", writers, got)
	}
	if err := log.VerifyChain(); err != nil {
		t.Fatalf("concurrent appends produced invalid chain: %v", err)
	}
}
