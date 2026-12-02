package lease

import (
	"errors"
	"fmt"
	"time"
)

type State string

const (
	StatePending  State = "PENDING"
	StateAdmitted State = "ADMITTED"
	StateActive   State = "ACTIVE"
	StateExpired  State = "EXPIRED"
	StateRevoked  State = "REVOKED"
	StateFailed   State = "FAILED"
)

var (
	ErrInvalidTransition = errors.New("invalid lease state transition")
	ErrLeaseExpired      = errors.New("lease has expired")
)

type Lease struct {
	ID             string
	WorkloadID     string
	ArtifactDigest string
	Token          string
	State          State
	AllowedEgress  []string
	CreatedAt      time.Time
	ExpiresAt      time.Time
}

func (l *Lease) IsExpired(now time.Time) bool {
	return !now.Before(l.ExpiresAt)
}

func (l *Lease) Transition(next State, now time.Time) error {
	if l.State != StateRevoked && l.State != StateExpired && l.IsExpired(now) && next != StateExpired && next != StateRevoked {
		l.State = StateExpired
		return ErrLeaseExpired
	}

	valid := map[State][]State{
		StatePending:  {StateAdmitted, StateFailed},
		StateAdmitted: {StateActive, StateRevoked, StateExpired, StateFailed},
		StateActive:   {StateExpired, StateRevoked, StateFailed},
		StateExpired:  {},
		StateRevoked:  {},
		StateFailed:   {},
	}

	for _, allowed := range valid[l.State] {
		if allowed == next {
			l.State = next
			return nil
		}
	}

	return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, l.State, next)
}
