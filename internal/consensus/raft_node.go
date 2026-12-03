package consensus

import (
	"errors"
	"sync"
)

var ErrInvalidRaftState = errors.New("consensus: invalid raft state")

type Role uint8

const (
	Follower Role = iota
	Candidate
	Leader
)

type RaftNode struct {
	mu       sync.RWMutex
	id       string
	role     Role
	term     uint64
	votedFor string
}

func NewRaftNode(id string) *RaftNode {
	return &RaftNode{id: id, role: Follower}
}

func (n *RaftNode) ID() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.id
}

func (n *RaftNode) Role() Role {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.role
}

func (n *RaftNode) Term() uint64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.term
}

func (n *RaftNode) VotedFor() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.votedFor
}

func (n *RaftNode) BecomeCandidate() {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.term++
	n.role = Candidate
	n.votedFor = n.id
}

func (n *RaftNode) BecomeLeader() error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.role != Candidate {
		return ErrInvalidRaftState
	}

	n.role = Leader
	return nil
}

func (n *RaftNode) BecomeFollower(term uint64) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if term < n.term {
		return ErrInvalidRaftState
	}

	if term > n.term {
		n.term = term
		n.votedFor = ""
	}
	n.role = Follower
	return nil
}
