package statemachine

import "errors"

var ErrInvalidTransition = errors.New("statemachine: invalid transition")

type State uint8

const (
	Stopped State = iota
	Running
)

type Event uint8

const (
	Start Event = iota
	Stop
)

type FSM struct {
	state State
}

func New(initial State) *FSM {
	return &FSM{state: initial}
}

func (f *FSM) State() State {
	return f.state
}

func (f *FSM) Apply(event Event) error {
	switch {
	case f.state == Stopped && event == Start:
		f.state = Running
	case f.state == Running && event == Stop:
		f.state = Stopped
	default:
		return ErrInvalidTransition
	}

	return nil
}

func Replay(initial State, events []Event) (*FSM, error) {
	f := New(initial)

	for _, event := range events {
		if err := f.Apply(event); err != nil {
			return nil, err
		}
	}

	return f, nil
}
