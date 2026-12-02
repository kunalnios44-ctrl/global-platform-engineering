package statemachine

import "testing"

func TestFSMTransitions(t *testing.T) {
	f := New(Stopped)

	if f.State() != Stopped {
		t.Fatalf("expected Stopped, got %v", f.State())
	}

	if err := f.Apply(Start); err != nil {
		t.Fatal(err)
	}

	if f.State() != Running {
		t.Fatalf("expected Running, got %v", f.State())
	}

	if err := f.Apply(Stop); err != nil {
		t.Fatal(err)
	}

	if f.State() != Stopped {
		t.Fatalf("expected Stopped, got %v", f.State())
	}
}

func TestFSMRejectsInvalidTransition(t *testing.T) {
	f := New(Stopped)

	if err := f.Apply(Stop); err != ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}

	if f.State() != Stopped {
		t.Fatalf("state changed after invalid transition")
	}
}

func TestDeterministicReplay(t *testing.T) {
	events := []Event{Start, Stop, Start}

	a, err := Replay(Stopped, events)
	if err != nil {
		t.Fatal(err)
	}

	b, err := Replay(Stopped, events)
	if err != nil {
		t.Fatal(err)
	}

	if a.State() != b.State() {
		t.Fatalf("replay is not deterministic: %v != %v", a.State(), b.State())
	}

	if a.State() != Running {
		t.Fatalf("expected final state Running, got %v", a.State())
	}
}

func TestReplayRejectsInvalidSequence(t *testing.T) {
	_, err := Replay(Stopped, []Event{Stop})
	if err != ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}
