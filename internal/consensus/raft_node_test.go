package consensus

import "testing"

func TestNewRaftNode(t *testing.T) {
	n := NewRaftNode("node-1")

	if n.ID() != "node-1" {
		t.Fatalf("expected ID node-1, got %q", n.ID())
	}

	if n.Role() != Follower {
		t.Fatalf("expected Follower, got %v", n.Role())
	}

	if n.Term() != 0 {
		t.Fatalf("expected term 0, got %d", n.Term())
	}

	if n.VotedFor() != "" {
		t.Fatalf("expected empty votedFor, got %q", n.VotedFor())
	}
}

func TestBecomeCandidate(t *testing.T) {
	n := NewRaftNode("node-1")

	n.BecomeCandidate()

	if n.Role() != Candidate {
		t.Fatalf("expected Candidate, got %v", n.Role())
	}

	if n.Term() != 1 {
		t.Fatalf("expected term 1, got %d", n.Term())
	}

	if n.VotedFor() != "node-1" {
		t.Fatalf("expected self-vote, got %q", n.VotedFor())
	}
}

func TestBecomeLeader(t *testing.T) {
	n := NewRaftNode("node-1")

	if err := n.BecomeLeader(); err != ErrInvalidRaftState {
		t.Fatalf("expected ErrInvalidRaftState, got %v", err)
	}

	n.BecomeCandidate()

	if err := n.BecomeLeader(); err != nil {
		t.Fatalf("expected candidate to become leader, got %v", err)
	}

	if n.Role() != Leader {
		t.Fatalf("expected Leader, got %v", n.Role())
	}
}

func TestBecomeFollowerRejectsStaleTerm(t *testing.T) {
	n := NewRaftNode("node-1")

	n.BecomeCandidate()

	if err := n.BecomeFollower(0); err != ErrInvalidRaftState {
		t.Fatalf("expected ErrInvalidRaftState, got %v", err)
	}

	if n.Term() != 1 {
		t.Fatalf("expected term to remain 1, got %d", n.Term())
	}
}

func TestBecomeFollowerAcceptsNewTerm(t *testing.T) {
	n := NewRaftNode("node-1")

	n.BecomeCandidate()

	if err := n.BecomeFollower(2); err != nil {
		t.Fatalf("expected follower transition, got %v", err)
	}

	if n.Role() != Follower {
		t.Fatalf("expected Follower, got %v", n.Role())
	}

	if n.Term() != 2 {
		t.Fatalf("expected term 2, got %d", n.Term())
	}

	if n.VotedFor() != "" {
		t.Fatalf("expected vote to be cleared, got %q", n.VotedFor())
	}
}

func TestRepeatedElectionIncrementsTerm(t *testing.T) {
	n := NewRaftNode("node-1")

	n.BecomeCandidate()
	if n.Term() != 1 {
		t.Fatalf("expected term 1, got %d", n.Term())
	}

	n.BecomeCandidate()
	if n.Term() != 2 {
		t.Fatalf("expected term 2 after new election, got %d", n.Term())
	}

	if n.VotedFor() != "node-1" {
		t.Fatalf("expected self-vote, got %q", n.VotedFor())
	}
}
