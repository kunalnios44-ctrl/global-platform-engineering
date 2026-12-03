package lease

import (
	"errors"
	"testing"
	"time"
)

func newTestLease() *Lease {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

	return &Lease{
		ID:         "lease-001",
		WorkloadID: "workload-001",
		State:      StatePending,
		CreatedAt:  now,
		ExpiresAt:  now.Add(time.Hour),
	}
}

func TestValidLeaseLifecycle(t *testing.T) {
	l := newTestLease()
	now := l.CreatedAt

	transitions := []State{
		StateAdmitted,
		StateActive,
		StateRevoked,
	}

	for _, next := range transitions {
		if err := l.Transition(next, now); err != nil {
			t.Fatalf("transition to %s failed: %v", next, err)
		}

		if l.State != next {
			t.Fatalf("expected state %s, got %s", next, l.State)
		}
	}
}

func TestInvalidTransition(t *testing.T) {
	l := newTestLease()

	err := l.Transition(StateActive, l.CreatedAt)

	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}

	if l.State != StatePending {
		t.Fatalf("state changed after invalid transition: %s", l.State)
	}
}

func TestLeaseExpiry(t *testing.T) {
	l := newTestLease()

	if l.IsExpired(l.CreatedAt.Add(30 * time.Minute)) {
		t.Fatal("lease should not be expired before expiry time")
	}

	if !l.IsExpired(l.ExpiresAt) {
		t.Fatal("lease should be expired at exact expiry time")
	}

	if !l.IsExpired(l.ExpiresAt.Add(time.Second)) {
		t.Fatal("lease should be expired after expiry time")
	}
}

func TestExpiredLeaseRejectsActivation(t *testing.T) {
	l := newTestLease()
	l.State = StateAdmitted

	err := l.Transition(StateActive, l.ExpiresAt)

	if !errors.Is(err, ErrLeaseExpired) {
		t.Fatalf("expected ErrLeaseExpired, got %v", err)
	}

	if l.State != StateExpired {
		t.Fatalf("expected StateExpired, got %s", l.State)
	}
}

func TestPendingLeaseCanFail(t *testing.T) {
	l := newTestLease()

	if err := l.Transition(StateFailed, l.CreatedAt); err != nil {
		t.Fatalf("pending lease should be allowed to fail: %v", err)
	}

	if l.State != StateFailed {
		t.Fatalf("expected StateFailed, got %s", l.State)
	}
}

func TestRevokedLeaseIsTerminal(t *testing.T) {
	l := newTestLease()
	l.State = StateRevoked

	err := l.Transition(StateActive, l.CreatedAt)

	if !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}

	if l.State != StateRevoked {
		t.Fatalf("revoked lease state changed: %s", l.State)
	}
}
