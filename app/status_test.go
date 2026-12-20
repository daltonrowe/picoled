package app

import (
	"testing"
	"time"
)

func TestStatusLED(t *testing.T) {
	var states []bool
	s := StatusLED{Set: func(on bool) { states = append(states, on) }}
	t0 := time.Unix(0, 0)
	s.Tick(t0)
	s.Activity(t0)
	s.Tick(t0.Add(10 * time.Millisecond))
	s.Tick(t0.Add(50 * time.Millisecond))
	s.Error(t0.Add(60 * time.Millisecond))
	s.Activity(t0.Add(100 * time.Millisecond)) // ignored during error hold
	s.Tick(t0.Add(500 * time.Millisecond))
	s.Tick(t0.Add(1100 * time.Millisecond))
	want := []bool{true, false, true, false}
	if len(states) != len(want) {
		t.Fatalf("states %v", states)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("states %v want %v", states, want)
		}
	}
}
