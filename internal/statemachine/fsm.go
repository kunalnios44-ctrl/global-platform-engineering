package statemachine

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrUnknownOperation = errors.New("statemachine: unknown operation")
	ErrInvalidCommand   = errors.New("statemachine: invalid command payload")
)

type Command struct {
	Op    string `json:"op"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

type FSM struct {
	mu           sync.RWMutex
	appliedIndex uint64
	state        map[string]string
}

func New() *FSM {
	return &FSM{
		state: make(map[string]string),
	}
}

func (f *FSM) Apply(index uint64, raw []byte) error {
	if index == 0 {
		return fmt.Errorf("%w: index must be >= 1", ErrInvalidCommand)
	}
	if len(raw) == 0 {
		return fmt.Errorf("%w: empty payload", ErrInvalidCommand)
	}

	var cmd Command
	if err := json.Unmarshal(raw, &cmd); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if cmd.Key == "" {
		return fmt.Errorf("%w: key cannot be empty", ErrInvalidCommand)
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if index <= f.appliedIndex {
		return nil
	}

	switch cmd.Op {
	case "set":
		f.state[cmd.Key] = cmd.Value
	case "delete":
		delete(f.state, cmd.Key)
	default:
		return fmt.Errorf("%w: %q", ErrUnknownOperation, cmd.Op)
	}

	f.appliedIndex = index
	return nil
}

func (f *FSM) Get(key string) (string, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	val, ok := f.state[key]
	return val, ok
}

func (f *FSM) AppliedIndex() uint64 {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.appliedIndex
}
